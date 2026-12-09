package requirement

import (
	"context"
	"os"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
)

// RecordReq 读取需求执行记录。
type RecordReq struct {
	ID int64 `json:"-"`
}

// RecordRsp 返回执行记录内容。
type RecordRsp struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Record 读取需求的单份执行记录。
type Record struct {
	deps *handler.Deps
	req  *RecordReq
	rsp  *RecordRsp
}

// NewRecord 创建执行记录读取处理器。
func NewRecord(req *RecordReq, rsp *RecordRsp, deps *handler.Deps) *Record {
	return &Record{deps: deps, req: req, rsp: rsp}
}

// Before 校验需求 ID。
func (h *Record) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

// Do 读取执行记录文件。
func (h *Record) Do(ctx context.Context) error {
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	path := h.deps.Engine.RecordPath(r)
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return errs.New(errs.CodeNotFound, "执行记录尚未生成")
		}
		return errs.Newf(errs.CodeInternal, "读取执行记录失败: %v", err)
	}
	if info.Size() > constant.DocReadLimit {
		return errs.New(errs.CodeInvalidParam, "执行记录过大，无法预览")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "读取执行记录失败: %v", err)
	}
	h.rsp.Path = path
	h.rsp.Content = string(raw)
	return nil
}

// After 无后置处理。
func (h *Record) After(ctx context.Context) error {
	return nil
}
