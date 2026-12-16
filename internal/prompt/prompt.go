package prompt

import (
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/util/gconv"

	"take_it_easy/internal/constant"
)

// StepContext carries the runtime values substituted into prompt templates.
type StepContext struct {
	Step            int
	StepTitle       string
	RequirementName string
	Description     string
	Workspace       string
	DocsDir         string
	Services        []string
	BranchName      string
	DevMode         string
	MonitorPlan     string
}

// Placeholder describes one template variable exposed to the settings dialog.
type Placeholder struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
}

var placeholders = []Placeholder{
	{Name: "step", Desc: "步骤编号"},
	{Name: "step_title", Desc: "步骤名称"},
	{Name: "requirement_name", Desc: "需求名称"},
	{Name: "description", Desc: "需求原始描述（仅第 2 步）"},
	{Name: "workspace", Desc: "工作区绝对路径"},
	{Name: "docs_dir", Desc: "文档目录绝对路径"},
	{Name: "services", Desc: "涉及服务，英文逗号分隔"},
	{Name: "branch", Desc: "分支名"},
	{Name: "dev_mode", Desc: "开发模式（tdd / sdd）"},
	{Name: "grill_questions_hint", Desc: "结构化问答输出约定（仅第 5 步）"},
}

// Placeholders returns the supported template variables.
func Placeholders() []Placeholder {
	out := make([]Placeholder, len(placeholders))
	copy(out, placeholders)
	return out
}

// OverrideKey returns the settings key that stores the custom template of one step.
func OverrideKey(step int) string {
	return fmt.Sprintf("prompt.step.%d", step)
}

// Editable reports whether the step prompt can be edited in settings.
func Editable(step int) bool {
	_, ok := StepTemplate(step)
	return ok
}

// StepNote explains steps without an editable model prompt.
func StepNote(step int) string {
	switch step {
	case constant.StepBranch:
		return "第 1 步由系统执行克隆仓库与创建分支，不调用模型，没有可编辑的提示词。"
	case constant.StepDeliver:
		return "第 11 步由系统生成发布草案，并调用模型按本分支实际接口生成监控方案；没有可编辑的提示词。"
	case constant.StepConfig:
		return "保存后，下一次执行本步时按需生成 SQL/Apollo 配置文档（无变更不生成空文件）；确认本步时选择监控方案 a/b，具体监控 Prompt 在第 11 步按本分支实际接口生成。"
	case constant.StepGrill:
		return "{{grill_questions_hint}} 是结构化问答的格式约定，删除后问答卡片将无法解析。"
	default:
		return "保存后，下一次执行该步骤时生效。"
	}
}

const defaultHeader = `你正在 Take It Easy 本地研发工作台中执行第 {{step}} 步：{{step_title}}。
需求名称：{{requirement_name}}
工作目录：{{workspace}}
文档目录：{{docs_dir}}
涉及服务：{{services}}
分支：{{branch}}
硬性边界：只允许修改工作目录内的文件；禁止合并 master、禁止 push master、禁止发布生产环境、禁止 force push。
完成后输出简短总结（不超过 10 行），不要自动继续后续步骤。
`

