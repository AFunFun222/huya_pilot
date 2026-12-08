package requirement

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/model"
)

// DocumentReq 读取需求索引中的一份文档。
type DocumentReq struct {
	ID   int64  `json:"-"`
	Path string `json:"-"`
}

// DocumentRsp 返回文档内容，供前端 Markdown 预览。
type DocumentRsp struct {
	Path    string `json:"path"`
	DocType string `json:"doc_type"`
	Content string `json:"content"`
}

// Document 读取需求工作区内的文档内容。
type Document struct {
	deps     *handler.Deps
	req      *DocumentReq
	rsp      *DocumentRsp
	document *model.Document
}

// NewDocument 创建文档读取处理器。
func NewDocument(req *DocumentReq, rsp *DocumentRsp, deps *handler.Deps) *Document {
	return &Document{deps: deps, req: req, rsp: rsp}
}

// Before 校验路径是否属于该需求的文档索引。
func (h *Document) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	path := strings.TrimSpace(h.req.Path)
	if path == "" {
		return errs.New(errs.CodeInvalidParam, "文档路径不能为空")
	}
	if filepath.IsAbs(path) {
		return errs.New(errs.CodeForbidden, "文档路径非法")
	}
	clean := filepath.Clean(filepath.FromSlash(path))
	docs, err := h.deps.Store.ListDocuments(ctx, h.req.ID)
	if err != nil {
		return err
	}
	for _, d := range docs {
		if filepath.Clean(filepath.FromSlash(d.Path)) == clean {
			h.document = d
			return nil
		}
	}
	return errs.New(errs.CodeNotFound, "文档不在本需求的索引中")
}

// Do 读取文档正文并限制大小。
func (h *Document) Do(ctx context.Context) error {
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	full := filepath.Join(r.WorkspacePath, filepath.FromSlash(h.document.Path))
	if !pathInside(r.WorkspacePath, full) {
		return errs.New(errs.CodeForbidden, "文档路径非法")
	}
	info, err := os.Stat(full)
	if err != nil {
		return errs.Newf(errs.CodeNotFound, "文档不存在: %v", err)
	}
	if info.IsDir() {
		return errs.New(errs.CodeInvalidParam, "文档路径不是文件")
	}
	if info.Size() > constant.DocReadLimit {
		return errs.New(errs.CodeInvalidParam, "文档过大，无法预览")
	}
	raw, err := os.ReadFile(full)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "读取文档失败: %v", err)
	}
	h.rsp.Path = h.document.Path
	h.rsp.DocType = h.document.DocType
	h.rsp.Content = string(raw)
	return nil
}

// After 无后置处理。
func (h *Document) After(ctx context.Context) error {
	return nil
}
