# Huya_Pilot

> 工程名仍为 `take_it_easy`（模块名、数据库与二进制不变），产品名为 **Huya_Pilot**。

本地单机、Human-in-the-Loop 的研发工作台：**需求分析 → 编码 → 单元测试 → 提交发布 → 线上监控**。
Go 后端 + Vue 3 前端 + SQLite，所有 Agent 操作调起本机 `claude` CLI 执行。

设计文档：[docs/take_it_easy.md](docs/take_it_easy.md)
数据库变更：[docs/take_it_easy.sql](docs/take_it_easy.sql)

---

## 目录结构

```
cmd/server/                 启动入口（serve / guard-hook）
internal/config/            配置加载（~/take_it_easy/config.yaml）
internal/store/             SQLite 访问层与 schema
internal/model/             数据模型
internal/flow/              11 步流程引擎、分支、交付、监控、文档扫描
internal/claude/            claude CLI 子进程与 stream-json 解析
internal/prompt/            各步骤 Prompt 模板
internal/guard/             红线校验、PreToolUse hook、workspace 安装
internal/gitx/              Git 操作封装
internal/suggest/           候选服务与证据
internal/events/            SSE 事件总线
internal/handler/           API handler（Before-Do-After）
internal/server/            HTTP 路由、SSE、静态资源
internal/web/               前端产物 embed
web/                        Vue 3 + Vite 前端源码
```

需求代码不放进仓库，统一克隆到 `code_dir`（默认 `~/huya_pilot_code`）。

## 环境要求

- Go 1.23+
- Node.js LTS（本机安装在 `~/.local/node`，`node`/`npm` 已链接到 `/usr/local/bin`）
- 本机可用的 `claude` CLI（已登录）
- Git 与可访问 `git.huya.info` 的 SSH 凭据

## 启动

```bash
# 1. 后端依赖（首次）
go mod tidy

# 2. 前端依赖与构建
cd web
npm install
npm run build
cd ..

# 3. 启动
go run ./cmd/server
# 打开 http://127.0.0.1:8787
```

开发模式：`cd web && npm run dev`，Vite 会把 `/api` 代理到 `127.0.0.1:8787`。

首次启动会在 `~/take_it_easy/` 生成 `config.yaml` 和 `take_it_easy.db`。

## 配置（~/take_it_easy/config.yaml）

```yaml
bind: 127.0.0.1
port: 8787
data_dir: ~/take_it_easy
code_dir: ~/huya_pilot_code
claude_bin: claude
# ide_command: open -a GoLand   # 「GoLand 打开」按钮执行的前缀命令，默认自动尝试 open -a GoLand → goland
branch_prefix: zjx
concurrency: 2
step_timeout_minutes: 60
test_timeout_minutes: 30
clone_url_template: git@git.huya.info:projecta/%s.git
repo_group_url: https://git.huya.info/projecta
default_test_branch: feature/test
auto_resolve_conflicts: true
confirm_every_step: true
local_search_roots: [~/goCode, ~/GolandProjects, ~/workspace]
gitlab_api_url: https://git.huya.info/api/v4
# gitlab_token: 建议用环境变量 GITLAB_TOKEN 提供，不要写进配置文件
# notify_webhook: 步骤完成通知的企业微信 webhook；也可用环境变量 NOTIFY_WEBHOOK，或本机 settings 的 notify.webhook
notify_webhook: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=<你的key>"
service_search_groups: [community/server, server/GoServer]
branch_targets:
  acommunity_store_svr: feature/new-test
common_services: [acommunity_store_svr, coupon_svr, acommunity_user]
services:
  - name: acommunity_store_svr
    group: community/server
    aliases: [store, 商城]
  - name: coupon_svr
    group: server/GoServer
    aliases: [coupon, 优惠券]
```

工作区布局（目录名与分支名一致）：

```
~/huya_pilot_code/feature/zjx_<需求slug>/
  acommunity_store_svr/      # 主服务（第一个输入的服务）
    docs/<需求名称>/         # 全部文档与产物（生成在此）
  coupon_svr/
  logs/
  .claude/                   # guard.sh + settings.json（流程第一步生成）
```

## 使用流程

