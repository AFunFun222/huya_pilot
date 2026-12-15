// Package promptcfg manages the editable prompt templates of the 12 steps.
package promptcfg

import (
	"context"
	"strings"
	"unicode/utf8"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/model"
	"take_it_easy/internal/prompt"
)

// maxTemplateRunes caps one prompt template to keep the settings table small.
const maxTemplateRunes = 20000

// Item is one step row shown in the settings dialog.
type Item struct {
	StepNo    int    `json:"step_no"`
	StepKey   string `json:"step_key"`
	Title     string `json:"title"`
	Editable  bool   `json:"editable"`
	Template  string `json:"template"`
	IsCustom  bool   `json:"is_custom"`
	Note      string `json:"note"`
	UpdatedAt int64  `json:"updated_at"`
}

// GetReq lists every step prompt.
type GetReq struct{}

// GetRsp carries the step prompts and the supported placeholders.
type GetRsp struct {
	Steps        []*Item              `json:"steps"`
	Placeholders []prompt.Placeholder `json:"placeholders"`
}

// Get is the handler that lists step prompts.
type Get struct {
	deps *handler.Deps
	req  *GetReq
	rsp  *GetRsp
}

// NewGet builds a prompt list handler.
func NewGet(req *GetReq, rsp *GetRsp, deps *handler.Deps) *Get {
	return &Get{deps: deps, req: req, rsp: rsp}
}

// Before validates the request; listing needs no input.
func (h *Get) Before(ctx context.Context) error {
	return nil
}

// Do loads settings once and assembles the 12 step rows in memory.
func (h *Get) Do(ctx context.Context) error {
	list, err := h.deps.Store.ListSettings(ctx)
	if err != nil {
		return err
	}
	saved := make(map[string]*model.Setting, len(list))
	for _, st := range list {
		saved[st.Key] = st
	}
	steps := make([]*Item, 0, constant.StepTotal)
	for no := constant.StepBranch; no <= constant.StepTotal; no++ {
		steps = append(steps, buildItem(no, saved[prompt.OverrideKey(no)]))
	}
	h.rsp.Steps = steps
	h.rsp.Placeholders = prompt.Placeholders()
	return nil
}

// After runs after the response is assembled.
func (h *Get) After(ctx context.Context) error {
	return nil
}

func buildItem(no int, saved *model.Setting) *Item {
	item := &Item{
		StepNo:   no,
		StepKey:  constant.StepKey(no),
		Title:    constant.StepTitle(no),
		Editable: prompt.Editable(no),
		Note:     prompt.StepNote(no),
	}
	if !item.Editable {
		return item
	}
	if def, ok := prompt.StepTemplate(no); ok {
		item.Template = def
	}
	if saved != nil {
		item.Template = saved.Value
		item.IsCustom = true
		item.UpdatedAt = saved.UpdatedAt
	}
	return item
}

// UpdateReq saves one step template.
type UpdateReq struct {
	StepNo   int    `json:"-"`
	Template string `json:"template"`
}

// UpdateRsp is empty on success.
type UpdateRsp struct{}

// Update is the handler that saves one step template.
type Update struct {
	deps *handler.Deps
	req  *UpdateReq
	rsp  *UpdateRsp
}

// NewUpdate builds a prompt save handler.
func NewUpdate(req *UpdateReq, rsp *UpdateRsp, deps *handler.Deps) *Update {
	return &Update{deps: deps, req: req, rsp: rsp}
}

// Before validates the step number and template content.
func (h *Update) Before(ctx context.Context) error {
	if err := checkEditable(h.req.StepNo); err != nil {
		return err
	}
	h.req.Template = strings.TrimSpace(h.req.Template)
	if h.req.Template == "" {
		return errs.New(errs.CodeInvalidParam, "提示词不能为空")
	}
	if utf8.RuneCountInString(h.req.Template) > maxTemplateRunes {
		return errs.Newf(errs.CodeInvalidParam, "提示词不能超过 %d 个字符", maxTemplateRunes)
	}
	return nil
}

// Do persists the template so the next step execution picks it up.
func (h *Update) Do(ctx context.Context) error {
	return h.deps.Store.SetSetting(ctx, prompt.OverrideKey(h.req.StepNo), h.req.Template)
}

// After runs after the template is saved.
func (h *Update) After(ctx context.Context) error {
	return nil
}

// ResetReq restores one step template to its default.
type ResetReq struct {
	StepNo int `json:"-"`
}

// ResetRsp is empty on success.
type ResetRsp struct{}

// Reset is the handler that deletes a custom template.
type Reset struct {
	deps *handler.Deps
	req  *ResetReq
	rsp  *ResetRsp
}

// NewReset builds a prompt reset handler.
func NewReset(req *ResetReq, rsp *ResetRsp, deps *handler.Deps) *Reset {
	return &Reset{deps: deps, req: req, rsp: rsp}
}

// Before validates the step number.
func (h *Reset) Before(ctx context.Context) error {
	return checkEditable(h.req.StepNo)
}

// Do removes the override, making the built-in template effective again.
func (h *Reset) Do(ctx context.Context) error {
	return h.deps.Store.DeleteSetting(ctx, prompt.OverrideKey(h.req.StepNo))
}

// After runs after the template is reset.
func (h *Reset) After(ctx context.Context) error {
	return nil
}

func checkEditable(stepNo int) error {
	if stepNo < constant.StepBranch || stepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	if !prompt.Editable(stepNo) {
		return errs.Newf(errs.CodeInvalidParam, "第 %d 步不调用模型，没有可编辑的提示词", stepNo)
	}
	return nil
}
