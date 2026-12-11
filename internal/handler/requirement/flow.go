package requirement

import (
	"context"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
)

type StartReq struct {
	ID int64 `json:"-"`
}

type StartRsp struct{}

type Start struct {
	deps *handler.Deps
	req  *StartReq
	rsp  *StartRsp
}

func NewStart(req *StartReq, rsp *StartRsp, deps *handler.Deps) *Start {
	return &Start{deps: deps, req: req, rsp: rsp}
}

func (h *Start) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

func (h *Start) Do(ctx context.Context) error {
	return h.deps.Engine.Start(ctx, h.req.ID)
}

func (h *Start) After(ctx context.Context) error {
	return nil
}

type CancelReq struct {
	ID int64 `json:"-"`
}

type CancelRsp struct{}

type Cancel struct {
	deps *handler.Deps
	req  *CancelReq
	rsp  *CancelRsp
}

func NewCancel(req *CancelReq, rsp *CancelRsp, deps *handler.Deps) *Cancel {
	return &Cancel{deps: deps, req: req, rsp: rsp}
}

func (h *Cancel) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

func (h *Cancel) Do(ctx context.Context) error {
	return h.deps.Engine.Cancel(ctx, h.req.ID)
}

func (h *Cancel) After(ctx context.Context) error {
	return nil
}

type RunStepReq struct {
	ID           int64 `json:"-"`
	StepNo       int   `json:"step_no"`
	CleanContext bool  `json:"clean_context"`
}

type RunStepRsp struct{}

type RunStep struct {
	deps *handler.Deps
	req  *RunStepReq
	rsp  *RunStepRsp
}

func NewRunStep(req *RunStepReq, rsp *RunStepRsp, deps *handler.Deps) *RunStep {
	return &RunStep{deps: deps, req: req, rsp: rsp}
}

func (h *RunStep) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if h.req.StepNo < constant.StepBranch || h.req.StepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	return nil
}

func (h *RunStep) Do(ctx context.Context) error {
	return h.deps.Engine.RunStep(ctx, h.req.ID, h.req.StepNo, h.req.CleanContext)
}

func (h *RunStep) After(ctx context.Context) error {
	return nil
}

type ConfirmReq struct {
	ID        int64    `json:"-"`
	StepNo    int      `json:"step_no"`
	Decision  string   `json:"decision"`
	Comment   string   `json:"comment"`
	Services  []string `json:"services"`
	SkipSplit bool     `json:"skip_split"`
}

type ConfirmRsp struct{}

type Confirm struct {
	deps *handler.Deps
	req  *ConfirmReq
	rsp  *ConfirmRsp
}

func NewConfirm(req *ConfirmReq, rsp *ConfirmRsp, deps *handler.Deps) *Confirm {
	return &Confirm{deps: deps, req: req, rsp: rsp}
}

func (h *Confirm) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if h.req.StepNo < constant.StepBranch || h.req.StepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	switch h.req.Decision {
	case constant.DecisionApprove, constant.DecisionRevise, constant.DecisionRedo:
	default:
		return errs.New(errs.CodeInvalidParam, "decision 必须是 approve/revise/redo")
	}
	return nil
}

func (h *Confirm) Do(ctx context.Context) error {
	return h.deps.Engine.Confirm(ctx, h.req.ID, h.req.StepNo, h.req.Decision, h.req.Comment, h.req.Services, h.req.SkipSplit)
}

func (h *Confirm) After(ctx context.Context) error {
	return nil
}

type SkipReq struct {
	ID     int64 `json:"-"`
	StepNo int   `json:"step_no"`
}

type SkipRsp struct{}

type Skip struct {
	deps *handler.Deps
	req  *SkipReq
	rsp  *SkipRsp
}

func NewSkip(req *SkipReq, rsp *SkipRsp, deps *handler.Deps) *Skip {
	return &Skip{deps: deps, req: req, rsp: rsp}
}

func (h *Skip) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if h.req.StepNo < constant.StepBranch || h.req.StepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	return nil
}

func (h *Skip) Do(ctx context.Context) error {
	return h.deps.Engine.Skip(ctx, h.req.ID, h.req.StepNo)
}

func (h *Skip) After(ctx context.Context) error {
	return nil
}

type RollbackReq struct {
	ID     int64 `json:"-"`
	StepNo int   `json:"-"`
}
type RollbackRsp struct{}

type Rollback struct {
	deps *handler.Deps
	req  *RollbackReq
	rsp  *RollbackRsp
}

func NewRollback(req *RollbackReq, rsp *RollbackRsp, deps *handler.Deps) *Rollback {
	return &Rollback{deps: deps, req: req, rsp: rsp}
}

func (h *Rollback) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if h.req.StepNo < constant.StepBranch || h.req.StepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	return nil
}

func (h *Rollback) Do(ctx context.Context) error {
	return h.deps.Engine.Rollback(ctx, h.req.ID, h.req.StepNo)
}

func (h *Rollback) After(ctx context.Context) error {
	return nil
}

type StopStepReq struct {
	ID     int64 `json:"-"`
	StepNo int   `json:"-"`
}

type StopStepRsp struct{}

type StopStep struct {
	deps *handler.Deps
	req  *StopStepReq
	rsp  *StopStepRsp
}

func NewStopStep(req *StopStepReq, rsp *StopStepRsp, deps *handler.Deps) *StopStep {
	return &StopStep{deps: deps, req: req, rsp: rsp}
}

func (h *StopStep) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if h.req.StepNo < constant.StepBranch || h.req.StepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	return nil
}

func (h *StopStep) Do(ctx context.Context) error {
	return h.deps.Engine.StopStep(ctx, h.req.ID, h.req.StepNo)
}

func (h *StopStep) After(ctx context.Context) error {
	return nil
}
