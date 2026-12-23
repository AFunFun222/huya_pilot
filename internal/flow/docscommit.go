package flow

import (
	"context"
	"fmt"
	"path/filepath"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

// commitDocs commits and pushes the requirement docs in the primary service repo after Step 7.
func (e *Engine) commitDocs(ctx context.Context, req *model.Requirement, st *model.RequirementStep) error {
	repos, err := e.store.ListRepos(ctx, req.ID)
	if err != nil {
		return err
	}
	if len(repos) == 0 {
		return errs.New(errs.CodeInvalidParam, "请先选择并确认要克隆的服务")
	}
	main := repos[0]
	dir := main.LocalPath
	if dir == "" {
		dir = filepath.Join(req.WorkspacePath, main.ServiceName)
	}
	if !e.git.Exists(dir) {
		return errs.Newf(errs.CodeFailed, "主服务 %s 仓库不存在，无法提交文档", main.ServiceName)
	}
	dirty, err := e.git.IsDirty(ctx, dir)
	if err != nil {
		return err
	}
	if dirty {
		msg := fmt.Sprintf("docs: %s", req.Name)
		if err := e.checkAndAudit(ctx, req, st, "git add ."); err != nil {
			return err
		}
		if err := e.checkAndAudit(ctx, req, st, "git commit -m "+msg); err != nil {
			return err
		}
		if _, err := e.git.Run(ctx, dir, "add", "."); err != nil {
			return err
		}
		if _, err := e.git.Run(ctx, dir, "commit", "-m", msg); err != nil {
			return err
		}
	}
	if err := e.checkAndAudit(ctx, req, st, "git push origin "+req.BranchName); err != nil {
		return err
	}
	return e.git.Push(ctx, dir, req.BranchName)
}