var stepTemplates = map[int]string{
	constant.StepReqDoc: defaultHeader + `
任务：把需求描述整理成结构化 Markdown，直接作为本次回复输出，不要写文件（系统会汇总到执行记录）。
需求原始描述：
---
{{description}}
---
文档必须包含：背景、目标、范围（做/不做）、验收点、涉及服务、风险与依赖。若原始描述为空，则基于需求名称与涉及服务起草，并在文末列出需要用户在后续问答中确认的问题。不要改动任何代码。`,
	constant.StepParse: defaultHeader + `
任务：只扫描本需求文档目录 {{docs_dir}}（含子目录）下的 .pdf、.xlsx、.png、.jpg 文件并解析；不要扫描工作区其他目录，也不要纳入其他需求的存量资料：
1. .pdf 调用 skill /pdf 提取正文与表格；
2. .xlsx 调用 skill /xlsx 解析工作表与关键数据；
3. 图片直接使用视觉能力做 OCR 与版面理解，不要安装额外 OCR 依赖。
汇总输出 {{docs_dir}}/需求解析整理.md，每条要点标注来源（文件名/页码/单元格）。解析失败的文件记录原因并继续。
若本需求文档目录下没有可解析的附件，明确说明未找到附件并列出已检查的目录，不要扩大扫描范围。
若本机缺少某个 skill，改用等价的内置流程完成，并在文档末尾注明降级情况。`,
	constant.StepAnalyze: defaultHeader + `
任务：调用 skill /requirements-analysis 对本需求做深度分析。
先检查各服务仓根目录是否存在 .codegraph；不存在时在该服务仓根目录执行 codegraph init 建立索引（无交互，Bash 超时设为 10 分钟，耗时可能数分钟，等命令成功结束后再继续）。
索引就绪后使用 codegraph 做影响面分析；只有 init 失败时才退回 grep/rg 代码检索，并在报告中注明失败原因与实际检索方式。
.codegraph 只用于本地分析，不要提交；若仓库未忽略它，写入 .git/info/exclude，不要修改 .gitignore。
输出 {{docs_dir}}/需求分析报告.md，必须包含：目标与范围、非目标、涉及服务/模块/接口清单、影响面与风险、任务拆解、验收标准。`,
	constant.StepGrill: defaultHeader + `
任务：调用 skill /mattpocock-skills:grill-with-docs 与用户进行两轮以上问答。
首轮只问「对需求文档的理解」：范围、边界、歧义、验收点。
次轮只问「对具体实现的理解」：模块改动、接口与数据结构、迁移、测试策略。
规则：每轮只问问题并等待用户回答，禁止自问自答；至少完成两轮。
问答结束后，基于「升级已有功能 or 近乎全新模块」推荐 TDD 或 SDD，并说明理由，等待用户选择。
不要把问答记录写入文件，系统会汇总完整对话到执行记录。{{grill_questions_hint}}`,
	constant.StepRadius: defaultHeader + `
任务：重新审查当前实现方案是否满足「最小修改半径」。
逐项检查：是否触碰无关模块或公共库、是否有更小替代方案、是否影响已有接口/数据结构/SQL、是否可加开关降级。
把完整评审作为本次回复输出，列出计划改动文件、风险等级、替代方案与结论；不要写文件。`,
	constant.StepSplit: defaultHeader + `
任务：把 {{docs_dir}}/需求分析报告.md 拆分为多个可独立执行的子文档，放入 {{docs_dir}}/` + constant.DocSplitDirName + `/。
每份子文档包含：范围、验收点、涉及文件、依赖关系、实现提示。输出编号文件名，如 01-目标与范围.md。`,
	constant.StepConfig: defaultHeader + `
任务：整理本次新增或变更的数据库与 Apollo 配置，按需输出，只生成真实存在变更的配置文件：
1. 若本次涉及表结构或数据迁移，输出 {{docs_dir}}/` + constant.DocConfigDirName + `/{{requirement_name}}.sql（不使用 NOT NULL，使用 DEFAULT；附索引检查结论）。
2. 若本次涉及 Apollo 配置新增或变更，输出 {{docs_dir}}/` + constant.DocConfigDirName + `/{{requirement_name}}_apollo.yaml，写明配置项、默认值、作用域、回滚方式。
3. 没有某类变更就不生成对应的文件：无数据库变更不生成空的 .sql，无 Apollo 变更不生成空的 .yaml，也不要生成内容仅为「本次无变更」的占位文件；全部没有变更时不创建 config 目录，直接在本次回复中说明「本次无 SQL/Apollo/YAML 配置变更」。
所有数据库变更必须合并到这一份 SQL 文件中，禁止创建多个 .sql 文件。
不要生成 trpc_go.yaml 或其他空的配置文件。不要执行数据库变更或配置变更。`,
	constant.StepCode: defaultHeader + `
任务：按 {{dev_mode}} 模式完成代码开发。
1. 先阅读 {{docs_dir}}/` + constant.DocConfigDirName + `/ 下的 SQL 与 Apollo 配置文档，确保代码与配置一致；
2. 在各服务仓执行 codegraph 检索；不存在 .codegraph 时先执行 codegraph init 建索引（Bash 超时设为 10 分钟），参考项目已有协议、handler、错误码、DAO 范式；
2. 调用 skill /proto-interface 实现接口；
3. 代码必须严格符合 skill /go-coding-standards 与全局 CLAUDE.md（若该 skill 在本机不可用，则严格按下述规则执行）：
   - handler.NewXXX + Before-Do-After；
   - 统一 errs.New(code, msg)；
   - DAO 更新校验 affected rows；
   - 禁止 for 循环内 DAO/Redis/RPC；
   - 事务最小化，SQL 避免 OR 并确认索引；
   - 多锁逐个 defer 解锁；
   - 类型转换用 gconv，禁止 strconv；
   - 金额/精度用 int64(×10000) 或 decimal，禁止浮点；
   - 定时任务用 updateTime；
   - 不主动生成 _test.go，测试统一下一步处理。
禁止 commit/push/merge，禁止发布。SQL 与配置变更只整理到文档，不要在仓库中创建多个 SQL 文件；统一由第 8 步（配置文档）输出到 config/<需求名>.sql。完成后把完整编码说明作为本次回复输出，列出各仓改动文件、接口变更、兼容性说明；不要写文件。`,
	constant.StepTest: defaultHeader + `
任务：为本次变更生成并执行单元测试。
1. 计算各服务仓相对基线 commit 的 diff；
2. 调用 skill /branch-diff-test-cases；若本机不存在该 skill，使用等价内置流程：按 diff 识别函数 → 边界分析 → 表驱动测试 → 编译验证；
3. 仅在仓库目录内执行 go test，只跑受影响包，超时 30 分钟；不要修改业务逻辑；
4. 把完整测试报告作为本次回复输出：用例数、通过/失败、覆盖率（可得时）、失败详情、复现命令；不要写文件。
禁止 commit/push。`,
}

