package setting

import (
	"context"
	"strings"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/model"
)

type GetReq struct{}

type GetRsp struct {
	Config   any              `json:"config"`
	Settings []*model.Setting `json:"settings"`
}

type Get struct {
	deps *handler.Deps
	req  *GetReq
	rsp  *GetRsp
}

func NewGet(req *GetReq, rsp *GetRsp, deps *handler.Deps) *Get {
	return &Get{deps: deps, req: req, rsp: rsp}
}

func (h *Get) Before(ctx context.Context) error {
	return nil
}

func (h *Get) Do(ctx context.Context) error {
	list, err := h.deps.Store.ListSettings(ctx)
	if err != nil {
		return err
	}
	h.rsp.Config = h.deps.Config
	h.rsp.Settings = list
	return nil
}

func (h *Get) After(ctx context.Context) error {
	return nil
}

type UpdateReq struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type UpdateRsp struct{}

type Update struct {
	deps *handler.Deps
	req  *UpdateReq
	rsp  *UpdateRsp
}

func NewUpdate(req *UpdateReq, rsp *UpdateRsp, deps *handler.Deps) *Update {
	return &Update{deps: deps, req: req, rsp: rsp}
}

func (h *Update) Before(ctx context.Context) error {
	h.req.Key = strings.TrimSpace(h.req.Key)
	if h.req.Key == "" {
		return errs.New(errs.CodeInvalidParam, "配置 key 不能为空")
	}
	return nil
}

func (h *Update) Do(ctx context.Context) error {
	return h.deps.Store.SetSetting(ctx, h.req.Key, h.req.Value)
}

func (h *Update) After(ctx context.Context) error {
	return nil
}
