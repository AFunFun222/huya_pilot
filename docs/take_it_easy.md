# Huya_Pilot — 设计文档

> 产品名：Huya_Pilot（工程名：take_it_easy）
> 版本：v1.0（2026-12-06，基于两轮需求对齐）
> 定位：本地单机、Human-in-the-Loop 的「需求分析 → 编码 → 单元测试 → 提交发布 → 线上监控」对话式工作台。
> 读者：本项目的实现者与后续参与开发的 Agent。

---

## 1. 目标与边界

### 1.1 一句话目标

用一个本地 Web 应用把 11 步研发流程串起来：每一步都由本机 `claude` CLI 执行，执行过程实时可见，关键节点必须由人确认后才继续，最终产出可直接提交的代码、测试报告、配置变更文档与线上监控方案。

### 1.2 一期范围

- 单机、单用户、本地运行；浏览器访问 `http://127.0.0.1:8787`。
- 一个需求对应一个 workspace，workspace 内可包含多个服务仓库。
- 需求列表、对话、流程状态、执行事件、产物索引全部落 SQLite。
- 调起本机 `claude` 以 headless 模式执行各步骤。
- 自动权限仅在 workspace 内生效，红线命令一律拦截。
- 第 11 步只允许「提交 / 推送 / 合并到测试分支 / 发布测试环境（需确认）」，生产发布只生成草案。
- 第 8 步选择监控方案；第 11 步交付时由 Agent 扫描本分支实际接口并引用具体文档路径，生成监控 Prompt 与 HTML 模板，不代跑线上监控。

### 1.3 明确不做

- 不做账号、权限、多租户、远程部署。
- 不自动合并 master，不自动发布生产环境（**红线**）。
- 不自动创建 MR（只生成链接/命令）。
- 不托管代码仓库，不替代 GitLab。
- 不内置 PDF/XLSX 解析引擎，解析交给 claude 会话内的 skill。
- 不做移动端适配（仅保证 1280px 及以上桌面体验）。

---

## 2. 术语

| 术语 | 含义 |
| --- | --- |
| 需求（Requirement） | 一条研发任务，绑定一个 workspace、一组服务仓、一条对话、一条 11 步流程 |
| Workspace | 需求的工作目录，服务仓直接克隆在其根下 |
| 服务（Service） | 一个独立 Git 仓库，如 `acommunity_store_svr` |
| 步骤（Step） | 11 步流程中的一步，有独立状态、输入、输出、日志 |
| 关卡（Gate） | 必须人工确认才能继续的暂停点 |
| 红线（Red Line） | 任何情况下都不允许由 Agent 执行的操作 |
| 执行弹窗 | 实时展示当前步骤 Agent 输出、工具调用、耗时与失败的浮层 |
| 开发模式 | TDD（测试驱动）或 SDD（规格驱动） |

---

## 3. 总体架构

```
┌─────────────────────────────────────────────────────────────┐
│ 浏览器：Vue 3 + Vite（GPT 式对话 / 左侧需求列表 / 执行弹窗）      │
│   REST + SSE                                                 │
└───────────────────────────┬─────────────────────────────────┘
                            │ 127.0.0.1:8787
┌───────────────────────────▼─────────────────────────────────┐
│ Go 后端（单二进制，go:embed 前端产物）                          │
│  ├─ API 层（net/http 或 chi）                                 │
│  ├─ 流程引擎（状态机 / 关卡 / 重跑 / 恢复）                     │
│  ├─ 任务执行器（worker pool，每需求串行，全局并发 2）           │
│  ├─ Claude Runner（exec + stream-json 解析 + session 管理）    │
│  ├─ Git 服务（clone / 分支 / diff / commit / push / merge）    │
│  ├─ 服务发现（关键词 + 依赖 + 历史共现）                        │
│  ├─ 红线守卫（后端校验 + PreToolUse hook 双保险）               │
│  └─ 事件总线（SSE 广播 + 落库）                                │
└───────────────┬──────────────────────────┬──────────────────┘
                │                          │
        SQLite（全局单库）          本机 claude CLI（headless）
```

### 3.1 技术栈

| 层 | 选型 | 说明 |
| --- | --- | --- |
| 后端 | Go 1.26 | 单二进制；`modernc.org/sqlite`（免 CGO，便于分发） |
| 前端 | Vue 3 + Vite + TypeScript | Node LTS（已授权安装） |
| 数据库 | SQLite 3 | WAL 模式；全局 `take_it_easy.db` |
| 实时 | SSE | 单向事件流，断线可重放 |
| Agent | 本机 `claude` CLI 2.1.x | headless + `--output-format stream-json` |
| 样式 | 原生 CSS + 设计变量 | 简约白，不引入重型 UI 框架 |

### 3.2 部署形态

- 开发：`go run ./cmd/server` + `npm run dev`（Vite 代理 `/api`）。
- 运行：`take_it_easy serve --port 8787`，仅监听 `127.0.0.1`。
- 数据目录固定为 `~/take_it_easy/`（可用 `--data-dir` 覆盖）。

---

## 4. 工作区与目录

每个需求一个目录，**服务仓直接置于需求目录下**（目录名与分支名一致，根目录由 `code_dir` 决定，默认 `~/huya_pilot_code`）：

