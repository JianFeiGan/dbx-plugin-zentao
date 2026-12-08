# 禅道 Pro DBX 插件

在 DBX 里浏览和维护禅道的产品、Bug、测试单与需求，并把同样的能力通过 MCP 工具开放给 AI。

当前版本 **0.17.2**。

## 功能

**工作台**

- 产品切换、Bug 页签（未关闭 / 所有 / 指派给我 / 由我创建…）、模块筛选、全文搜索、按筛选导出 CSV
- Bug 详情：复现步骤、历史、模块路径；确认 / 编辑 / 指派 / 解决 / 关闭
- 复现步骤里的站内图片会补全为绝对地址；若站点要求会话导致加载失败，改由 sidecar 代取并内联为 data URI
- 步骤里的图片支持点击查看大图（遮罩层，点击任意处或 Esc 关闭）
- 解决 Bug 时「解决版本」默认取该 Bug 的**影响版本**，版本下拉按所属迭代加载，与新建时口径一致
- **一键解决**：按所属迭代 / 影响版本筛选「指派给我」且未解决的 Bug，批量解决；解决版本默认取各自的影响版本，逐条汇报成功与失败
- 测试单：待测版本与状态页签、详情（关联需求、关联 Bug、版本描述）、提交测试、编辑、开始 / 阻塞 / 关闭 / 激活
- 需求：按产品 / 按迭代两种范围，需求详情（描述、验收标准、关联 Bug、历史）
- **版本**：按迭代列出版本，创建版本（名称/构建者/日期/描述），关联需求（勾选迭代需求或填 ID），直接提交测试
- **创建需求**：迭代联动表单（模块/计划/评审人/优先级），支持「指派评审人」或「不需要评审」，描述与验收标准富文本
- 一键确认指派给我且未确认的 Bug
- 每个连接可单独配置 MCP 允许的工具，并查看最近 200 条调用记录（`mcp/settings/get|set`、`zentao/audit`）
- 新建/编辑表单里的大列表（迭代、模块、版本、负责人、指派、需求、任务）都是可输入筛选的下拉；必填项在提交前校验

**富文本**

- 复现步骤、版本描述是富文本编辑器：加粗 / 斜体 / 下划线 / 有序无序列表 / 链接 / 代码块 / 表格，外加「源码」切换
- 可直接从网页粘贴，粘贴内容按白名单清洗（保留结构、链接、图片、`class` 与排版样式，剔除脚本与事件属性）
- 后端对纯文本入参自动分段转 `<p>`，AI 通过 MCP 传纯文本也不会丢换行

**站内链接**

- 禅道返回的相对链接渲染时还原成绝对地址
- 点击由插件接管、阻止工作台被导航；宿主支持 `host.openUrl` 时交给系统浏览器打开，否则退化为复制链接
- 本插件未在 manifest 声明 `host.openUrl:<origin>` 权限（禅道部署域名因环境而异，无法声明固定 origin），因此默认行为是**复制链接**；需要直接打开时请自行在本地构建版本里声明你的禅道域名

**MCP**

37 个工具：22 个只读 + 15 个写。写工具需要两层授权：DBX 的 MCP 全局授权，以及连接内的「AI/MCP · 权限设置」（默认只放行只读工具）。

只读：`get_current_user`、`list_products`、`list_modules`、`list_bugs`、`get_bug`、`search_bugs`、`export_bugs`、`list_testtasks`、`list_my_testtasks`、`get_testtask`、`list_testtask_cases`、`list_stories`、`get_story`、`list_story_modules`、`list_projects`、`list_project_stories`、`list_builds`、`list_tasks`、`list_users`、`get_bug_form_options`、`get_testtask_form_options`

写：`create_bug`、`edit_bug`、`confirm_bug`、`resolve_bug`、`close_bug`、`assign_bug`、`create_testtask`、`edit_testtask`、`activate_testtask`、`start_testtask`、`block_testtask`、`close_testtask`

新增的 4 个工具：`create_build`、`link_build_stories`、`get_story_form_options`、`create_story`（源码来自早期的 Rust 实现，已移植为 Go）。

`list_my_testtasks` 走禅道「我的地盘 → 我的版本」，天然按负责人过滤、跨全部产品：`scope=open` 未完成、`done` 已完成。

## 认证

### SSO 免密登录

适用于部署了统一登录门户的禅道：连接表单选「SSO 免密登录」，填**门户账号 + 密码 + 登录中心地址**，不需要粘贴 Cookie。插件按登录中心自己的流程走一遍（与浏览器一致）：

```
GET  /index_entry.php     拿门户会话
POST /sign_in.php         账号密码登录
GET  /main.php            读该账号的「禅道项目管理系统」免密链接
GET  <免密链接>            禅道校验后下发 zentaosid
```