1. 新建需求：填写名称、类型（feature/fix）、服务名。服务输入框支持对常用服务做模糊搜索（来自 `config.yaml` 的 `common_services`，别名来自 `services`），点击候选或回车添加，也支持直接输入未配置的服务名与逗号分隔批量添加。
2. 系统自动生成分支短名（AI 生成，失败时回退拼音，单词之间用 `_` 分隔）与 `feature/zjx_*` / `fix/zjx_*` 分支，代码目录固定为 `<code_dir>/<分支名>`；并登记服务，未知服务会在第一步按 `service_search_groups` 自动搜索仓库地址。第一步还会在主服务（第一个输入的服务）仓库的 `docs/<需求名>/` 下创建需求目录，可在页面右上方点击「打开需求目录」直接在 Finder 中打开，把需求文档移入该文件夹；点击「GoLand 打开」则用本机 GoLand 打开 `<code_dir>/<分支名>` 工作区目录。
3. 点击「开始流程」，11 步依次执行；`confirm_every_step` 默认开启，**每一步执行完都会停在关卡，等你确认后才执行下一步**。进入第 2 步前会弹出「补充口述需求」窗口：没有文档的需求直接输入口述内容，需求目录里已有文档可跳过；提交后自动开始第 2 步。确认第 6 步（最小修改半径复查）时可勾选是否需要第 7 步拆分需求文档，**默认不拆分**，勾选后才执行，否则跳过并直接进入第 8 步「配置-监控」。
4. 「执行详情」抽屉展示 Agent 的思考输出、关键指令（Bash、写文件、编辑、检索、Skill 等）与关卡状态，过滤空日志和无关工具调用；执行中的步骤会显示计时与最近动作，便于判断是否卡住；支持回退到该步、单步重跑 / 干净上下文重跑。
5. 右上角「查看」下拉菜单包含「文档」「执行记录」「执行详情」；「文档」可对需求分析报告、需求描述等 Markdown 产物做预览，执行记录中的需求描述、问答记录、测试报告、发布草案等章节也会按文档条目列出，可直接查看。
6. 第 5 步是交互式问答：每轮追问会弹出窗口，问题带背景说明，选项带具体含义与影响，Agent 会推荐每个问题的选项并默认选中、展示推荐理由；按 A/B/… 选择或选「其他」自行填写，每题都有备注项。问答结束时 Agent 会给出 TDD/SDD 推荐，系统自动结束第 5 步并进入第 6 步；旧数据或未给出推荐时，可点右上角「结束问答」手动选择开发模式。
7. 第 8 步「配置-监控」确认时选择监控方案 `a` 或 `b`（默认 `b`）；第 11 步交付时由 Agent 扫描本分支实际改动/新增的接口，并引用具体需求文档路径（如 `docs/支付渠道提示气泡/需求解析整理.md`），生成监控 Prompt 与 HTML 报告模板。
8. 需要补服务时，点左下角「服务」，系统会给出候选与证据。
9. 删除需求：在左侧需求卡片上向左滑动，点弹出的「删除」，输入完整需求名确认后，会移除该需求在项目中的全部记录，并删除 `<code_dir>/<分支名>` 工作区目录（含已克隆的服务仓）。若流程正在执行，会先强制终止相关进程再删除。
10. 经验库：点左下角「经验库」，分为两栏：
    - **任务级 Skills**：把当前需求会话沉淀为 1 个 Skill + 若干 RAG 记录，同一会话重复沉淀会覆盖旧数据；后续步骤与对话按服务名/模块/关键词自动检索并注入。
    - **约定**：你对 Agent 的行为要求（例如「修改前先确认工作区、禁止私自 git restore」），可「从当前会话沉淀」或「新建约定」；所有步骤与对话都会注入，且优先级高于任务级经验。
    两栏都支持查看、编辑、删除；「让 Agent 优化」可勾选多个 Skill 并输入要求，由 Agent 重写描述、适用场景、内容与标签（名称保持不变）。
11. 停止对话：Agent 执行中，聊天框的「发送」会变成「停止执行」，点击会立即取消当前 claude 子进程并保留流程状态；也可以点执行卡片上的「停止执行」。步骤执行中可点右上角「停止本步」，关卡弹窗或执行详情里可「跳过本步」。
12. 执行记录：右上角「查看 → 执行记录」可查看单份汇总记录。第 2/5/6/8/10/11 步的产出（需求描述、问答、评审、编码说明、测试报告、发布草案/记录）不再拆成多个 md 文件，统一写入 `~/take_it_easy/records/<slug>/执行记录.md`。
13. 设置：左下角「设置」可查看并编辑每一步的提示词。第 2–10 步的提示词保存后下一次执行即生效；第 1、11 步由系统规则执行，不调用模型。模板支持 `{{requirement_name}}`、`{{docs_dir}}`、`{{services}}` 等占位符，可随时「恢复默认」。
14. 步骤通知：每次步骤执行结束（等待确认 / 已完成 / 失败 / 跳过）会异步推送企业微信消息，包含需求标题、分支、步骤、状态、耗时与完成时间；配置 `notify_webhook`、环境变量 `NOTIFY_WEBHOOK` 或 settings 的 `notify.webhook` 后生效，发送失败只记日志、不影响流程。

## 红线

以下动作在两层被拦截（后端校验 + workspace `.claude` PreToolUse hook）：

- 合并或 push **master**
- 发布**生产环境**（`cd-dev` / `cdctl` + prod）
- `git push --force`、`git reset --hard`
- `sudo`、宽泛删除
- 读取 `.ssh` / `.aws` / `.env` 等凭据
- 写入工作区之外的路径
- 修改 `guard.sh` / `settings.json`

测试环境发布仍需人工确认；生产环境只生成草案。

## 已知限制 / 注意

- `claude` 的 `--permission-mode bypassPermissions` 与 hook 行为可能随 CLI 版本变化，升级后请先在空 workspace 验证。
- 本机没有 `branch-diff-test-cases` skill，第 10 步会使用内置等价流程并在产物中注明。
- 终止需求目前只停止后续调度，不会立刻杀死正在运行的 claude 子进程。
- 所有代码与文档会发送给模型服务（通过本机 claude），这是预期行为。
- 首次 `go mod tidy` 需要网络访问 Go module 代理。

## 接口

REST + SSE，统一前缀 `/api`。详见设计文档第 11 节。SSE 地址：

```
GET /api/requirements/{id}/events
```

服务端以 `data: {id,type,requirement_id,step_id,payload,created_at}` 推送，浏览器断线重连时可通过 `Last-Event-ID` 补发。