```
~/take_it_easy/
├── take_it_easy.db                  # 全局数据库（所有需求）
└── config.yaml                      # 全局配置

~/huya_pilot_code/
└── feature/zjx_requirement1/        # 一个需求（目录名 = 分支名）
    ├── acommunity_store_svr/        # 服务仓（直接克隆在此）
    ├── coupon_svr/
    ├── docs/
    │   └── requirement1/            # 本需求全部文档
    │       ├── 需求描述.md
    │       ├── 需求解析整理.md
    │       ├── 需求分析报告.md
    │       ├── 问答记录.md
    │       ├── 最小修改半径评审.md
    │       ├── 拆分/                 # 第 7 步拆分出的子文档
    │       │   ├── 01-目标与范围.md
    │       │   └── ...
        │       ├── config/               # 仅在有 SQL/Apollo 变更时生成
        │       │   ├── requirement1.sql
        │       │   └── requirement1_apollo.yaml
        │       ├── 测试报告.md
        │       ├── 发布草案.md
        │       └── 监控方案.md
        ├── logs/
        │   ├── step-01/events.jsonl
        │   └── ...
        └── .claude/
            ├── settings.json        # 本 workspace 的 hook 与权限配置
            └── guard.sh             # 红线守卫脚本（由后端生成，只读）
```

约定：

- 需求文档**不写入业务仓库**，保持业务仓干净；若某类文档必须随代码提交（如 proto 说明），在提交前显式复制并在关卡中提示。
- `logs/` 只保留最近 30 天，超期压缩或清理（可配）。
- 服务仓目录名 = 服务名；clone URL 与分支信息落库。

---

## 5. 数据模型

全局单库，核心表如下（DDL 遵守项目规范：不使用 `NOT NULL`，统一用 `DEFAULT` 默认值）。

```sql
CREATE TABLE requirements (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  name           TEXT DEFAULT '',          -- 需求名称（展示用）
  slug           TEXT DEFAULT '',          -- 英文下划线，用于分支名与目录
  category       TEXT DEFAULT 'feature',   -- feature | fix
  branch_name    TEXT DEFAULT '',
  workspace_path TEXT DEFAULT '',
  repo_group_url TEXT DEFAULT '',          -- 如 https://git.huya.info/projecta
  status         TEXT DEFAULT 'draft',     -- draft|running|waiting_human|completed|archived|aborted|failed
  current_step   INTEGER DEFAULT 0,
  dev_mode       TEXT DEFAULT '',          -- tdd|sdd
  monitor_plan   TEXT DEFAULT 'b',         -- a|b
  monitor_plan_confirmed INTEGER DEFAULT 0,
  created_at     INTEGER DEFAULT 0,
  updated_at     INTEGER DEFAULT 0
);

CREATE TABLE requirement_repos (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  service_name   TEXT DEFAULT '',
  clone_url      TEXT DEFAULT '',          -- git@git.huya.info:projecta/.../xxx.git
  local_path     TEXT DEFAULT '',
  branch_name    TEXT DEFAULT '',
  base_commit    TEXT DEFAULT '',          -- 分支创建时的基线，供 diff
  clone_status   TEXT DEFAULT 'pending',   -- pending|cloned|failed
  branch_status  TEXT DEFAULT 'pending',   -- pending|created|failed
  created_at     INTEGER DEFAULT 0,
  updated_at     INTEGER DEFAULT 0
);

CREATE TABLE requirement_steps (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  step_no        INTEGER DEFAULT 0,        -- 1..12
  step_key       TEXT DEFAULT '',          -- branch|requirement_md|parse|analysis|grill|review_radius|split|code|config_docs|test|deliver|monitor
  status         TEXT DEFAULT 'pending',   -- pending|running|waiting_human|succeeded|failed|skipped
  attempt        INTEGER DEFAULT 0,
  input_json     TEXT DEFAULT '{}',
  output_json    TEXT DEFAULT '{}',
  error_msg      TEXT DEFAULT '',
  started_at     INTEGER DEFAULT 0,
  finished_at    INTEGER DEFAULT 0,
  updated_at     INTEGER DEFAULT 0
);

CREATE TABLE agent_sessions (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  session_id     TEXT DEFAULT '',          -- claude session id
  purpose        TEXT DEFAULT 'main',      -- main|clean_retry
  is_active      INTEGER DEFAULT 1,
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE step_events (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  step_id        INTEGER DEFAULT 0,
  seq            INTEGER DEFAULT 0,
  type           TEXT DEFAULT '',          -- log|tool|assistant|result|error|gate|redline
  payload_json   TEXT DEFAULT '{}',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE messages (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  role           TEXT DEFAULT '',          -- user|assistant|system
  kind           TEXT DEFAULT 'text',      -- text|gate|result|artifact
  content        TEXT DEFAULT '',
  related_step   INTEGER DEFAULT 0,
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE documents (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  doc_type       TEXT DEFAULT '',          -- requirement|parsed|analysis|qa|radius|split|test|release|monitor
  path           TEXT DEFAULT '',
  source_files   TEXT DEFAULT '[]',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE artifacts (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  kind           TEXT DEFAULT '',          -- sql|apollo|trpc|report|prompt|other
  path           TEXT DEFAULT '',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE service_candidates (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  service_name   TEXT DEFAULT '',
  clone_url      TEXT DEFAULT '',
  evidence_json  TEXT DEFAULT '[]',        -- [{type, summary, ref}]
  score          INTEGER DEFAULT 0,
  decision       TEXT DEFAULT 'pending',   -- pending|accepted|rejected
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE redline_audits (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  step_id        INTEGER DEFAULT 0,
  command        TEXT DEFAULT '',
  verdict        TEXT DEFAULT '',          -- allowed|denied|confirmed
  reason         TEXT DEFAULT '',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE settings (
  key            TEXT PRIMARY KEY,
  value          TEXT DEFAULT '',
  updated_at     INTEGER DEFAULT 0
);
```

