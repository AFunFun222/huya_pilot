package prompt

import (
	"fmt"
	"strings"

	"take_it_easy/internal/constant"
)

type StepContext struct {
	RequirementName string
	Description     string
	Workspace       string
	DocsDir         string
	Services        []string
	BranchName      string
	DevMode         string
	MonitorPlan     string
}

func Build(step int, c StepContext) string {
	header := fmt.Sprintf(`你正在 Take It Easy 本地研发工作台中执行第 %d 步：%s。
需求名称：%s
工作目录：%s
文档目录：%s
涉及服务：%s
分支：%s
硬性边界：只允许修改工作目录内的文件；禁止合并 master、禁止 push master、禁止发布生产环境、禁止 force push。
完成后输出简短总结（不超过 10 行），不要自动继续后续步骤。
`, step, constant.StepTitle(step), c.RequirementName, c.Workspace, c.DocsDir, strings.Join(c.Services, ", "), c.BranchName)
	switch step {
	case constant.StepReqDoc:
		return header + fmt.Sprintf(`
任务：把需求描述整理成结构化 Markdown，直接作为本次回复输出，不要写文件（系统会汇总到执行记录）。
需求原始描述：
---
%s
---
文档必须包含：背景、目标、范围（做/不做）、验收点、涉及服务、风险与依赖。若原始描述为空，则基于需求名称与涉及服务起草，并在文末列出需要用户在后续问答中确认的问题。不要改动任何代码。`, c.Description)
	case constant.StepParse:
		return header + fmt.Sprintf(`
任务：扫描 %s 与 %s 下的 .pdf、.xlsx、.png、.jpg 文件并解析：
1. .pdf 调用 skill /pdf 提取正文与表格；
2. .xlsx 调用 skill /xlsx 解析工作表与关键数据；
3. 图片直接使用视觉能力做 OCR 与版面理解，不要安装额外 OCR 依赖。
汇总输出 %s/需求解析整理.md，每条要点标注来源（文件名/页码/单元格）。解析失败的文件记录原因并继续。
若本机缺少某个 skill，改用等价的内置流程完成，并在文档末尾注明降级情况。`, c.Workspace, c.DocsDir, c.DocsDir)
	case constant.StepAnalyze:
		return header + fmt.Sprintf(`
任务：调用 skill /requirements-analysis 对本需求做深度分析。
先判断各服务仓是否存在 .codegraph；存在则使用 codegraph 做影响面分析，不存在则用代码检索并注明。
输出 %s/需求分析报告.md，必须包含：目标与范围、非目标、涉及服务/模块/接口清单、影响面与风险、任务拆解、验收标准。`, c.DocsDir)
	case constant.StepGrill:
		return header + `
任务：调用 skill /mattpocock-skills:grill-with-docs 与用户进行两轮以上问答。
首轮只问「对需求文档的理解」：范围、边界、歧义、验收点。
次轮只问「对具体实现的理解」：模块改动、接口与数据结构、迁移、测试策略。
规则：每轮只问问题并等待用户回答，禁止自问自答；至少完成两轮。
问答结束后，基于「升级已有功能 or 近乎全新模块」推荐 TDD 或 SDD，并说明理由，等待用户选择。
不要把问答记录写入文件，系统会汇总完整对话到执行记录。` + grillQuestionsHint
	case constant.StepRadius:
		return header + `
任务：重新审查当前实现方案是否满足「最小修改半径」。
逐项检查：是否触碰无关模块或公共库、是否有更小替代方案、是否影响已有接口/数据结构/SQL、是否可加开关降级。
把完整评审作为本次回复输出，列出计划改动文件、风险等级、替代方案与结论；不要写文件。`
	case constant.StepSplit:
		return header + fmt.Sprintf(`
任务：把 %s/需求分析报告.md 拆分为多个可独立执行的子文档，放入 %s/%s/。
每份子文档包含：范围、验收点、涉及文件、依赖关系、实现提示。输出编号文件名，如 01-目标与范围.md。`, c.DocsDir, c.DocsDir, constant.DocSplitDirName)
	case constant.StepCode:
		dev := c.DevMode
		if dev == "" {
			dev = "sdd"
		}
		return header + fmt.Sprintf(`
任务：按 %s 模式完成代码开发。
1. 先阅读 %s/%s/ 下的 SQL 与 Apollo 配置文档，确保代码与配置一致；
2. 在各服务仓执行 codegraph 检索（存在 .codegraph 时），参考项目已有协议、handler、错误码、DAO 范式；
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
禁止 commit/push/merge，禁止发布。SQL 与配置变更只整理到文档，不要在仓库中创建多个 SQL 文件；统一由第 8 步（配置文档）输出到 config/<需求名>.sql。完成后把完整编码说明作为本次回复输出，列出各仓改动文件、接口变更、兼容性说明；不要写文件。`, dev, c.DocsDir, constant.DocConfigDirName)
	case constant.StepConfig:
		return header + fmt.Sprintf(`
任务：整理本次新增或变更的数据库与 Apollo 配置，按需输出：
1. 若本次涉及表结构或数据迁移，输出 %s/%s/%s.sql（不使用 NOT NULL，使用 DEFAULT；附索引检查结论）；没有数据库变更则跳过，不要生成空文件。
2. 输出 %s/%s/%s_apollo.yaml，写明本次新增/变更的 Apollo 配置项，注明默认值、作用域、回滚方式；即使没有新配置，也用它说明「本次无 Apollo 变更」以及需要人工确认的配置。
所有数据库变更必须合并到这一份 SQL 文件中，禁止创建多个 .sql 文件。
不要生成 trpc_go.yaml。不要执行数据库变更或配置变更。`, c.DocsDir, constant.DocConfigDirName, c.RequirementName,
			c.DocsDir, constant.DocConfigDirName, c.RequirementName)
	case constant.StepTest:
		return header + `
任务：为本次变更生成并执行单元测试。
1. 计算各服务仓相对基线 commit 的 diff；
2. 调用 skill /branch-diff-test-cases；若本机不存在该 skill，使用等价内置流程：按 diff 识别函数 → 边界分析 → 表驱动测试 → 编译验证；
3. 仅在仓库目录内执行 go test，只跑受影响包，超时 30 分钟；不要修改业务逻辑；
4. 把完整测试报告作为本次回复输出：用例数、通过/失败、覆盖率（可得时）、失败详情、复现命令；不要写文件。
禁止 commit/push。`
	case constant.StepDeliver:
		return header + "任务：生成提交与发布草案，不执行任何 git 写操作。"
	case constant.StepMonitor:
		return header + "任务：根据监控方案生成 Prompt 与 HTML 报告模板。"
	default:
		return header
	}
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
	return fmt.Sprintf(`你是 Huya_Pilot 研发工作台中的助手。用户在流程之外发来一条指令，请在当前需求工作区内直接执行，不要推进或修改 12 步流程的状态。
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
- 不要在 json 之外输出其他内容。`, requirementName, description, conversation)
}