// StepTemplate returns the default template of an editable step.
func StepTemplate(step int) (string, bool) {
	tmpl, ok := stepTemplates[step]
	return tmpl, ok
}

// MonitorRepo describes one service repo used for monitoring prompt generation.
type MonitorRepo struct {
	Service    string
	Dir        string
	BaseCommit string
}

// MonitorDocContext carries the inputs for generating the monitoring prompt.
type MonitorDocContext struct {
	RequirementName string
	Description     string
	DocsDir         string
	MonitorPlan     string
	Services        []string
	Docs            []string
	Repos           []MonitorRepo
}

// MonitorDocPrompt asks the model to build the final monitoring prompt from the real branch diff.
func MonitorDocPrompt(c MonitorDocContext) string {
	cadence := monitorCadence(c.MonitorPlan)
	repoLines := make([]string, 0, len(c.Repos))
	for _, repo := range c.Repos {
		base := repo.BaseCommit
		if base == "" {
			base = "未记录（用 git diff master...HEAD 与 git status 判断）"
		}
		repoLines = append(repoLines, fmt.Sprintf("- %s：目录 %s，基线 commit %s", repo.Service, repo.Dir, base))
	}
	docLines := make([]string, 0, len(c.Docs))
	for _, doc := range c.Docs {
		docLines = append(docLines, "- "+doc)
	}
	if len(docLines) == 0 {
		docLines = append(docLines, "- 文档目录下暂未发现 Markdown 文档")
	}
	return fmt.Sprintf(`你是线上监控方案生成助手。请基于当前分支的真实改动生成监控 Prompt，供发布后的线上 Agent 使用。
需求名称：%s
需求描述：%s
文档目录：%s
监控方案：%s
涉及服务：%s

服务仓与基线：
%s

本需求文档（相对主服务仓库的路径）：
%s

第一步：识别本分支实际新增/修改的接口
1. 在每个服务仓执行 git status --porcelain 与 git diff <基线commit> --stat，确认本分支真正改动过的文件；未提交的改动也要计算。
2. 打开变更的 proto、router、handler 文件，识别新增或修改的接口（tRPC 方法、HTTP 路由、RPC 方法），记录服务名、接口名、变更类型（新增/修改）、文件路径。
3. 只写本分支实际改动的接口，不要罗列仓库里已有的其他接口；某个服务没有改动就写「无接口变更」，不要编造。

第二步：引用具体文档
- 监控 Prompt 中引用验收点或需求说明时，必须写出相对主服务仓库的具体文档路径，例如 docs/支付渠道提示气泡/需求解析整理.md。
- 禁止使用「以 PRD 为准」「见需求文档」这类模糊表述；从上面的文档列表中选择与本次接口最相关的 1-3 份，并写清路径。

第三步：生成监控 Prompt
- 必须包含：监控对象（服务 + 具体接口清单）、验收依据（具体文档路径 + 对应验收点）、指标（QPS、成功率、失败率、P99、错误码分布、异常日志、下游依赖）、报告节奏、报告内容、告警条件、HTML 输出要求。
- 节奏：%s。
- 语言简洁，控制在 800 字以内。

只输出一个 fenced json 代码块：
{"prompt":"最终监控 Prompt（纯文本，可含换行）","interfaces":[{"service":"...","name":"...","change":"added|modified","file":"..."}],"docs":["docs/..."],"summary":"一句话说明"}
不要创建或修改文件；系统会写 监控方案.md。`, c.RequirementName, c.Description, c.DocsDir, planName(c.MonitorPlan),
		strings.Join(c.Services, "、"), strings.Join(repoLines, "\n"), strings.Join(docLines, "\n"), cadence)
}