索引（查询前先确认存在）：

```sql
CREATE INDEX idx_req_status ON requirements(status, updated_at);
CREATE INDEX idx_repo_req ON requirement_repos(requirement_id);
CREATE INDEX idx_step_req ON requirement_steps(requirement_id, step_no);
CREATE INDEX idx_event_req_step ON step_events(requirement_id, step_id, seq);
CREATE INDEX idx_msg_req ON messages(requirement_id, created_at);
CREATE INDEX idx_cand_req ON service_candidates(requirement_id);
```

---

## 6. 状态机与人工关卡

### 6.1 需求状态

```
draft ──start──▶ running ──gate──▶ waiting_human ──confirm──▶ running
                  │                     │
                  ├──全部完成──▶ completed ──归档──▶ archived
                  ├──执行失败──▶ failed ──重试──▶ running
                  └──用户终止──▶ aborted
```

- `waiting_human` 是「正在进行的」与「历史」的分界依据：未完成的需求（含等待确认）都在「正在进行」分组。
- 「历史」分组包含 `completed`；`archived / aborted` 收进底部折叠区。

### 6.2 步骤状态

```
pending → running → succeeded
                 ├→ waiting_human → running（确认后）
                 ├→ failed → running（重试）
                 └→ skipped
```

每个步骤支持：`重跑`（重置该步状态，保留历史 attempt）、`跳过`（仅限非红线步骤）、`干净上下文重跑`（新 claude session）。

### 6.3 人工关卡（Gate）

> `confirm_every_step` 默认开启：11 步中每一步执行完成后都会停在 `waiting_human`，人工确认后才执行下一步；设为 `false` 时恢复为仅内置关卡暂停。

| Gate | 位置 | 人需要确认什么 |
| --- | --- | --- |
| G0 | 创建需求后 | 服务清单（含系统建议的漏配服务及证据） |
| G1 | 第 1 步后 | 各仓分支已创建，基线 commit 正确 |
| G2 | 第 3 步后 | 多格式解析结果与整理稿是否完整 |
| G3 | 第 4 步后 | 需求分析报告是否认可 |
| G4 | 第 5 步后 | 两轮问答完成，TDD/SDD 模式确认 |
| G5 | 第 6 步后 | 最小修改半径方案通过 |
| G5.5 | 第 7 步后 | 拆分文档覆盖完整、可直接执行 |
| G5.6 | 第 8 步后 | SQL/Apollo 配置文档确认；监控方案 a/b 选择 |
| G6 | 第 9 步后 | 各仓代码变更完成，确认可进入测试 |
| G7 | 第 10 步后 | 测试报告通过（失败时可要求修复重跑） |
| G8 | 第 11 步 | 逐仓确认 commit/push、合并测试分支、测试环境发布；确认发布草案与监控方案 |

关卡呈现格式固定为三段：**做了什么 + 产物路径 + 需要你决定什么**。

### 6.4 步骤完成通知

- 每次步骤执行结束（等待确认 / 已完成 / 失败 / 跳过）都会异步推送企业微信 webhook 消息。
- 内容：需求标题、分支、步骤编号与名称、状态、执行耗时、完成时间；失败时附错误原因。
- 配置优先级：`config.yaml` 的 `notify_webhook` → 环境变量 `NOTIFY_WEBHOOK` → 本机 settings 的 `notify.webhook`（可通过 `PATCH /api/settings` 写入）。未配置时静默跳过。
- 推送失败只记录日志，不影响流程状态。

---

## 7. 11 步流程定义

> 所有步骤由 `claude` 在 workspace 内执行；Go 侧负责编排、落库、推送事件、执行关卡。skill 以提示词形式写入该步的 prompt。

### Step 1 — 创建分支

- 输入：需求名、类型（feature/fix）、服务清单、仓库组地址。
- 动作：
  1. 创建 `<code_dir>/<branch>/`（默认 `~/huya_pilot_code/feature/zjx_<slug>/`）。
  2. 逐仓 `git clone <clone_url>`（SSH，复用本机凭据）。
  3. **新克隆的仓库默认在 master**，直接 `git checkout -b <branch>`。
  4. 若仓库已存在：先 `git checkout master && git pull origin master`，再 `git checkout -b <branch>`；存在未提交变更则中止该仓并提示，不自动 stash。
  5. 记录 `base_commit`。
  6. 在主服务（第一个输入的服务）仓库下创建 `docs/<需求名>/`，供人工放入原始需求文档；页面右上角「打开需求目录」可在 Finder 中直接打开该目录，「GoLand 打开」则用本机 GoLand 打开 `<code_dir>/<branch>/` 工作区目录（可通过 `ide_command` 配置启动命令）。
- 分支规则：新功能 `feature/zjx_<slug>`；修复 `fix/zjx_<slug>`。`zjx` 为可配置前缀（默认 `zjx`），`slug` 由需求名生成（英文下划线分隔，可手改）。
- 产物：`requirement_repos` 记录、主服务仓 `docs/<需求名>/`。
- 关卡：G1。

### Step 2 — 需求描述转 Markdown

- 前置：首次进入本步时暂停并弹出「补充口述需求」窗口。没有文档的需求直接输入口述内容；需求目录里已有文档时可跳过。提交后写入 `requirement.description` 并自动开始本步。
- 输入：口述需求、需求目录中的文档（第 3 步解析）、聊天中的补充说明。
- 动作：由 claude 整理为结构化 md（背景、目标、范围、非目标、验收点、涉及服务）。口述内容为空且未跳过时不会启动本步。
- 产物：执行记录中的「2. 需求描述」章节（`<data_dir>/records/<slug>/执行记录.md`）。
- 关卡：并入 G1（可与分支确认一起看）；口述窗口是进入本步前的前置弹窗，不计入步骤状态流转。

