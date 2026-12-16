package flow

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

const (
	oralPromptedField      = "oral_prompted"
	oralDescriptionMaxRune = 20000
	oralNoneText           = "无"
	oralPromptJSON         = `{"oral_prompted":true}`
)

// oralPrompted reports whether step 2 has already shown the oral requirement dialog.
func oralPrompted(st *model.RequirementStep) bool {
	var payload map[string]any
	if err := json.Unmarshal([]byte(st.InputJSON), &payload); err != nil {
		return false
	}
	value, _ := payload[oralPromptedField].(bool)
	return value
}

// maybePauseForOral stops the first step-2 run until the user provides a spoken requirement.
func (e *Engine) maybePauseForOral(ctx context.Context, req *model.Requirement, st *model.RequirementStep) (bool, error) {
	if st.StepNo != constant.StepReqDoc || st.Attempt > 0 || oralPrompted(st) || req.CurrentStep > constant.StepReqDoc {
		return false, nil
	}
	st.Status = constant.StepStatusWaitingHuman
	st.InputJSON = oralPromptJSON
	if err := e.store.UpdateStep(ctx, st); err != nil {
		return false, err
	}
	req.Status = constant.ReqStatusWaitingHuman
	req.CurrentStep = constant.StepReqDoc
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return false, err
	}
	e.addMessage(ctx, req.ID, constant.RoleAssistant, constant.MsgKindOral,
		"进入第 2 步前，请补充口述需求；如果需求目录里已有文档，可以直接跳过。", constant.StepReqDoc)
	e.publishStepEvent(ctx, req.ID, st, constant.EventStepGate,
		map[string]any{"step_no": st.StepNo, "title": constant.StepTitle(st.StepNo)})
	e.publishRequirement(ctx, req.ID)
	return true, nil
}

// SubmitOral saves the spoken requirement and starts step 2 again.
func (e *Engine) SubmitOral(ctx context.Context, reqID int64, content string, skip bool) error {
	content = strings.TrimSpace(content)
	if content == oralNoneText {
		skip = true
		content = ""
	}
	if !skip && content == "" {
		return errs.New(errs.CodeInvalidParam, "口述需求不能为空")
	}
	if utf8.RuneCountInString(content) > oralDescriptionMaxRune {
		return errs.Newf(errs.CodeInvalidParam, "口述需求不能超过 %d 个字符", oralDescriptionMaxRune)
	}
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return errs.New(errs.CodeConflict, "当前有任务执行中，请稍后再试")
	}
	defer mu.Unlock()
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	st, err := e.store.GetStep(ctx, reqID, constant.StepReqDoc)
	if err != nil {
		return err
	}
	if st.Status != constant.StepStatusWaitingHuman || !oralPrompted(st) {
		return errs.New(errs.CodeConflict, "当前不在等待口述需求")
	}
	if !skip {
		req.Description = content
	}
	req.Status = constant.ReqStatusRunning
	req.CurrentStep = constant.StepReqDoc
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return err
	}
	if err := e.store.ResetStep(ctx, reqID, constant.StepReqDoc); err != nil {
		return err
	}
	message := content
	if skip {
		message = "跳过口述需求，使用需求目录中的文档。"
	}
	e.addMessage(ctx, reqID, constant.RoleUser, constant.MsgKindText, message, constant.StepReqDoc)
	e.publishRequirement(ctx, reqID)
	go e.runLoop(context.Background(), reqID)
	return nil
}