const grillQuestionsHint = "\n每轮追问必须在回复末尾输出一个 fenced json 代码块（只描述本轮问题），结构：\n" +
	"```json\n" +
	`{"round":1,"questions":[{"id":"q1","title":"完整的问题","context":"问题的背景、为什么需要确认、会影响什么","recommended":"B","recommend_reason":"推荐 B 的理由","options":[{"key":"A","text":"完整的选项表述","detail":"该选项的具体含义、适用场景与影响"},{"key":"B","text":"完整的选项表述","detail":"该选项的具体含义、适用场景与影响"}],"multiple":false,"allow_other":true}]}` +
	"\n```\n" +
	"要求：title 必须是完整、可独立理解的问题，不能只写关键词；context 用 2-4 句说明背景、为什么要问以及不同选择的影响；每个选项的 text 要完整表述方案，detail 说明具体含义、优缺点或影响；每题给出 2-5 个互斥且覆盖主要可能的选项，不要输出「其他」选项，界面会自动补充。" +
	"每题必须给出 recommended（options 中的某个 key，单选；多选题选最关键的一项）和 recommend_reason（结合需求背景与代码现状说明为什么推荐，1-3 句）；界面会默认选中推荐项并标注。" +
	"当问答真正结束（不再需要追问）并给出 TDD/SDD 推荐时，在回复末尾单独输出一行：<!--dev_mode:tdd--> 或 <!--dev_mode:sdd-->（取你的推荐），系统会据此自动进入下一步；仍在追问时不要输出该标记。\n"