### Step 3 — 多格式解析与需求整理

- 动作：只扫描本需求目录 `docs/<需求名>/`（含子目录），不扫描工作区其他目录或其他需求的存量资料：
  - `.pdf` → 调用 skill `/pdf` 提取内容；
  - `.xlsx` → 调用 skill `/xlsx` 解析数据；
  - `.png/.jpg` → 使用 Claude 多模态识图做 OCR（不额外安装 OCR 引擎）。
- 汇总为一份带来源标注的整理稿：每个要点注明来自哪个文件/页码/单元格。
- 产物：`docs/<需求名>/需求解析整理.md`。
- 失败策略：单文件失败记录原因并继续；全部失败则步骤失败，允许重试。
- 关卡：G2。

### Step 4 — 深度需求分析

- 动作：调用 skill `/requirements-analysis`，结合 codegraph 做影响面分析（仓库无 `.codegraph/` 时先执行 `codegraph init` 建索引），输出：
  - 目标、范围、非目标
  - 涉及服务/模块/接口清单
  - 影响面与风险
  - 任务拆解与验收标准
- 产物：`docs/<需求名>/需求分析报告.md`。
- 关卡：G3。

### Step 5 — grill-with-docs 两轮问答与开发模式

- 动作：调用 `mattpocock-skills:grill-with-docs`（缺失时用同款内置提示词）：
  - 首轮：明确对**需求文档**的理解（范围、边界、验收、歧义点）。
  - 次轮：明确对**具体实现**的理解（模块、接口、数据结构、迁移、测试策略）。
  - 至少两轮；用户可要求继续追问。
  - 每轮末尾输出结构化问题 JSON，前端渲染为弹窗：问题包含完整题干与背景说明，每题提供 A/B/… 选项（选项含具体含义与影响）、可选的「其他」自填项和备注框；Agent 会给出 recommended 与推荐理由，界面默认选中推荐项。用户提交后按「选项 + 备注」回传给 Agent。
- 结束后由 Agent 推荐开发模式：
  - **TDD**：对已有功能升级、需要回归保护时推荐；
  - **SDD**：近乎全新的模块，规格 → 编码 → 补测试 → 评审时推荐。
- 最终由人选择，写入 `requirements.dev_mode`。Agent 在问答闭环时输出 `<!--dev_mode:tdd|sdd-->` 标记，引擎自动完成第 5 步并以推荐模式启动第 6 步；旧数据或缺少标记时，前端提供「结束问答」弹窗手动确认。
- 产物：执行记录中的「5. 问答记录」章节（含完整对话与推荐）。
- 交互：该步骤为对话式，流程停在 `waiting_human`，直到问答闭环自动前进或由用户手动结束。
- 关卡：G4。

### Step 6 — 最小修改半径复查

- 动作：重新扫描实现方案，检查：
  - 是否触碰无关模块/公共库；
  - 是否有更小的替代方案；
  - 是否影响已有接口/数据结构/SQL；
  - 是否可加开关降级。
- 产物：执行记录中的「6. 最小修改半径评审」章节，列出「计划改动文件 / 风险等级 / 替代方案」。
- 关卡：G5。

### Step 7 — 拆分需求分析文档

- 动作：把分析报告拆成多个可独立执行的子文档，放入新建 folder。
- 产物：`docs/<需求名>/拆分/01-xxx.md`、`02-xxx.md`……每份含范围、验收点、涉及文件、依赖关系。
- 文档提交：本步完成后在主服务仓库执行 `git add . && git commit && git push`，将 docs 相关改动作为一个独立 commit 推送到当前分支。
- 关卡：G5.5（拆分结果确认）。是否执行拆分在确认第 6 步时勾选，**默认不拆分**；勾选后才执行，否则跳过本步直接进入第 8 步（配置-监控）。

### Step 8 — 配置-监控

- 配置文档动作：对本次新增/变更的数据库与 Apollo 配置按需产出文档，只生成真实存在变更的文件：
  - 若涉及表结构或数据迁移：`docs/<需求名>/config/<需求名>.sql`，不使用 `NOT NULL`，用 `DEFAULT`；附索引检查结论；**所有变更合并到这一份 SQL 文件，禁止拆成多个 .sql**；
  - 若涉及 Apollo 配置新增/变更：`docs/<需求名>/config/<需求名>_apollo.yaml`：Apollo 配置项、默认值、作用域、回滚方式；
  - 没有某类变更就不生成对应文件（无空 .sql、无空 .yaml、无「本次无变更」占位文件）；全部无变更时不创建 config 目录，仅在回复中说明；
  - 不生成 `trpc_go.yaml` 或其他空配置文件。
- 配置要求：SQL 变更与代码变更一一对应；配置项注明默认值、作用域、回滚方式。
- 监控方案：确认本步时选择 a 或 b（默认 b），具体监控 Prompt 在第 11 步生成：
  - **方案 a（2 小时高频）**：前 30 分钟每 10 分钟一份报告，后 90 分钟每 20 分钟一份，2 小时停止并汇总。
  - **方案 b（24 小时递减）**：前 1 小时每 15 分钟一份，之后每小时一份，24 小时停止并汇总。