func planName(plan string) string {
	if plan == constant.MonitorPlanA {
		return "a（2 小时高频）"
	}
	return "b（24 小时递减）"
}

// Render substitutes every known placeholder with the values from ctx.
func Render(tmpl string, c StepContext) string {
	replacer := strings.NewReplacer(
		"{{step}}", gconv.String(c.Step),
		"{{step_title}}", c.StepTitle,
		"{{requirement_name}}", c.RequirementName,
		"{{description}}", c.Description,
		"{{workspace}}", c.Workspace,
		"{{docs_dir}}", c.DocsDir,
		"{{services}}", strings.Join(c.Services, ", "),
		"{{branch}}", c.BranchName,
		"{{dev_mode}}", devMode(c.DevMode),
		"{{monitor_plan}}", c.MonitorPlan,
		"{{monitor_services}}", monitorServices(c.Services),
		"{{monitor_cadence}}", monitorCadence(c.MonitorPlan),
		"{{grill_questions_hint}}", grillQuestionsHint,
	)
	return replacer.Replace(tmpl)
}

// Build renders the effective prompt of one step, preferring the saved override.
func Build(step int, c StepContext, override string) string {
	tmpl := strings.TrimSpace(override)
	if tmpl == "" {
		def, ok := StepTemplate(step)
		if !ok {
			tmpl = defaultHeader
		} else {
			tmpl = def
		}
	}
	c.Step = step
	c.StepTitle = constant.StepTitle(step)
	return Render(tmpl, c)
}

func devMode(mode string) string {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return "sdd"
	}
	return mode
}

func monitorServices(services []string) string {
	joined := strings.Join(services, "、")
	if joined == "" {
		return "本次发布涉及的服务"
	}
	return joined
}

