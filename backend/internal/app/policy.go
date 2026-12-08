package app

import (
	"encoding/hex"

	"encoding/json"
	dbxpluginsdk "github.com/t8y2/dbx/plugins/sdk/go/dbx-plugin-sdk"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// 每个连接一份 MCP 权限策略与调用记录，存在插件数据目录里。
// UI 与 MCP 可能是两个 sidecar 进程，因此落盘而不是只放内存。
type mcpPolicy struct {
	Enabled      bool     `json:"enabled"`
	AllowedTools []string `json:"allowedTools"`
	Revision     uint64   `json:"revision"`
}

type auditEntry struct {
	Time    int64  `json:"time"`
	Tool    string `json:"tool"`
	Success bool   `json:"success"`
}

type policyState struct {
	Policy mcpPolicy `json:"policy"`
}

// 调用记录单独成文件：审计写入频繁，不能整份回写权限状态，
// 否则并发下会把刚保存的权限设置覆盖回旧值（fail-open）。
type auditState struct {
	Entries []auditEntry `json:"entries"`
}

var policyMu sync.Mutex

const maxAuditEntries = 200

func pluginDataDir() string {
	if dir := strings.TrimSpace(os.Getenv("DBX_PLUGIN_DATA_DIR")); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "Application Support", "com.dbx.app", "plugin-data", "io.github.jianfeigan.zentao")
}

func policyFile(connectionID string) (string, *dbxpluginsdk.PluginError) {
	if connectionID == "" || len(connectionID) > 110 {
		return "", invalidParams("连接标识无效")
	}
	dir := pluginDataDir()
	if dir == "" {
		return "", invalidParams("缺少插件数据目录")
	}
	dir = filepath.Join(dir, "mcp-permissions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", invalidParams("权限目录不可用")
	}
	return filepath.Join(dir, hex.EncodeToString([]byte(connectionID))), nil
}

func readToolNames() []string {
	names := make([]string, 0, 24)
	for _, tool := range toolDefinitions() {
		if tool["annotations"].(map[string]any)["readOnlyHint"] == true {
			names = append(names, tool["name"].(string))
		}
	}
	sort.Strings(names)
	return names
}

func writeToolNames() map[string]bool {
	result := map[string]bool{}
	for _, tool := range toolDefinitions() {
		if tool["annotations"].(map[string]any)["readOnlyHint"] != true {
			result[tool["name"].(string)] = true
		}
	}
	return result
}

func loadPolicy(connectionID string) (policyState, *dbxpluginsdk.PluginError) {
	path, err := policyFile(connectionID)
	if err != nil {
		return policyState{}, err
	}
	state := policyState{Policy: mcpPolicy{Enabled: true, AllowedTools: readToolNames(), Revision: 0}}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return state, nil
		}
		return state, invalidParams("无法读取权限配置")
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, invalidParams("权限配置损坏，已拒绝调用")
	}
	return state, nil
}

func savePolicy(connectionID string, state policyState) *dbxpluginsdk.PluginError {
	path, policyErr := policyFile(connectionID)
	if policyErr != nil {
		return policyErr
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return invalidParams("无法保存权限配置")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return invalidParams("无法写入权限目录")
	}
	if err := os.Rename(tmp, path); err != nil {
		return invalidParams("无法保存权限配置")
	}
	return nil
}

func (state policyState) permits(name string, readOnly bool) bool {
	if !state.Policy.Enabled {
		return false
	}
	allowed := false
	for _, item := range state.Policy.AllowedTools {
		if item == name {
			allowed = true
			break
		}
	}
	if !allowed {
		return false
	}
	if readOnly && writeToolNames()[name] {
		return false
	}
	for _, tool := range toolDefinitions() {
		if tool["name"] == name {
			return true
		}
	}
	return false
}