- 产物：`docs/<需求名>/config/*`（有变更时才产生）。
- 关卡：G5.6（配置文档确认 + 监控方案 a/b 选择）。

### Step 9 — 协议检索与编码

- 动作：
  1. 先阅读 `docs/<需求名>/config/` 下的 SQL 与 Apollo 配置文档；
  2. 若仓库无 `.codegraph/`，先执行 `codegraph init` 建索引；索引成功则调用 codegraph（MCP 或 `codegraph explore`）搜索已有协议与接口范式（handler 结构、错误码、RPC 定义、DAO 模式）；只有 init 失败才退回代码检索并在弹窗标注。
  3. 调用 skill `/proto-interface` 进行开发。
  4. 硬性约束：代码必须符合 `/go-coding-standards` 与全局 CLAUDE.md：
     - `handler.NewXXX` + Before-Do-After；
     - 统一 `errs.New(code, msg)`；
     - DAO 更新校验 affected rows；
     - 禁止在 for 循环内做 DAO/Redis/RPC；
     - 事务最小化；SQL 避免 `OR` 并确认索引；
     - 多锁逐个 defer 解锁；
     - 类型转换用 `gconv`，禁止 `strconv`；
     - 金额/精度用 `int64`(×10000) 或 decimal，禁止浮点；
     - 定时任务用 `updateTime`；
     - 不主动生成 `_test.go`（单测统一在 Step 10）。
- 产物：各服务仓代码变更 + 执行记录中的「9. 编码说明」章节（改动文件清单、接口变更、兼容性说明）。
- 关卡：G6（逐仓确认 diff 摘要）。

### Step 10 — 单元测试与报告

- 动作：
  1. 计算各仓相对 `base_commit` 的 diff。
  2. 调用 skill `/branch-diff-test-cases`；本机缺失该 skill，使用内置等价模板（按 diff 识别函数 → 边界分析 → 表驱动测试 → 编译验证）。
  3. 在仓库目录执行 `go test`（仅限本步骤），默认超时 30 分钟，可配；只跑受影响包，失败时附完整日志。
  4. 生成测试报告。
- 产物：执行记录中的「10. 测试报告」章节（用例数、通过/失败、覆盖率（可得时）、失败详情、复现命令）。
- 失败处理：报告出结果后停在 G7，由人决定「要求修复并重跑 / 接受现状 / 跳过」。
- 关卡：G7。

### Step 11 — 提交、推送、合并与发布草案（含监控方案）

- 动作（逐仓、逐项确认）：
  1. `git add` + `git commit`（提交信息含需求名与步骤摘要）；
  2. `git push origin <branch>`；
  3. 合并到测试分支：
     - `acommunity_store_svr` → `feature/new-test`；
     - 其他仓库 → `feature/test`；
     - 映射可配置；未命中映射时必须人工指定。
  4. `/cd-dev`：生成测试环境发布参数草案并展示；**测试环境发布需人工确认后才可执行**；生产环境只生成草案，永不执行。
- 监控方案：本步执行时调用 Agent，按第 8 步选定的 a/b 节奏生成：
  - 扫描各服务仓 `git diff <base_commit>` 与 `git status`，识别本分支实际新增/修改的接口（tRPC 方法、HTTP 路由、RPC 方法、文件路径）；
  - 从需求文档目录中选择相关文档，并在 Prompt 中写具体相对路径（如 `docs/支付渠道提示气泡/需求解析整理.md`），禁止使用「以 PRD 为准」；
  - 生成监控 Prompt（接口清单、验收依据、指标、节奏、报告内容、告警条件、HTML 输出要求）与 HTML 报告模板。
- 合并冲突：默认 `auto_resolve_conflicts: true`，会调用 Agent 理解双方改动后解决冲突、执行 gofmt/go build 验证并 `git add`；引擎确认无冲突标记后提交 merge 并推送。若仍无法解决，则 `merge --abort` 并切回需求分支，不做部分推送。
- **红线**：不合并 master、不发布生产、不 force push、不删除分支。
- 产物：执行记录中的「11. 发布草案」「11. 发布记录」章节、`docs/<需求名>/监控方案.md`、`监控报告模板.html`。
- 关卡：G8（发布草案与监控方案确认）。

---

## 8. Claude 调用设计

### 8.1 进程模型

- 每个步骤 spawn 一次 `claude` 子进程，工作目录为 workspace。
- 基础命令（以本机 CLI 实际支持为准）：

```bash
claude -p "<step prompt>" \
  --output-format stream-json --verbose \
  --permission-mode bypassPermissions \
  --add-dir <workspace> \
  --settings <workspace>/.claude/settings.json \
  [--session-id <uuid> | --resume <session-id>]
```

- 同一需求一个 session；默认 `--resume` 保持上下文。
- 单步「干净上下文重跑」使用新 session，并注入该步必需的产物摘要。
- 超时：默认单步 60 分钟；编码/测试可单独配置。超时后杀进程组，标记 failed。

### 8.2 stream-json 解析

- 逐行读取 stdout，解析事件：`system/init`、`assistant` 文本块、`tool_use`、`tool_result`、`result`。
- 按 `assistant` 增量文本与工具调用摘要写 `step_events`，并广播 SSE。
- 原始 JSONL 同时落 `logs/step-XX/events.jsonl`，供弹窗展开查看。
- 解析失败的行不丢：以 `raw` 事件落库。

### 8.3 并发与队列

- 同一需求的任务严格串行（需求级互斥）。
- 全局最多同时运行 2 个 claude 进程（可配）。
- 任务可取消：UI 提供「停止」，后端发送 SIGTERM，5 秒后 SIGKILL 进程组。