func monitorCadence(plan string) string {
	if plan == constant.MonitorPlanA {
		return "发布后前 30 分钟每 10 分钟输出一份报告，后 90 分钟每 20 分钟输出一份，满 2 小时停止并汇总一份总报告"
	}
	return "发布后前 1 小时每 15 分钟输出一份报告，之后每小时输出一份，满 24 小时停止并汇总一份总报告"
}

// ChatPrompt is used while the step-5 grilling conversation is active.
func ChatPrompt(userMessage string) string {
	return fmt.Sprintf(`继续需求澄清问答。用户刚才的回答如下：
---
%s
---
请基于回答继续追问；如果两轮核心问题已经覆盖，给出 TDD/SDD 推荐与理由，并等待用户选择。
仍然禁止修改代码、禁止 git 写操作。`, userMessage) + grillQuestionsHint
}

// ActionPrompt is used for user-initiated side requests outside the 12-step flow.
func ActionPrompt(userMessage, requirementName, workspace, docsDir, branch string, services []string) string {
	return fmt.Sprintf(`你是 Huya_Pilot 研发工作台中的助手。用户在流程之外发来一条指令，请在当前需求工作区内直接执行，不要推进或修改 11 步流程的状态。
需求名称：%s
工作区：%s
文档目录：%s
涉及服务：%s
分支：%s
硬性边界：只允许修改工作目录内的文件；禁止合并 master、禁止 push master、禁止发布生产环境、禁止 force push；代码改动必须遵守 /go-coding-standards。
数据库变更统一写入「文档目录」下的 config/需求名.sql（仅一份），禁止创建多个 .sql 文件。
用户指令：
---
%s
---
完成后输出简短汇报（不超过 10 行），说明做了什么、结果如何。`, requirementName, workspace, docsDir, strings.Join(services, ", "), branch, userMessage)
}

// MergeConflictPrompt asks the agent to resolve an in-progress merge conflict.
func MergeConflictPrompt(repoDir, branch, target string, files []string) string {
	return fmt.Sprintf(`你是合并冲突解决助手。仓库：%s
当前正在把分支 %s 合并到 %s，产生了以下冲突文件：
- %s

请逐个打开冲突文件，理解两边改动的意图，保留双方必要的逻辑，解决冲突标记；不要丢弃任何一方的功能。
解决后：
1. 执行 gofmt 与 go build ./... 验证；
2. 用 git add 标记已解决的文件；
3. 禁止 commit、push、merge、reset --hard、checkout --force；不要修改与冲突无关的代码。
完成后输出简短说明（不超过 10 行），列出每个冲突文件的解决思路。`, repoDir, branch, target, strings.Join(files, "\n- "))
}

// OptimizeSkillPrompt asks the model to rewrite the selected skills per user instruction.
func OptimizeSkillPrompt(skillsJSON, instruction string) string {
	return fmt.Sprintf(`你是经验库优化助手。下面是用户选中的技能（JSON 数组）：
%s

用户要求：
---
%s
---

请只修改这些技能，保持 id 和 name 不变，优化 description、when_to_use、content、tags：
- content 要准确、可执行，去除过时、重复或空话；
- 不要编造输入中不存在的事实；
- tags 保留必要的服务名、模块名和关键词。
只输出一个 fenced json 代码块：
{"skills":[{"id":1,"description":"...","when_to_use":"...","content":"...","tags":["..."]}],"summary":"本次优化说明"}
`, skillsJSON, instruction)
}

