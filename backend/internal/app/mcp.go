package app

import (
	"context"
	"encoding/json"
	"time"

	dbxpluginsdk "github.com/t8y2/dbx/plugins/sdk/go/dbx-plugin-sdk"

	"github.com/JianFeiGan/dbx-plugin-zentao/backend/internal/zentao"
)

func schema(properties map[string]any, required ...string) map[string]any {
	result := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		result["required"] = required
	}
	return result
}

func intProp(description string, minimum, maximum int) map[string]any {
	property := map[string]any{"type": "integer", "description": description}
	if minimum != 0 {
		property["minimum"] = minimum
	}
	if maximum != 0 {
		property["maximum"] = maximum
	}
	return property
}

func strProp(description string, values ...string) map[string]any {
	property := map[string]any{"type": "string", "description": description}
	if len(values) > 0 {
		property["enum"] = values
	}
	return property
}

func toolDefinitions() []map[string]any {
	tools := []map[string]any{
		{
			"name":        "get_current_user",
			"description": "返回当前禅道连接登录的用户。",
			"inputSchema": schema(map[string]any{}),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_products",
			"description": "分页列出禅道产品。",
			"inputSchema": schema(map[string]any{
				"status":   strProp("产品状态", "noclosed", "all", "closed"),
				"page":     intProp("页码，从 1 开始", 1, 0),
				"pageSize": intProp("每页条数，最大 100", 1, 100),
			}),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_modules",
			"description": "列出一个产品下的 Bug 模块树。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_bugs",
			"description": "按产品分页查询 Bug，可选页签与模块筛选。",
			"inputSchema": schema(map[string]any{
				"productId":  intProp("产品 ID", 1, 0),
				"browseType": strProp("页签类型", "all", "unclosed", "unconfirmed", "unresolved", "toclosed", "assigntome", "openedbyme", "resolvedbyme"),
				"moduleId":   intProp("模块 ID，传了它等价于 byModule", 0, 0),
				"page":       intProp("页码，从 1 开始", 1, 0),
				"pageSize":   intProp("每页条数，最大 100", 1, 100),
				"orderBy":    strProp("排序，例如 id_desc、severity_asc"),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "get_bug",
			"description": "获取一个 Bug 的详情、历史和模块路径。",
			"inputSchema": schema(map[string]any{
				"bugId": intProp("Bug ID", 1, 0),
			}, "bugId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_testtasks",
			"description": "按产品分页列出测试单。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
				"scope":     strProp("范围", "local", "all"),
				"status":    strProp("状态", "totalStatus", "wait", "doing", "blocked", "done"),
				"page":      intProp("页码，从 1 开始", 1, 0),
				"pageSize":  intProp("每页条数，最大 100", 1, 100),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_my_testtasks",
			"description": "列出指派（负责人）给我的测试单，来自禅道「我的地盘 → 我的版本」，跨全部产品。scope=open 为未完成，done 为已完成。",
			"inputSchema": schema(map[string]any{
				"scope":    strProp("范围", "open", "done"),
				"page":     intProp("页码，从 1 开始", 1, 0),
				"pageSize": intProp("每页条数，最大 100", 1, 100),
				"recTotal": intProp("总条数（翻页时回传）", 0, 0),
			}),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "get_testtask",
			"description": "获取一个测试单的详情、关联需求与关联 Bug。",
			"inputSchema": schema(map[string]any{
				"taskId": intProp("测试单 ID", 1, 0),
			}, "taskId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_testtask_cases",
			"description": "列出一个测试单关联的用例执行记录；未关联用例时返回空列表。",
			"inputSchema": schema(map[string]any{
				"taskId":     intProp("测试单 ID", 1, 0),
				"browseType": strProp("视图", "all", "byModule"),
				"page":       intProp("页码，从 1 开始", 1, 0),
				"pageSize":   intProp("每页条数，最大 100", 1, 100),
			}, "taskId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_stories",
			"description": "按产品分页列出需求（Story），支持页签与模块筛选。",
			"inputSchema": schema(map[string]any{
				"productId":  intProp("产品 ID", 1, 0),
				"browseType": strProp("页签类型", "unclosed", "allstory", "draftstory", "activestory", "changedstory", "willclose", "closedstory", "unplan", "assignedtome", "openedbyme", "reviewedbyme", "closedbyme"),
				"moduleId":   intProp("模块 ID，传了它等价于 byModule", 0, 0),
				"orderBy":    strProp("排序，例如 id_desc、pri_asc"),
				"page":       intProp("页码，从 1 开始", 1, 0),
				"pageSize":   intProp("每页条数，最大 100", 1, 100),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_projects",
			"description": "列出禅道的项目/迭代（用于按迭代筛选需求）。",
			"inputSchema": schema(map[string]any{}),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_project_stories",
			"description": "列出某个迭代下的需求，可再按产品过滤；返回任务数/Bug 数。",
			"inputSchema": schema(map[string]any{
				"projectId": intProp("迭代 ID", 1, 0),
				"productId": intProp("产品 ID（可选，按产品过滤）", 0, 0),
				"moduleId":  intProp("模块 ID（可选）", 0, 0),
				"orderBy":   strProp("排序，例如 order_desc、id_asc"),
				"page":      intProp("页码，从 1 开始", 1, 0),
				"pageSize":  intProp("每页条数，最大 100", 1, 100),
			}, "projectId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_story_modules",
			"description": "列出一个产品的需求模块树（与 Bug 模块树不同）。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "get_story",
			"description": "获取一个需求的详情：描述、验收标准、关联 Bug、历史与模块路径。",
			"inputSchema": schema(map[string]any{
				"storyId": intProp("需求 ID", 1, 0),
			}, "storyId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_builds",
			"description": "列出产品的版本；给了 projectId 就只返回该迭代的版本。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
				"projectId": intProp("迭代 ID（可选，用于按迭代过滤）", 0, 0),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_tasks",
			"description": "列出一个迭代下的任务，用于填 Bug 的相关任务。",
			"inputSchema": schema(map[string]any{
				"projectId": intProp("迭代 ID", 1, 0),
			}, "projectId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "list_users",
			"description": "列出账号到姓名的映射，用于把 assignedTo 渲染成人名。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID（可选，默认取第一个可访问产品）", 0, 0),
			}),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "create_build",
			"description": "在指定产品和迭代下创建版本。",
			"inputSchema": schema(map[string]any{
				"projectId":   intProp("迭代 ID", 1, 0),
				"productId":   intProp("产品 ID", 1, 0),
				"name":        map[string]any{"type": "string", "description": "版本名称"},
				"builder":     map[string]any{"type": "string", "description": "构建者账号"},
				"date":        map[string]any{"type": "string", "format": "date", "description": "打包日期"},
				"description": map[string]any{"type": "string", "description": "版本描述"},
			}, "projectId", "productId", "name", "builder", "date"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "link_build_stories",
			"description": "将指定需求关联到一个版本。",
			"inputSchema": schema(map[string]any{
				"buildId":  intProp("版本 ID", 1, 0),
				"storyIds": map[string]any{"type": "array", "items": intProp("需求 ID", 1, 0), "minItems": 1, "uniqueItems": true},
			}, "buildId", "storyIds"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "get_story_form_options",
			"description": "获取该产品和迭代下创建需求所需的选项。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
				"projectId": intProp("迭代 ID", 1, 0),
			}, "productId", "projectId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "create_story",
			"description": "在产品和迭代中创建需求。按真实表单选择模块、计划及评审方式。",
			"inputSchema": schema(map[string]any{
				"productId":   intProp("产品 ID", 1, 0),
				"projectId":   intProp("迭代 ID", 1, 0),
				"moduleId":    intProp("所属模块 ID", 0, 0),
				"planId":      intProp("所属计划 ID", 0, 0),
				"title":       map[string]any{"type": "string", "description": "需求名称"},
				"description": map[string]any{"type": "string", "description": "需求描述（HTML）"},
				"acceptance":  map[string]any{"type": "string", "description": "验收标准（HTML）"},
				"priority":    intProp("优先级 1-4", 1, 4),
				"noReview":    map[string]any{"type": "boolean", "description": "true 表示不需要评审"},
				"reviewer":    map[string]any{"type": "string", "description": "评审人账号（noReview=false 时必填）"},
			}, "productId", "projectId", "moduleId", "planId", "title", "noReview"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "get_bug_form_options",
			"description": "返回新建 Bug 表单的枚举：类型、严重程度、优先级、模块、迭代、操作系统（含 osByType：类型→操作系统的对应）、浏览器、相关需求（需求最多返回 200 条）。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "get_testtask_form_options",
			"description": "返回提交测试表单的枚举：迭代、版本、负责人、优先级。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "export_bugs",
			"description": "按筛选导出 Bug 为 CSV 文本（最多 1000 条），适合让 AI 汇总或落盘。",
			"inputSchema": schema(map[string]any{
				"productId":  intProp("产品 ID", 1, 0),
				"browseType": strProp("页签类型", "all", "unclosed", "unconfirmed", "unresolved", "toclosed", "assigntome", "openedbyme", "resolvedbyme"),
				"moduleId":   intProp("模块 ID", 0, 0),
				"limit":      intProp("最多导出条数，默认 500，上限 1000", 1, 1000),
			}, "productId"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "search_bugs",
			"description": "全文搜索 Bug（可搜标题/内容），返回命中的 Bug 列表。",
			"inputSchema": schema(map[string]any{
				"keyword":  map[string]any{"type": "string", "description": "搜索关键字"},
				"page":     intProp("页码，从 1 开始", 1, 0),
				"recTotal": intProp("总条数（翻页时回传）", 0, 0),
			}, "keyword"),
			"annotations": map[string]any{"readOnlyHint": true},
		},
		{
			"name":        "create_bug",
			"description": "在指定产品下新建 Bug（写操作）。type 取值来自 bug/create/options；os 可省略，会按 type 推导。",
			"inputSchema": schema(map[string]any{
				"productId":   intProp("产品 ID", 1, 0),
				"title":       map[string]any{"type": "string", "description": "Bug 标题"},
				"severity":    intProp("严重程度 0-4", 0, 4),
				"pri":         intProp("优先级 0-4", 0, 4),
				"type":        map[string]any{"type": "string", "description": "Bug 类型，取自产品的类型枚举"},
				"steps":       map[string]any{"type": "string", "description": "复现步骤"},
				"moduleId":    intProp("模块 ID（必填）", 1, 0),
				"projectId":   intProp("所属迭代/项目 ID（必填）", 1, 0),
				"assignedTo":  map[string]any{"type": "string", "description": "指派给（账号）"},
				"openedBuild": map[string]any{"type": "string", "description": "影响版本（必填，如 trunk 或版本 ID）"},
				"deadline":    map[string]any{"type": "string", "description": "截止日期 YYYY-MM-DD"},
				"os":          map[string]any{"type": "string", "description": "操作系统；留空时按 type 自动推导（如 config → 10.安装部署）"},
				"browser":     map[string]any{"type": "string", "description": "浏览器"},
				"keywords":    map[string]any{"type": "string", "description": "关键词"},
				"storyId":     intProp("相关需求 ID", 0, 0),
				"taskId":      intProp("相关任务 ID", 0, 0),
			}, "productId", "title", "severity", "pri", "type", "steps", "moduleId", "projectId", "openedBuild"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "edit_bug",
			"description": "编辑 Bug（写操作）。需要提交完整字段；未提供的字段会被清空。",
			"inputSchema": schema(map[string]any{
				"bugId":      intProp("Bug ID", 1, 0),
				"productId":  intProp("产品 ID", 1, 0),
				"moduleId":   intProp("模块 ID", 0, 0),
				"projectId":  intProp("项目/迭代 ID", 0, 0),
				"title":      map[string]any{"type": "string", "description": "标题"},
				"severity":   intProp("严重程度 0-4", 0, 4),
				"pri":        intProp("优先级 0-4", 0, 4),
				"type":       map[string]any{"type": "string", "description": "Bug 类型"},
				"status":     strProp("状态", "active", "resolved", "closed"),
				"steps":      map[string]any{"type": "string", "description": "复现步骤"},
				"assignedTo": map[string]any{"type": "string", "description": "指派给"},
				"os":         map[string]any{"type": "string", "description": "操作系统；留空时按 type 自动推导"},
				"browser":    map[string]any{"type": "string", "description": "浏览器"},
				"keywords":   map[string]any{"type": "string", "description": "关键词"},
				"comment":    map[string]any{"type": "string", "description": "修改备注"},
				"resolution": map[string]any{"type": "string", "description": "解决方案（保持原值时传原值）"},
			}, "bugId", "productId", "title", "severity", "pri", "type"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "confirm_bug",
			"description": "确认一个 Bug（写操作）。",
			"inputSchema": schema(map[string]any{
				"bugId":      intProp("Bug ID", 1, 0),
				"comment":    map[string]any{"type": "string", "description": "备注"},
				"assignedTo": map[string]any{"type": "string", "description": "指派给"},
			}, "bugId"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "resolve_bug",
			"description": "解决 Bug（写操作）。",
			"inputSchema": schema(map[string]any{
				"bugId":         intProp("Bug ID", 1, 0),
				"resolution":    strProp("解决方案", "bydesign", "duplicate", "external", "fixed", "notrepro", "postponed", "willnotfix"),
				"resolvedBuild": map[string]any{"type": "string", "description": "解决版本（必填，如 trunk 或版本 ID）"},
				"resolvedDate":  map[string]any{"type": "string", "description": "解决日期 YYYY-MM-DD，默认今天"},
				"assignedTo":    map[string]any{"type": "string", "description": "指派人（账号）"},
				"comment":       map[string]any{"type": "string", "description": "备注"},
				"duplicateBug":  intProp("重复的 Bug ID（resolution=duplicate 时必填）", 0, 0),
			}, "bugId", "resolution", "resolvedBuild"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "close_bug",
			"description": "关闭 Bug（写操作）。",
			"inputSchema": schema(map[string]any{
				"bugId":   intProp("Bug ID", 1, 0),
				"comment": map[string]any{"type": "string", "description": "备注"},
			}, "bugId"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "assign_bug",
			"description": "指派 Bug 给某个人（写操作）。",
			"inputSchema": schema(map[string]any{
				"bugId":      intProp("Bug ID", 1, 0),
				"assignedTo": map[string]any{"type": "string", "description": "指派给（账号）"},
				"comment":    map[string]any{"type": "string", "description": "备注"},
			}, "bugId", "assignedTo"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "start_testtask",
			"description": "开始一个测试单（写操作）。",
			"inputSchema": schema(map[string]any{
				"taskId":  intProp("测试单 ID", 1, 0),
				"comment": map[string]any{"type": "string", "description": "备注"},
			}, "taskId"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "block_testtask",
			"description": "阻塞一个测试单（写操作，必须填写原因）。",
			"inputSchema": schema(map[string]any{
				"taskId":  intProp("测试单 ID", 1, 0),
				"comment": map[string]any{"type": "string", "description": "阻塞原因"},
			}, "taskId", "comment"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "create_testtask",
			"description": "为产品提交一个测试单（写操作）。需要迭代、版本、名称、起止日期。",
			"inputSchema": schema(map[string]any{
				"productId": intProp("产品 ID", 1, 0),
				"projectId": intProp("所属迭代 ID", 1, 0),
				"buildId":   intProp("版本 ID", 1, 0),
				"name":      map[string]any{"type": "string", "description": "测试单名称"},
				"begin":     map[string]any{"type": "string", "description": "开始日期 YYYY-MM-DD"},
				"end":       map[string]any{"type": "string", "description": "结束日期 YYYY-MM-DD"},
				"owner":     map[string]any{"type": "string", "description": "负责人账号"},
				"pri":       intProp("优先级 0-4", 0, 4),
				"desc":      map[string]any{"type": "string", "description": "版本描述"},
			}, "productId", "projectId", "buildId", "name", "begin", "end", "owner"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "edit_testtask",
			"description": "编辑测试单（写操作）。需要提交完整字段，未提供的字段会被清空。",
			"inputSchema": schema(map[string]any{
				"taskId":    intProp("测试单 ID", 1, 0),
				"productId": intProp("产品 ID", 1, 0),
				"projectId": intProp("所属迭代 ID", 1, 0),
				"buildId":   intProp("版本 ID", 1, 0),
				"name":      map[string]any{"type": "string", "description": "测试单名称"},
				"begin":     map[string]any{"type": "string", "description": "开始日期"},
				"end":       map[string]any{"type": "string", "description": "结束日期"},
				"owner":     map[string]any{"type": "string", "description": "负责人账号"},
				"pri":       intProp("优先级 0-4", 0, 4),
				"status":    strProp("状态", "wait", "doing", "done", "blocked"),
				"desc":      map[string]any{"type": "string", "description": "版本描述"},
			}, "taskId", "productId", "projectId", "buildId", "name", "begin", "end"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "activate_testtask",
			"description": "重新激活一个已完成/已关闭的测试单（写操作）。",
			"inputSchema": schema(map[string]any{
				"taskId":  intProp("测试单 ID", 1, 0),
				"comment": map[string]any{"type": "string", "description": "备注"},
			}, "taskId"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
		{
			"name":        "close_testtask",
			"description": "关闭一个测试单（写操作）。",
			"inputSchema": schema(map[string]any{
				"taskId":  intProp("测试单 ID", 1, 0),
				"comment": map[string]any{"type": "string", "description": "备注"},
			}, "taskId"),
			"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": true},
		},
	}
	return tools
}

func (h *Handler) mcpTools() map[string]any {
	return map[string]any{"tools": toolDefinitions()}
}

type mcpCallParams struct {
	Tool      string          `json:"tool"`
	Arguments map[string]any  `json:"arguments"`
	Lifecycle json.RawMessage `json:"lifecycle"`
}

func (h *Handler) mcpCall(params json.RawMessage) (any, *dbxpluginsdk.PluginError) {
	var request mcpCallParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, invalidParams("MCP 调用参数无法解析")
	}
	session, pluginErr := h.sessionForLifecycle(request.Lifecycle)
	if pluginErr != nil {
		return toolError(pluginErr.Message), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var value any
	var err error
	args := request.Arguments
	if isWriteTool(request.Tool) && session.Config.ReadOnly {
		return toolError("forbidden: 只读模式已开启，写操作被拒绝"), nil
	}
	// 每个连接可以单独限制哪些 MCP 工具可用；默认只放行只读工具。
	connectionID := connectionIDFromLifecycle(request.Lifecycle)
	policyState, policyErr := loadPolicy(connectionID)
	if policyErr != nil {
		return toolError(policyErr.Message), nil
	}
	if !policyState.permits(request.Tool, session.Config.ReadOnly) {
		return toolError("当前连接未授权此 MCP 工具"), nil
	}
	switch request.Tool {
	case "get_current_user":
		value, err = session.Me(ctx)
	case "list_products":
		value, err = session.Products(ctx, stringValue(args["status"]), intValue(args["page"]), boundedPageSize(args["pageSize"], session.Config.PageSize), intValue(args["recTotal"]))
	case "list_modules":
		value, err = session.Modules(ctx, intValue(args["productId"]))
	case "list_bugs":
		moduleID, idErr := optionalID(args, "moduleId")
		if idErr != nil {
			return toolError(idErr.Message), nil
		}
		value, err = session.Bugs(ctx, zentao.BugQuery{
			ProductID:  intValue(args["productId"]),
			BrowseType: stringValue(args["browseType"]),
			ModuleID:   moduleID,
			OrderBy:    stringValue(args["orderBy"]),
			Page:       intValue(args["page"]),
			PageSize:   boundedPageSize(args["pageSize"], session.Config.PageSize),
			RecTotal:   intValue(args["recTotal"]),
		})
	case "get_bug":
		value, err = session.Bug(ctx, intValue(args["bugId"]))
	case "list_my_testtasks":
		value, err = session.MyTestTasks(ctx, stringValue(args["scope"]), intValue(args["page"]),
			intValue(args["pageSize"]), intValue(args["recTotal"]))
	case "list_testtasks":
		value, err = session.TestTasks(ctx, zentao.TaskQuery{
			ProductID: intValue(args["productId"]),
			Scope:     stringValue(args["scope"]),
			Status:    stringValue(args["status"]),
			OrderBy:   stringValue(args["orderBy"]),
			Page:      intValue(args["page"]),
			PageSize:  boundedPageSize(args["pageSize"], session.Config.PageSize),
		})
	case "get_testtask":
		value, err = session.TestTask(ctx, intValue(args["taskId"]))
	case "list_testtask_cases":
		value, err = session.CaseRuns(ctx, zentao.CaseQuery{
			TaskID:     intValue(args["taskId"]),
			BrowseType: stringValue(args["browseType"]),
			Page:       intValue(args["page"]),
			PageSize:   boundedPageSize(args["pageSize"], session.Config.PageSize),
		})
	case "list_stories":
		moduleID, idErr := optionalID(args, "moduleId")
		if idErr != nil {
			return toolError(idErr.Message), nil
		}
		value, err = session.Stories(ctx, zentao.StoryQuery{
			ProductID:  intValue(args["productId"]),
			BrowseType: stringValue(args["browseType"]),
			ModuleID:   moduleID,
			OrderBy:    stringValue(args["orderBy"]),
			Page:       intValue(args["page"]),
			PageSize:   boundedPageSize(args["pageSize"], session.Config.PageSize),
		})
	case "list_projects":
		value, err = session.Projects(ctx)
	case "list_project_stories":
		moduleID, idErr := optionalID(args, "moduleId")
		if idErr != nil {
			return toolError(idErr.Message), nil
		}
		value, err = session.ProjectStories(ctx, zentao.ProjectStoryQuery{
			ProjectID: intValue(args["projectId"]),
			ProductID: intValue(args["productId"]),
			ModuleID:  moduleID,
			OrderBy:   stringValue(args["orderBy"]),
			Page:      intValue(args["page"]),
			PageSize:  boundedPageSize(args["pageSize"], session.Config.PageSize),
		})
	case "list_story_modules":
		value, err = session.StoryModules(ctx, intValue(args["productId"]))
	case "get_story":
		value, err = session.Story(ctx, intValue(args["storyId"]))
	case "list_builds":
		value, err = session.Builds(ctx, intValue(args["productId"]), intValue(args["projectId"]))
	case "create_build":
		value, err = session.CreateBuild(ctx, zentao.CreateBuildInput{
			ProductID:   intValue(args["productId"]),
			ProjectID:   intValue(args["projectId"]),
			Name:        stringValue(args["name"]),
			Builder:     stringValue(args["builder"]),
			Date:        stringValue(args["date"]),
			Description: stringValue(args["description"]),
		})
	case "link_build_stories":
		value, err = session.LinkStories(ctx, intValue(args["buildId"]), intSlice(args["storyIds"]))
	case "get_story_form_options":
		value, err = session.StoryFormOptions(ctx, intValue(args["productId"]), intValue(args["projectId"]))
	case "create_story":
		value, err = session.CreateStory(ctx, zentao.CreateStoryInput{
			ProductID:   intValue(args["productId"]),
			ProjectID:   intValue(args["projectId"]),
			ModuleID:    intValue(args["moduleId"]),
			PlanID:      intValue(args["planId"]),
			Title:       stringValue(args["title"]),
			Priority:    intValue(args["priority"]),
			NoReview:    boolValue(args["noReview"]),
			Reviewer:    stringValue(args["reviewer"]),
			Description: stringValue(args["description"]),
			Acceptance:  stringValue(args["acceptance"]),
		})
	case "list_tasks":
		value, err = session.Tasks(ctx, intValue(args["projectId"]), 0)
	case "list_users":
		value, err = session.Users(ctx, intValue(args["productId"]))
	case "get_bug_form_options":
		value, err = session.BugFormOptions(ctx, intValue(args["productId"]))
	case "get_testtask_form_options":
		value, err = session.TestTaskFormOptions(ctx, intValue(args["productId"]))
	case "export_bugs":
		limit := intValue(args["limit"])
		if limit <= 0 || limit > 1000 {
			limit = 500
		}
		var csv string
		csv, err = session.ExportBugsCSV(ctx, zentao.BugQuery{
			ProductID:  intValue(args["productId"]),
			BrowseType: stringValue(args["browseType"]),
			ModuleID:   intValue(args["moduleId"]),
		}, limit)
		if err == nil {
			value = map[string]any{"csv": csv}
		}
	case "search_bugs":
		value, err = session.Search(ctx, stringValue(args["keyword"]), "bug", intValue(args["page"]), intValue(args["recTotal"]))
	case "edit_bug":
		value, err = session.EditBug(ctx, zentao.EditBugInput{
			BugID:      intValue(args["bugId"]),
			ProductID:  intValue(args["productId"]),
			ModuleID:   intValue(args["moduleId"]),
			ProjectID:  intValue(args["projectId"]),
			Title:      stringValue(args["title"]),
			Severity:   intValue(args["severity"]),
			Pri:        intValue(args["pri"]),
			Type:       stringValue(args["type"]),
			Status:     stringValue(args["status"]),
			Steps:      stringValue(args["steps"]),
			AssignedTo: stringValue(args["assignedTo"]),
			OS:         stringValue(args["os"]),
			Browser:    stringValue(args["browser"]),
			Keywords:   stringValue(args["keywords"]),
			Comment:    stringValue(args["comment"]),
			Resolution: stringValue(args["resolution"]),
		})
	case "confirm_bug":
		value, err = session.ConfirmBug(ctx, intValue(args["bugId"]), stringValue(args["comment"]), stringValue(args["assignedTo"]))
	case "create_bug":
		value, err = session.CreateBug(ctx, zentao.CreateBugInput{
			ProductID:   intValue(args["productId"]),
			ModuleID:    intValue(args["moduleId"]),
			ProjectID:   intValue(args["projectId"]),
			Title:       stringValue(args["title"]),
			Severity:    intValue(args["severity"]),
			Pri:         intValue(args["pri"]),
			Type:        stringValue(args["type"]),
			Steps:       stringValue(args["steps"]),
			AssignedTo:  stringValue(args["assignedTo"]),
			OpenedBuild: stringValue(args["openedBuild"]),
			Deadline:    stringValue(args["deadline"]),
			OS:          stringValue(args["os"]),
			Browser:     stringValue(args["browser"]),
			Keywords:    stringValue(args["keywords"]),
			StoryID:     intValue(args["storyId"]),
			TaskID:      intValue(args["taskId"]),
		})
	case "resolve_bug":
		value, err = session.ResolveBug(ctx, intValue(args["bugId"]),
			stringValue(args["resolution"]), stringValue(args["resolvedBuild"]),
			stringValue(args["resolvedDate"]), stringValue(args["assignedTo"]),
			stringValue(args["comment"]), intValue(args["duplicateBug"]))
	case "close_bug":
		value, err = session.CloseBug(ctx, intValue(args["bugId"]), stringValue(args["comment"]))
	case "assign_bug":
		value, err = session.AssignBug(ctx, intValue(args["bugId"]), stringValue(args["assignedTo"]), stringValue(args["comment"]))
	case "start_testtask":
		value, err = session.TestTaskState(ctx, intValue(args["taskId"]), "start", stringValue(args["comment"]))
	case "block_testtask":
		value, err = session.TestTaskState(ctx, intValue(args["taskId"]), "block", stringValue(args["comment"]))
	case "create_testtask":
		value, err = session.CreateTestTask(ctx, zentao.CreateTestTaskInput{
			ProductID: intValue(args["productId"]),
			ProjectID: intValue(args["projectId"]),
			BuildID:   intValue(args["buildId"]),
			Owner:     stringValue(args["owner"]),
			Pri:       intValue(args["pri"]),
			Begin:     stringValue(args["begin"]),
			End:       stringValue(args["end"]),
			Name:      stringValue(args["name"]),
			Desc:      stringValue(args["desc"]),
		})
	case "edit_testtask":
		value, err = session.EditTestTask(ctx, zentao.EditTestTaskInput{
			TaskID: intValue(args["taskId"]),
			CreateTestTaskInput: zentao.CreateTestTaskInput{
				ProductID: intValue(args["productId"]),
				ProjectID: intValue(args["projectId"]),
				BuildID:   intValue(args["buildId"]),
				Owner:     stringValue(args["owner"]),
				Pri:       intValue(args["pri"]),
				Begin:     stringValue(args["begin"]),
				End:       stringValue(args["end"]),
				Name:      stringValue(args["name"]),
				Desc:      stringValue(args["desc"]),
			},
			Status: stringValue(args["status"]),
		})
	case "activate_testtask":
		value, err = session.TestTaskState(ctx, intValue(args["taskId"]), "activate", stringValue(args["comment"]))
	case "close_testtask":
		value, err = session.TestTaskState(ctx, intValue(args["taskId"]), "close", stringValue(args["comment"]))
	default:
		return toolError("invalid_params: 未知工具 " + request.Tool), nil
	}
	if err != nil {
		_ = appendAudit(connectionID, request.Tool, false)
		return toolError(toPluginError(err).Message), nil
	}
	_ = appendAudit(connectionID, request.Tool, true)
	encoded, marshalErr := json.Marshal(value)
	if marshalErr != nil {
		return toolError("upstream_error: 结果无法序列化"), nil
	}
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(encoded)}},
		"isError": false,
	}, nil
}

func toolError(message string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": message}},
		"isError": true,
	}
}

func boundedPageSize(value any, fallback int) int {
	size := intValue(value)
	if size <= 0 {
		size = fallback
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return size
}

func isWriteTool(name string) bool {
	switch name {
	case "create_bug", "resolve_bug", "close_bug", "assign_bug",
		"start_testtask", "block_testtask", "close_testtask", "activate_testtask",
		"create_testtask", "edit_testtask", "edit_bug", "confirm_bug",
		"create_story", "create_build", "link_build_stories":
		return true
	}
	return false
}

func sameConnection(left, right zentao.Config) bool {
	return left.Scheme == right.Scheme &&
		left.Host == right.Host &&
		left.Port == right.Port &&
		left.BasePath == right.BasePath &&
		left.AuthMode == right.AuthMode &&
		left.SessionCookie == right.SessionCookie &&
		left.SSOPortal == right.SSOPortal &&
		left.Username == right.Username &&
		left.Password == right.Password &&
		left.ReadOnly == right.ReadOnly
}

func (h *Handler) sessionForLifecycle(lifecycle json.RawMessage) (*zentao.Session, *dbxpluginsdk.PluginError) {
	if len(lifecycle) == 0 || string(lifecycle) == "null" {
		return nil, authRequired("缺少连接信息，无法建立禅道会话")
	}
	var payload connectionPayload
	if err := json.Unmarshal(lifecycle, &payload); err != nil {
		return nil, invalidParams("lifecycle 无法解析")
	}
	if payload.Connection.ID == "" {
		return nil, invalidParams("lifecycle 缺少 connection.id")
	}
	cfg := payload.config()
	if session, ok := h.store.Get(payload.Connection.ID); ok {
		// 已建立的只读会话不能被"省略 read_only"的调用方悄悄放宽：
		// 生命周期没有显式关闭只读时，沿用已建立的只读设置；显式 false 视为
		// 连接配置的正式变更，允许重建。
		if session.Config.ReadOnly && !cfg.ReadOnly && !payload.readOnlyExplicit() {
			cfg.ReadOnly = true
		}
		if sameConnection(session.Config, cfg) {
			return session, nil
		}
		// Credentials or connection settings changed: rebuild, which also stops
		// the previous keep-alive goroutine through Store.Put.
	}
	client, err := zentao.NewClient(cfg)
	if err != nil {
		return nil, toPluginError(err)
	}
	user, err := loginWithTimeout(client, cfg.ConnectTimeout)
	if err != nil {
		return nil, toPluginError(err)
	}
	session := &zentao.Session{Client: client, Config: cfg, User: user}
	h.store.Put(payload.Connection.ID, session)
	return session, nil
}