### 8.4 权限与红线

自动模式的目标是「不弹权限确认」，不是「无约束」。

- 启动参数使用 `--permission-mode bypassPermissions`（或等价免确认模式）。
- 同时在本 workspace 的 `.claude/settings.json` 配置 `PreToolUse` hook，调用 `guard.sh`：
  - 读取 stdin 的 `tool_name` / `tool_input`；
  - 命中红线 → 返回 deny，并把原因写 `redline_audits` 与弹窗；
  - 工作区内的读写与命令 → 放行。
- 后端在构造 prompt/执行 git 命令前做**第二次校验**，双保险。

红线清单（只增不减）：

| 类别 | 规则 |
| --- | --- |
| Git | `git push` 到 master；`git merge` 进 master；`git reset --hard`；`git push --force`；删除远程分支 |
| 发布 | `cd-dev` / `cdctl` 发布生产环境；修改生产配置 |
| 文件 | 访问 workspace 之外的路径；读取 `~/.ssh`、`~/.aws`、`.env` 等凭据 |
| 系统 | `rm -rf /`、`sudo`、修改系统配置 |
| Agent | 修改或删除 `.claude/settings.json`、`guard.sh`；绕过 hook |

被拦截的操作在对话中生成一条 system 消息，说明「阻止了什么 + 为什么 + 如需执行请人工处理」。

---

## 9. 服务发现与「漏服务提醒」

创建需求时（G0）：

1. 用户填写需求名称、类型与服务名（逗号/空格分隔）；不再填写描述、分支短名与仓库组地址。
2. 分支短名由系统生成（优先调用 claude，失败回退拼音），格式为 `feature/zjx_*` 或 `fix/zjx_*`。
3. 已知服务直接从配置目录解析 clone URL；未知服务按以下顺序搜索：
   - 历史需求中使用过的 clone URL；
   - `local_search_roots`（默认 `~/goCode`、`~/GolandProjects`、`~/workspace`）下已有的本地 clone，读取其 origin；
   - 配置的 GitLab API（`gitlab_api_url` + `GITLAB_TOKEN` 环境变量或 `gitlab_token`）；
   - `service_search_groups` 逐个 `git ls-remote` 探测。
   全部失败则报错并提示手动填写。
4. 左侧边栏的「服务」按钮仍保留候选推荐：关键词/别名匹配、已选仓库依赖、历史共现，每条附证据，用于补充漏配。

一期不依赖内部服务清单 API；若后续提供，可作为第四类证据接入。

---

## 10. 前端设计

### 10.1 布局

```
┌──────────────┬──────────────────────────────────────────────┐
│ 需求列表      │ 顶栏：需求名 · 分支 · 第 N/11 步 · 执行详情按钮  │
│              ├──────────────────────────────────────────────┤
│ 正在进行      │                                              │
│  · 需求 A ⏸  │           对话区（GPT 式）                     │
│  · 需求 B ▶  │   assistant：阶段汇报 / 关卡卡片 / 产物链接     │
│              │   user：右侧灰底气泡                           │
│ 历史          │                                              │
│  · 需求 C ✓  │                                              │
│              ├──────────────────────────────────────────────┤
│ [+ 新建需求]  │ 输入框（支持 Shift+Enter 换行）                 │
└──────────────┴──────────────────────────────────────────────┘
```

- 左侧 280px，白底，分组标题小号灰字；卡片显示名称、当前步骤、等待确认的绿色/橙色小圆点。
- 历史分组默认折叠，底部「已归档」再折叠。
- 顶栏常驻「执行详情」按钮，打开右侧抽屉式弹窗（非模态，可边看边聊）。

### 10.2 视觉（简约白）

| Token | 值 |
| --- | --- |
| 背景 | `#FFFFFF` |
| 次级背景 | `#F7F7F8` |
| 主文字 | `#1A1A1A` |
| 次文字 | `#6B6B6B` |
| 边框 | `#E8E8E8` |
| 主按钮 | `#111111` 底 / 白字 |
| 成功 | `#1F8A5B` |
| 警告 | `#B7791F` |
| 失败 | `#C53030` |

- 字体：`-apple-system, "PingFang SC", "Helvetica Neue", sans-serif`；正文 14px，行高 1.7。
- 圆角 8–12px，分隔线 1px，不做阴影堆叠，不用渐变。
- 状态用文字 + 小圆点，不靠颜色单独表意。

### 10.3 对话

- assistant 消息全宽，左侧 24px 头像位；用户消息右对齐浅灰气泡。
- 支持 Markdown、代码块（带复制）、文件链接（点击打开本地路径或预览）。
- 关卡卡片：标题 + 摘要 + 产物列表 + 按钮组（确认 / 修改意见 / 打回重做 / 稍后处理）。
- 流式输出时显示光标；长输出可折叠「展开全部」。

### 10.4 执行弹窗

- 顶部：步骤名、状态、耗时、重试次数、session 短 id。
- 时间线：每步事件按时间排列；工具调用显示命令摘要与结果状态。
- 实时流：assistant 文本增量。
- 底部：原始日志入口、停止按钮、重跑按钮。
- 被红线拦截的事件用红色边框高亮。

---

## 11. API 设计