// DistillPrompt asks the model to turn one requirement session into reusable skills and facts.
func DistillPrompt(requirementName, description, conversation string) string {
	return fmt.Sprintf(`你是研发经验提炼助手。请阅读下面这个需求的会话记录，把其中可复用的知识沉淀为 Skills 和 RAG 记录，供未来同类需求直接检索使用。
需求名称：%s
需求描述：%s

会话记录：
---
%s
---

只输出一个 fenced json 代码块，结构：
{"skills":[{"name":"会话技能名","description":"一句话说明","when_to_use":"什么场景下使用","content":"整场会话的经验总结（Markdown）","tags":["服务名","模块名","关键业务词"]}],"records":[{"content":"一条原子事实、决策、坑或用户纠正","tags":["服务名","模块名","关键词"]}]}

要求：
- skills 必须且只有 1 条：把整场会话总结成一个可直接指导未来同类需求的技能，重点写用户纠正过的错误理解、代码事实、接口/表结构约定、索引与 SQL 注意事项、错误码、业务规则、易错点。
- records 10-30 条，每条一句话，必须来自会话内容，不要编造。
- tags 必须包含服务名、模块名和关键业务词，便于后续按关键词检索。
- 不要在 json 之外输出其他内容。
- 不要创建或修改任何文件（包括 .claude/skills 下的 SKILL.md）；结果由系统保存到经验库。`, requirementName, description, conversation)
}

// DistillConventionPrompt asks the model to extract the user's behavior rules from one session.
func DistillConventionPrompt(requirementName, description, conversation string) string {
	return fmt.Sprintf(`你是「用户约定」提炼助手。请阅读下面这个需求的会话记录，把用户明确要求 Agent 遵守的行为规则沉淀为一条可复用的约定。
需求名称：%s
需求描述：%s

会话记录：
---
%s
---

只输出一个 fenced json 代码块，结构：
{"name":"约定名称","description":"一句话说明这条约定约束什么","when_to_use":"在哪些场景下必须遵守","content":"可执行的规则清单（Markdown）","tags":["关键词"]}

要求：
- 只提炼用户对 Agent 行为的明确要求，例如：修改前先检查工作区并确认、禁止私自 git restore/checkout、不要扩大检索范围、必须先跑测试、不要自动提交、不要改 go.mod 等；不要把业务知识、接口细节或需求结论写进来。
- content 按条列出，每条写成「必须 / 禁止 + 具体动作 + 边界」，可执行、可检查，不要空话。
- 只依据会话内容，不要编造用户没有表达过的规则；如果会话中没有用户行为要求，content 输出空字符串。
- tags 保留便于检索的关键词（如工作区、git、依赖、扫描范围）。
- 不要在 json 之外输出其他内容。
- 不要创建或修改任何文件（包括 .claude/skills 下的 SKILL.md）；结果由系统保存到经验库。`, requirementName, description, conversation)
}

const grillQuestionsHint = "\n每轮追问必须在回复末尾输出一个 fenced json 代码块（只描述本轮问题），结构：\n" +
	"```json\n" +
	`{"round":1,"questions":[{"id":"q1","title":"完整的问题","context":"问题的背景、为什么需要确认、会影响什么","recommended":"B","recommend_reason":"推荐 B 的理由","options":[{"key":"A","text":"完整的选项表述","detail":"该选项的具体含义、适用场景与影响"},{"key":"B","text":"完整的选项表述","detail":"该选项的具体含义、适用场景与影响"}],"multiple":false,"allow_other":true}]}` +
	"\n```\n" +
	"要求：title 必须是完整、可独立理解的问题，不能只写关键词；context 用 2-4 句说明背景、为什么要问以及不同选择的影响；每个选项的 text 要完整表述方案，detail 说明具体含义、优缺点或影响；每题给出 2-5 个互斥且覆盖主要可能的选项，不要输出「其他」选项，界面会自动补充。" +
	"每题必须给出 recommended（options 中的某个 key，单选；多选题选最关键的一项）和 recommend_reason（结合需求背景与代码现状说明为什么推荐，1-3 句）；界面会默认选中推荐项并标注。" +
	"当问答真正结束（不再需要追问）并给出 TDD/SDD 推荐时，在回复末尾单独输出一行：<!--dev_mode:tdd--> 或 <!--dev_mode:sdd-->（取你的推荐），系统会据此自动进入下一步；仍在追问时不要输出该标记。\n"