// updatePolicy 校验版本号与工具清单后写回。
func updatePolicy(connectionID string, params map[string]any, readOnly bool) (policyState, *dbxpluginsdk.PluginError) {
	policyMu.Lock()
	defer policyMu.Unlock()
	state, err := loadPolicy(connectionID)
	if err != nil {
		return state, err
	}
	revision := uint64(intValue(params["revision"]))
	if revision != state.Policy.Revision {
		return state, invalidParams("权限已被更新，请重新读取")
	}
	enabled, ok := params["enabled"].(bool)
	if !ok {
		return state, invalidParams("缺少权限开关")
	}
	rawTools, ok := params["allowedTools"].([]any)
	if !ok {
		return state, invalidParams("缺少工具清单")
	}
	known := map[string]bool{}
	for _, tool := range toolDefinitions() {
		known[tool["name"].(string)] = true
	}
	writes := writeToolNames()
	allowed := make([]string, 0, len(rawTools))
	seen := map[string]bool{}
	for _, item := range rawTools {
		name, _ := item.(string)
		if !known[name] {
			return state, invalidParams("未知工具 " + name)
		}
		if seen[name] {
			continue
		}
		if enabled && readOnly && writes[name] {
			return state, invalidParams("当前连接为只读模式")
		}
		seen[name] = true
		allowed = append(allowed, name)
	}
	if !enabled {
		allowed = []string{}
	} else if !state.Policy.Enabled {
		allowed = readToolNames()
	}
	sort.Strings(allowed)
	state.Policy = mcpPolicy{Enabled: enabled, AllowedTools: allowed, Revision: state.Policy.Revision + 1}
	if err := savePolicy(connectionID, state); err != nil {
		return state, err
	}
	return state, nil
}

func auditFile(connectionID string) (string, *dbxpluginsdk.PluginError) {
	path, err := policyFile(connectionID)
	if err != nil {
		return "", err
	}
	return path + ".audit", nil
}

func loadAudit(connectionID string) ([]auditEntry, *dbxpluginsdk.PluginError) {
	path, err := auditFile(connectionID)
	if err != nil {
		return nil, err
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return nil, nil
		}
		return nil, invalidParams("无法读取调用记录")
	}
	var state auditState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, invalidParams("调用记录损坏，已拒绝读取")
	}
	return state.Entries, nil
}

func saveAudit(connectionID string, entries []auditEntry) *dbxpluginsdk.PluginError {
	path, policyErr := auditFile(connectionID)
	if policyErr != nil {
		return policyErr
	}
	data, err := json.MarshalIndent(auditState{Entries: entries}, "", "  ")
	if err != nil {
		return invalidParams("无法保存调用记录")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return invalidParams("无法写入权限目录")
	}
	if err := os.Rename(tmp, path); err != nil {
		return invalidParams("无法保存调用记录")
	}
	return nil
}

func appendAudit(connectionID, tool string, success bool) *dbxpluginsdk.PluginError {
	policyMu.Lock()
	defer policyMu.Unlock()
	entries, err := loadAudit(connectionID)
	if err != nil {
		return err
	}
	entries = append([]auditEntry{{Time: nowUnix(), Tool: tool, Success: success}}, entries...)
	if len(entries) > maxAuditEntries {
		entries = entries[:maxAuditEntries]
	}
	return saveAudit(connectionID, entries)
}

func settingsPayload(state policyState, readOnly bool) map[string]any {
	labels := toolLabels()
	tools := make([]map[string]any, 0, 40)
	for _, tool := range toolDefinitions() {
		name := tool["name"].(string)
		access := "read"
		if tool["annotations"].(map[string]any)["readOnlyHint"] != true {
			access = "write"
		}
		group := "query"
		if access == "write" {
			group = toolsetOf(name)
		}
		label := labels[name]
		if label == "" {
			label = name
		}
		tools = append(tools, map[string]any{"name": name, "label": label, "group": group, "access": access})
	}
	return map[string]any{"policy": state.Policy, "tools": tools, "readOnly": readOnly}
}