- **登录中心地址必须由使用者提供**：门户地址因部署而异，没有通用默认值，留空时登录会报「SSO 登录需要填写登录中心地址」
- 这套门户流程适用于「统一登录门户 + 免密跳转」的部署方式；不是禅道标准功能，没有此类门户的环境请用下面两种方式
- **会话失效会自愈**：日常请求遇到 `auth_required`、以及保活 ping 失败时，都会自动重走这条链路换新会话
- 密码通过宿主 secret 通道保存，不写配置文件、不进日志
- 门户若走 HTTP，登录时表单会明文提交密码——这是门户自身既有的行为，请按内网信任边界使用

### 会话 Cookie（手动）

浏览器登录禅道后复制 `zentaosid` 粘贴。有效期取决于服务端 session，失效后需要重新粘贴。

- 连接期间默认每 300 秒 ping 一次 `my-profile.json` 保活（`keep_alive_secs` 可调，0 关闭）
- 失效时工作台顶部出现「更新会话」按钮：点一下打开宿主的连接表单，粘完新 Cookie 保存后自动探测并恢复，不用重新连接
- Cookie 字段既接受裸值，也接受整段 `zentaosid=...`

### 禅道本地账号密码

仅当禅道账号有本地密码且未被 SSO 强制拦截时可用，走 `md5(md5(密码)+rand)` 登录。

## 安装

从 [Releases](https://github.com/JianFeiGan/dbx-plugin-zentao/releases) 下载对应平台的 `.dbxp`（未签名开发包），在 DBX → 插件中心 → 开发者选项 → 安装本地 `.dbxp`（未签名包需先允许）。

新建连接时填你自己的禅道地址：主机（如 `zentao.example.com`）、端口 `443`、上下文路径（禅道 Pro 常见为 `/pro`），认证方式按上面选一种。

## 构建

```bash
cd backend && go build -trimpath -o ../bin/dbx-plugin-zentao . && cd ..
npx --yes @dbx-app/plugin-cli@0.1.9 package .
```

产物在 `dist/`，打包器会把可执行文件改写为 `bin/<target>/dbx-plugin-zentao`。

- macOS Apple Silicon 可直接打本机包
- **Windows 需要交叉编译**：`dbx-plugin package` 不允许跨平台，需 `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build` 后按同样的包结构组装（`bin/windows-x64/dbx-plugin-zentao.exe`）
- 正式发布由仓库内 `.github/workflows/plugin-release.yml` 在打 tag 时生成 5 平台未签名包

## 测试

```bash
cd backend && go test -race ./...
cd ../scripts && python3 -I smoke.py ../bin/dbx-plugin-zentao

# 前端（需要 npm i linkedom）
node scripts/ui_sanitize_test.mjs      # 清洗器 35 项（XSS 攻击向量 + 白名单保留）
node scripts/ui_richtext_test.mjs      # 富文本字段 16 项
node scripts/ui_links_test.mjs         # 站内链接 16 项
node scripts/ui_renew_test.mjs         # 会话续期 11 项
node scripts/ui_bulk_resolve_test.mjs  # 一键解决筛选与分页 8 项
node scripts/ui_fidelity_check.mjs <真实禅道HTML>   # 清洗保真度体检
```

`smoke.py` 起一个假禅道，用真实 sidecar 跑 `plugin/initialize → connection/connect → zentao/* → mcp/call` 全链路，并校验 MCP 工具清单与 `manifest.json` 一致。

`scripts/real_e2e.py` 对真实实例跑端到端检查（需要自备测试禅道与账号）：`ZENTAO_COOKIE` 必填，`ZENTAO_HOST` / `ZENTAO_BASE_PATH` / `ZENTAO_PRODUCT_ID` / `ZENTAO_BUG_ID` / `ZENTAO_TESTTASK_ID` / `ZENTAO_MODULE_NAME` 按你的实例设置。

## 已知限制

- 测试单用例页只展示禅道返回的关联用例；多数测试单未关联用例时页面为空，属禅道侧数据状况
- `bug-comment` 对普通 QA 账号返回 `user-deny`，Bug 备注未实现
- 需求支持新建，暂不支持编辑
- 站内链接默认退化为复制（见「站内链接」一节）

## 安全与数据

- 网络访问仅限连接里配置的禅道地址与（启用 SSO 时的）登录中心地址，无遥测
- 密码 / Cookie 经宿主 secret 通道保存；sidecar 只放内存，不写日志
- sidecar 写入的文件只有插件数据目录下的 MCP 权限设置与审计记录（`DBX_PLUGIN_DATA_DIR`）
- 导出的 CSV 由工作台发起下载，不落盘

## License

Apache-2.0