统一前缀 `/api`，JSON；错误返回 `{code, message}`。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/requirements` | 创建需求（name、category、services[]；description/slug/repo_group_url 可选） |
| GET | `/requirements?group=active\|history\|archived` | 列表 |
| GET | `/requirements/{id}` | 详情（含步骤与仓） |
| POST | `/requirements/{id}/start` | 启动流水线 |
| POST | `/requirements/{id}/oral` | 保存口述需求并启动第 2 步（body：{content, skip}） |
| POST | `/requirements/{id}/cancel` | 终止 |
| POST | `/requirements/{id}/delete` | 删除需求（body：{confirm_name}，需与需求名一致；执行中会先强制终止，再删除工作区目录） |
| POST | `/requirements/{id}/reveal` | 在文件管理器中打开主服务下的需求目录 |
| POST | `/requirements/{id}/steps/{no}/run` | 执行/重跑（body：{clean_context:bool}） |
| POST | `/requirements/{id}/steps/{no}/confirm` | 关卡确认（body：{decision, comment}） |
| POST | `/requirements/{id}/steps/{no}/skip` | 跳过 |
| POST | `/requirements/{id}/steps/{no}/rollback` | 回退：重置该步及之后步骤为未开始 |
| POST | `/requirements/{id}/steps/{no}/stop` | 停止当前执行中的步骤（不终止需求） |
| GET | `/requirements/{id}/document?path=...` | 读取需求索引中的文档（Markdown 预览） |
| GET | `/requirements/{id}/messages` | 消息历史 |
| POST | `/requirements/{id}/messages` | 发送消息（问答、补充需求） |
| POST | `/requirements/{id}/chat/stop` | 停止当前对话/问答执行（不改变步骤状态） |
| GET | `/requirements/{id}/events` | SSE 事件流（支持 `Last-Event-ID`） |
| GET | `/requirements/{id}/steps/{no}/logs` | 原始日志 |
| POST | `/requirements/{id}/services/suggest` | 生成候选服务 |
| POST | `/requirements/{id}/services/clone` | 确认 clone（body：服务列表） |
| GET | `/requirements/{id}/artifacts` | 产物索引 |
| GET | `/services` | 新建需求的常用服务候选（`common_services` + `services`） |
| GET | `/knowledge` | 经验库列表（任务级 Skills + 约定 + RAG 记录，Skill 带 `kind`） |
| POST | `/requirements/{id}/knowledge/distill` | 将需求会话沉淀为 1 个任务级 Skill + RAG 记录（同会话覆盖旧数据） |
| POST | `/knowledge/conventions` | 新建用户约定（body：{name, description, when_to_use, content, tags}） |
| POST | `/requirements/{id}/knowledge/conventions/distill` | 从需求会话提炼 1 条用户约定（同会话覆盖旧数据） |
| POST | `/knowledge/optimize` | 让 Agent 按指令重写选中的 Skills（body：{skill_ids, instruction}） |
| PUT | `/knowledge/skills/{id}` | 编辑技能或约定 |
| DELETE | `/knowledge/skills/{id}` | 删除技能或约定 |
| DELETE | `/knowledge/records/{id}` | 删除 RAG 记录 |
| GET/PATCH | `/settings` | 全局配置（前缀、并发、超时、分支映射） |
| GET | `/prompts` | 第 1–11 步提示词列表（模板、是否自定义、占位符说明） |
| PUT | `/prompts/{step}` | 保存某一步的自定义提示词（body：{template}），下次执行生效 |
| DELETE | `/prompts/{step}` | 恢复某一步的内置提示词 |

SSE 事件类型：`requirement.updated`、`step.started`、`step.log`、`step.tool`、`step.gate`、`step.finished`、`step.failed`、`message.created`、`artifact.created`、`redline.denied`。

---

## 12. 错误处理与恢复

- 每个步骤最多自动重试 1 次（仅针对进程异常退出；语义失败不自动重试）。
- 进程崩溃、机器重启后，启动时把 `running` 步骤标记为 `failed`，提示人工重跑。
- 所有外部命令（git / go test / claude）记录：命令、工作目录、开始/结束时间、退出码、输出摘要。
- 失败时对话中生成一条消息，包含「失败原因 + 建议动作 + 重跑按钮」。
- 关卡等待期间需求状态为 `waiting_human`，不占用并发额度。

---

## 13. 安全与隐私

- 仅监听 `127.0.0.1`，无鉴权；若需局域网访问另做鉴权，不在本期。
- 应用不存储任何模型 API Key，复用本机 claude 的登录态与系统 SSH 凭据。
- 不读取业务仓库之外的敏感文件；guard 拦截凭据读取。
- 需要提醒用户：Agent 执行时会把相关代码与文档发送给模型服务，属预期行为。
- 数据库与日志不含密钥；配置文档中的敏感值用占位符。

---

## 14. 非功能要求

| 项 | 要求 |
| --- | --- |
| 启动 | 单二进制启动 < 1s，DB 自动迁移 |
| 事件延迟 | claude 输出到前端 < 500ms |
| 断线恢复 | SSE 重连后按 Last-Event-ID 补发，最多补 1000 条 |
| 日志保留 | 30 天，可配 |
| 并发 | 全局 2 个 Agent 进程，可配 1–4 |
| 易用性 | 新建需求到看到第一个关卡 ≤ 3 次点击 |

---

## 15. 里程碑与验收

### M0 骨架

- Go 服务、SQLite 迁移、Vue 工程、SSE 通道、执行弹窗空壳。
- 验收：`serve` 启动，前端可打开，DB 表创建成功。

### M1 需求与工作区

- 创建需求、候选服务与证据、clone、分支创建（含已存在仓库的 pull）、需求描述转 md。
- 验收：完成 G0–G1，分支名符合 `feature/zjx_*` / `fix/zjx_*`。

### M2 Agent 运行器

- claude 进程管理、stream-json 解析、事件落库与 SSE、日志、停止/重跑、红线 guard。
- 验收：弹窗实时显示输出；红线命令被 deny 并高亮。

### M3 文档阶段（Step 2–7）

- 多格式解析、需求分析、两轮 grill、模式选择、最小半径评审、文档拆分。
- 验收：产出全部文档，关卡暂停/恢复正确。

### M4 配置、编码与测试（Step 8–10）

- codegraph 检索、proto-interface 编码、配置文档、监控方案 a/b 选择、单测生成与执行、测试报告。
- 验收：改动符合编码规范；测试报告含失败详情；关卡片可决策；监控方案在第 8 步确认时每次询问。

### M5 交付与监控（Step 11）

- 逐仓 commit/push、测试分支合并、发布草案；按本分支实际接口与具体文档路径生成监控 Prompt 与 HTML 模板。
- 验收：红线永不越界；发布动作逐仓确认；监控 Prompt 写清接口清单与文档路径，不出现「以 PRD 为准」。

### 全局验收标准

1. 11 步均可单独触发、重跑、查看日志。
2. 所有人工关卡都停在 `waiting_human` 且对话中有卡片。
3. 任意时刻无法通过本工具合并 master 或发布生产。
4. 同一需求可中断后从断点恢复。
5. 左侧列表按状态分组，历史可折叠。

---

## 16. 风险与待办

| 风险 | 影响 | 应对 |
| --- | --- | --- |
| `/branch-diff-test-cases` 本机不存在 | 第 10 步无法调用 | 内置等价模板，弹窗标注降级 |
| huya 服务清单无 API | 漏服务提醒依赖本地证据 | 关键词 + 依赖 + 历史共现；后续接 API |
| 部分仓库无 `.codegraph/` | 协议检索退化 | 第 4 步自动执行 `codegraph init` 建索引；只有 init 失败才退回代码检索并提示用户 |
| `--permission-mode bypassPermissions` 行为随 CLI 版本变化 | 免确认失效或过度放行 | 启动时探测 CLI 版本；失败则回退 `--allowedTools` 白名单并提示 |
| `cd-dev` 需要登录态 | 发布草案无法自动化 | 仅生成命令，由人执行 |
| Node 环境 | 前端无法构建 | 已在本机安装 Node LTS |
| 需求文档是否要进业务仓 | 与团队规范冲突 | 默认不进仓；提交前显式询问 |

---

## 17. 附录：监控 Prompt 草案

### 17.1 方案 a（2 小时高频）

> 你负责监控本次发布后 2 小时内的线上表现。监控对象：<服务清单>，重点接口：<接口清单>。请持续观察：接口 QPS、成功率、失败率、P99 耗时、错误码分布、异常日志与下游依赖状态；并对照 PRD 验收点逐条判断返回结果是否符合预期。节奏：发布后前 30 分钟每 10 分钟输出一份报告，后 90 分钟每 20 分钟输出一份，满 2 小时停止并汇总一份总报告。每份报告需包含：时间窗、核心指标与基线对比、异常明细（含 trace_id 与日志片段）、PRD 对照结论、风险与建议。若成功率跌破基线或出现 P0 级异常，立即单独告警，不必等待下一个周期。报告统一以 HTML 输出。

### 17.2 方案 b（24 小时递减）

> 你负责监控本次发布后 24 小时内的线上表现。监控对象：<服务清单>，重点接口：<接口清单>。请持续观察：接口 QPS、成功率、失败率、P99 耗时、错误码分布、异常日志与下游依赖状态；并对照 PRD 验收点逐条判断返回结果是否符合预期。节奏：发布后前 1 小时每 15 分钟输出一份报告，之后每小时输出一份，满 24 小时停止并汇总一份总报告。每份报告需包含：时间窗、核心指标与基线对比、异常明细（含 trace_id 与日志片段）、PRD 对照结论、风险与建议。若成功率跌破基线或出现 P0 级异常，立即单独告警，不必等待下一个周期。报告统一以 HTML 输出。

### 17.3 HTML 总报告结构

1. 发布信息（服务、分支、commit、发布时间、环境）
2. 结论摘要（正常 / 需关注 / 异常）
3. 核心指标卡：QPS、成功率、失败率、P99、错误数
4. 趋势图（时间序列）
5. 异常与告警明细（trace_id、日志、影响面）
6. PRD 验收点对照表
7. 建议与后续动作
8. 附录（监控方法、数据来源）

---

## 18. 已确认的关键决策

| # | 决策 |
| --- | --- |
| 1 | 单机单用户本地 Web，无鉴权 |
| 2 | 一个需求 = 一个 workspace + 多个服务仓，仓库直接置于需求目录下 |
| 3 | 左侧按「进行中 / 历史 / 归档」分组 |
| 4 | 阶段级人工关卡；工作区内自动权限，红线命令拦截 |
| 5 | 11 步可一键启动、暂停、单步重跑、跳步、断点恢复 |
| 6 | 每步 spawn headless claude，同需求复用 session |
| 7 | 执行弹窗实时展示流式输出、工具调用、耗时与失败 |
| 8 | 不合并 master、不发布生产；测试环境发布需确认 |
| 9 | TDD/SDD 由 Agent 推荐、人拍板 |
| 10 | 监控方案每次询问，默认 b |
| 11 | 需求文档放 workspace 的 docs 下；另在主服务仓 `docs/<需求名>/` 建空目录，供人工放入原始需求文档 |
| 12 | 本机安装 Node LTS，前端 Vue 3 + Vite |
