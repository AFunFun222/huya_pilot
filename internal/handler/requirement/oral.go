package requirement

import (
	"context"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
)

// OralReq saves the spoken requirement of step 2.
type OralReq struct {
	ID      int64  `json:"-"`
	Content string `json:"content"`
	Skip    bool   `json:"skip"`
}

// OralRsp is empty on success.
type OralRsp struct{}

// Oral starts step 2 with the provided spoken requirement.
type Oral struct {
	deps *handler.Deps
	req  *OralReq
	rsp  *OralRsp
}

// NewOral builds the spoken requirement handler.
func NewOral(req *OralReq, rsp *OralRsp, deps *handler.Deps) *Oral {
	return &Oral{deps: deps, req: req, rsp: rsp}
}

// Before validates the requirement id and content.
func (h *Oral) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if !h.req.Skip && h.req.Content == "" {
		return errs.New(errs.CodeInvalidParam, "口述需求不能为空")
	}
	return nil
}

// Do saves the description and reruns step 2.
func (h *Oral) Do(ctx context.Context) error {
	return h.deps.Engine.SubmitOral(ctx, h.req.ID, h.req.Content, h.req.Skip)
}

// After runs after step 2 is scheduled.
func (h *Oral) After(ctx context.Context) error {
	return nil
}
