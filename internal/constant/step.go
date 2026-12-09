package constant

var stepKeys = map[int]string{
	StepBranch:  "branch",
	StepReqDoc:  "requirement_md",
	StepParse:   "parse",
	StepAnalyze: "analysis",
	StepGrill:   "grill",
	StepRadius:  "review_radius",
	StepSplit:   "split",
	StepCode:    "code",
	StepConfig:  "config_docs",
	StepTest:    "test",
	StepDeliver: "deliver",
	StepMonitor: "monitor",
}

func StepKey(no int) string {
	if v, ok := stepKeys[no]; ok {
		return v
	}
	return "unknown"
}

// IsGateStep reports whether the step must stop for human confirmation.
func IsGateStep(no int) bool {
	switch no {
	case StepBranch, StepParse, StepAnalyze, StepGrill, StepRadius, StepSplit, StepCode, StepTest, StepDeliver, StepMonitor:
		return true
	default:
		return false
	}
}

func StepTitle(no int) string {
	switch no {
	case StepBranch:
		return "创建分支"
	case StepReqDoc:
		return "需求描述转 Markdown"
	case StepParse:
		return "多格式解析与整理"
	case StepAnalyze:
		return "深度需求分析"
	case StepGrill:
		return "两轮问答与开发模式"
	case StepRadius:
		return "最小修改半径复查"
	case StepSplit:
		return "拆分需求文档"
	case StepCode:
		return "协议检索与编码"
	case StepConfig:
		return "SQL 与配置文档"
	case StepTest:
		return "单元测试与报告"
	case StepDeliver:
		return "提交、推送与发布草案"
	case StepMonitor:
		return "线上监控方案"
	default:
		return "未知步骤"
	}
}