func nowUnix() int64 { return time.Now().Unix() }

var toolLabelMap = map[string]string{
	"get_current_user": "当前用户", "list_products": "查询产品", "list_modules": "查询 Bug 模块",
	"list_bugs": "查询 Bug", "get_bug": "查看 Bug", "list_testtasks": "查询测试单",
	"list_my_testtasks": "我的测试单", "get_testtask": "查看测试单", "list_testtask_cases": "测试单用例",
	"list_stories": "查询需求", "list_projects": "查询迭代", "list_project_stories": "迭代需求",
	"list_story_modules": "需求模块", "get_story": "查看需求", "list_builds": "查询版本",
	"list_tasks": "迭代任务", "list_users": "查询用户", "get_bug_form_options": "Bug 表单选项",
	"get_testtask_form_options": "测试单表单选项", "export_bugs": "导出 Bug", "search_bugs": "搜索 Bug",
	"create_bug": "新建 Bug", "edit_bug": "编辑 Bug", "confirm_bug": "确认 Bug", "resolve_bug": "解决 Bug",
	"close_bug": "关闭 Bug", "assign_bug": "指派 Bug", "start_testtask": "开始测试",
	"block_testtask": "阻塞测试", "create_testtask": "提交测试单", "edit_testtask": "编辑测试单",
	"activate_testtask": "激活测试单", "close_testtask": "关闭测试单", "create_build": "创建版本",
	"link_build_stories": "版本关联需求", "create_story": "创建需求", "get_story_form_options": "需求表单选项",
}

func toolLabels() map[string]string { return toolLabelMap }

var writeToolset = map[string]string{
	"create_bug": "bugs", "edit_bug": "bugs", "confirm_bug": "bugs", "resolve_bug": "bugs",
	"close_bug": "bugs", "assign_bug": "bugs",
	"create_testtask": "testing", "edit_testtask": "testing", "activate_testtask": "testing",
	"start_testtask": "testing", "block_testtask": "testing", "close_testtask": "testing",
	"create_story": "stories", "create_build": "builds", "link_build_stories": "builds",
}

func toolsetOf(name string) string {
	if set, ok := writeToolset[name]; ok {
		return set
	}
	return ""
}

// mcpSettings 处理 mcp/settings/get|set 与 zentao/audit。
func (h *Handler) mcpSettings(method string, params json.RawMessage) (any, *dbxpluginsdk.PluginError) {
	var values map[string]any
	if err := json.Unmarshal(params, &values); err != nil {
		return nil, invalidParams("参数无法解析")
	}
	connectionID := stringValue(values["connectionId"])
	if connectionID == "" {
		if connection := values["connection"]; connection != nil {
			if mapped, ok := connection.(map[string]any); ok {
				connectionID = stringValue(mapped["id"])
			}
		}
	}
	session, ok := h.store.Get(connectionID)
	if !ok {
		return nil, authRequired("缺少连接信息")
	}
	switch method {
	case "zentao/audit":
		entries, auditErr := loadAudit(connectionID)
		if auditErr != nil {
			return nil, auditErr
		}
		return map[string]any{"entries": entries}, nil
	case "mcp/settings/set":
		state, policyErr := updatePolicy(connectionID, values, session.Config.ReadOnly)
		if policyErr != nil {
			return nil, policyErr
		}
		return settingsPayload(state, session.Config.ReadOnly), nil
	}
	state, policyErr := loadPolicy(connectionID)
	if policyErr != nil {
		return nil, policyErr
	}
	return settingsPayload(state, session.Config.ReadOnly), nil
}

func connectionIDFromLifecycle(lifecycle json.RawMessage) string {
	var payload struct {
		Connection struct {
			ID string `json:"id"`
		} `json:"connection"`
	}
	if err := json.Unmarshal(lifecycle, &payload); err != nil {
		return ""
	}
	return payload.Connection.ID
}
