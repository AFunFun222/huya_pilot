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

// DeleteReq 删除需求，confirm_name 必须与需求名称完全一致。
type DeleteReq struct {
	ID          int64  `json:"-"`
	ConfirmName string `json:"confirm_name"`
}

// DeleteRsp 返回工作区清理结果。
type DeleteRsp struct {
	WorkspacePath    string `json:"workspace_path"`
	WorkspaceRemoved bool   `json:"workspace_removed"`
	Warning          string `json:"warning,omitempty"`
}

// Delete 删除需求及其全部关联数据与工作区目录。
type Delete struct {
	deps        *handler.Deps
	req         *DeleteReq
	rsp         *DeleteRsp
	requirement *model.Requirement
}

// NewDelete 创建删除需求的处理器。
func NewDelete(req *DeleteReq, rsp *DeleteRsp, deps *handler.Deps) *Delete {
	return &Delete{deps: deps, req: req, rsp: rsp}
}

// Before 校验需求名称。
func (h *Delete) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(h.req.ConfirmName) != r.Name {
		return errs.Newf(errs.CodeInvalidParam, "需求名称不匹配，请输入完整的「%s」", r.Name)
	}
	h.requirement = r
	return nil
}

// Do 先强制终止执行中的流程，再删除数据库记录并清理工作区目录。
func (h *Delete) Do(ctx context.Context) error {
	r := h.requirement
	if err := h.deps.Engine.Stop(ctx, r.ID); err != nil {
		return err
	}
	if err := h.deps.Store.DeleteRequirement(ctx, r.ID); err != nil {
		return err
	}
	removed, warning := h.removeWorkspace(r.WorkspacePath)
	h.rsp.WorkspacePath = r.WorkspacePath
	h.rsp.WorkspaceRemoved = removed
	h.rsp.Warning = warning
	return nil
}

// After 无后置处理。
func (h *Delete) After(ctx context.Context) error {
	return nil
}

func (h *Delete) removeWorkspace(path string) (bool, string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return false, ""
	}
	if !h.withinAllowedRoot(path) {
		return false, "工作区路径不在允许删除的目录内，已跳过: " + path
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return true, ""
		}
		return false, "检查工作区失败: " + err.Error()
	}
	if err := os.RemoveAll(path); err != nil {
		return false, "工作区删除失败: " + err.Error()
	}
	return true, ""
}

func (h *Delete) withinAllowedRoot(path string) bool {
	roots := []string{
		h.deps.Config.CodeRoot(),
		filepath.Join(h.deps.Config.DataDir, constant.LegacyWorkspacesDirName),
	}
	for _, root := range roots {
		if pathInside(root, path) {
			return true
		}
	}
	return false
}

func pathInside(root, target string) bool {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return false
	}
	if rel == "." {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
