package flow

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/id"
	"take_it_easy/internal/model"
)

// RecordPath returns the single execution record path for a requirement.
func (e *Engine) RecordPath(req *model.Requirement) string {
	return filepath.Join(e.cfg.DataDir, "records", req.Slug, "执行记录.md")
}

// upsertRecordSection replaces or appends one section in the requirement record.
func (e *Engine) upsertRecordSection(req *model.Requirement, key, title, body string) error {
	path := e.RecordPath(req)
	if err := os.MkdirAll(filepath.Dir(path), constant.DirPerm); err != nil {
		return err
	}
	content := ""
	if raw, err := os.ReadFile(path); err == nil {
		content = string(raw)
	}
	if strings.TrimSpace(content) == "" {
		content = fmt.Sprintf("# %s 执行记录\n\n- 需求：%s\n- 分支：%s\n- 工作区：%s\n",
			req.Name, req.Name, req.BranchName, req.WorkspacePath)
	}
	block := fmt.Sprintf("\n<!-- record:%s -->\n## %s\n\n%s\n<!-- /record:%s -->\n",
		key, title, strings.TrimSpace(body), key)
	re := regexp.MustCompile("(?s)<!-- record:" + regexp.QuoteMeta(key) + " -->.*?<!-- /record:" + regexp.QuoteMeta(key) + " -->")
	if re.MatchString(content) {
		content = re.ReplaceAllString(content, block)
	} else {
		content += block
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// recordStepOutput appends the full response of a step to the execution record.
func (e *Engine) recordStepOutput(req *model.Requirement, stepNo int, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	title := fmt.Sprintf("%d. %s", stepNo, constant.StepTitle(stepNo))
	key := fmt.Sprintf("step%d", stepNo)
	return e.upsertRecordSection(req, key, title, text)
}

// recordGrillConversation appends the step-5 Q&A transcript.
func (e *Engine) recordGrillConversation(req *model.Requirement, messages []*model.Message) error {
	var b strings.Builder
	for _, m := range messages {
		if m.RelatedStep != constant.StepGrill {
			continue
		}
		if m.Kind == constant.MsgKindQuestions || m.Kind == constant.MsgKindGate {
			continue
		}
		if m.Role != constant.RoleUser && m.Role != constant.RoleAssistant {
			continue
		}
		text := strings.TrimSpace(m.Content)
		if text == "" {
			continue
		}
		role := "用户"
		if m.Role == constant.RoleAssistant {
			role = "助手"
		}
		b.WriteString("### " + role + "\n\n")
		b.WriteString(id.Short(text, 4000))
		b.WriteString("\n\n")
	}
	if strings.TrimSpace(b.String()) == "" {
		return nil
	}
	return e.upsertRecordSection(req, "step5", "5. 问答记录", b.String())
}
