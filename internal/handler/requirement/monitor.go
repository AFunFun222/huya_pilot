package requirement

import (
	"context"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
)

// MonitorReq regenerates the monitoring docs of one requirement.
type MonitorReq struct {
	ID int64 `json:"-"`
}

// MonitorRsp is empty on success.
type MonitorRsp struct{}

// Monitor rebuilds the monitoring prompt from the current branch diff.
type Monitor struct {
	deps *handler.Deps
	req  *MonitorReq
	rsp  *MonitorRsp
}

// NewMonitor builds a monitoring regeneration handler.
func NewMonitor(req *MonitorReq, rsp *MonitorRsp, deps *handler.Deps) *Monitor {
	return &Monitor{deps: deps, req: req, rsp: rsp}
}

// Before validates the requirement id.
func (h *Monitor) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

// Do runs the monitoring agent and rewrites 监控方案.md.
func (h *Monitor) Do(ctx context.Context) error {
	return h.deps.Engine.RegenerateMonitor(ctx, h.req.ID)
}

// After runs after the docs are rewritten.
func (h *Monitor) After(ctx context.Context) error {
	return nil
}
