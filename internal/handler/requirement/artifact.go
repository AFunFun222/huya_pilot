package requirement

import (
	"context"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/model"
)

type ArtifactsReq struct {
	ID int64 `json:"-"`
}

type ArtifactsRsp struct {
	Artifacts []*model.Artifact `json:"artifacts"`
	Documents []*model.Document `json:"documents"`
}

type Artifacts struct {
	deps *handler.Deps
	req  *ArtifactsReq
	rsp  *ArtifactsRsp
}

func NewArtifacts(req *ArtifactsReq, rsp *ArtifactsRsp, deps *handler.Deps) *Artifacts {
	return &Artifacts{deps: deps, req: req, rsp: rsp}
}

func (h *Artifacts) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

func (h *Artifacts) Do(ctx context.Context) error {
	artifacts, err := h.deps.Store.ListArtifacts(ctx, h.req.ID)
	if err != nil {
		return err
	}
	documents, err := h.deps.Store.ListDocuments(ctx, h.req.ID)
	if err != nil {
		return err
	}
	h.rsp.Artifacts = artifacts
	h.rsp.Documents = documents
	return nil
}

func (h *Artifacts) After(ctx context.Context) error {
	return nil
}

type StepLogsReq struct {
	ID     int64 `json:"-"`
	StepNo int   `json:"-"`
	Limit  int   `json:"-"`
}

type StepLogsRsp struct {
	Step   *model.RequirementStep `json:"step"`
	Events []*model.StepEvent     `json:"events"`
}

type StepLogs struct {
	deps *handler.Deps
	req  *StepLogsReq
	rsp  *StepLogsRsp
}

func NewStepLogs(req *StepLogsReq, rsp *StepLogsRsp, deps *handler.Deps) *StepLogs {
	return &StepLogs{deps: deps, req: req, rsp: rsp}
}

func (h *StepLogs) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if h.req.StepNo < constant.StepBranch || h.req.StepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	if h.req.Limit <= 0 {
		h.req.Limit = constant.MessageListLimit
	}
	if h.req.Limit > constant.EventLogLimit {
		h.req.Limit = constant.EventLogLimit
	}
	return nil
}

func (h *StepLogs) Do(ctx context.Context) error {
	st, err := h.deps.Store.GetStep(ctx, h.req.ID, h.req.StepNo)
	if err != nil {
		return err
	}
	events, err := h.deps.Store.ListStepEvents(ctx, h.req.ID, st.ID, h.req.Limit)
	if err != nil {
		return err
	}
	h.rsp.Step = st
	h.rsp.Events = events
	return nil
}

func (h *StepLogs) After(ctx context.Context) error {
	return nil
}
