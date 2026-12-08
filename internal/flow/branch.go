package flow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/guard"
	"take_it_easy/internal/model"
)

func (e *Engine) runBranch(ctx context.Context, req *model.Requirement, st *model.RequirementStep) (bool, error) {
	if err := e.ensureDirs(req); err != nil {
		return false, err
	}
	if err := guard.Install(req.WorkspacePath); err != nil {
		return false, err
	}
	repos, err := e.store.ListRepos(ctx, req.ID)
	if err != nil {
		return false, err
	}
	if len(repos) == 0 {
		return false, errs.New(errs.CodeInvalidParam, "请先选择并确认要克隆的服务")
	}
	branch := strings.TrimSpace(req.BranchName)
	if branch == "" {
		return false, errs.New(errs.CodeInvalidParam, "分支名为空")
	}
	lines := make([]string, 0, len(repos))
	for _, repo := range repos {
		local := filepath.Join(req.WorkspacePath, repo.ServiceName)
		if repo.CloneURL == "" && e.git.Exists(local) {
			if url, err := e.git.RemoteURL(ctx, local); err == nil {
				repo.CloneURL = url
			}
		}
		if repo.CloneURL == "" {
			url, err := e.resolveCloneURL(ctx, repo.ServiceName)
			if err != nil {
				repo.CloneStatus = constant.CloneStatusFailed
				repo.LocalPath = local
				_ = e.store.UpdateRepo(ctx, repo)
				return false, err
			}
			repo.CloneURL = url
			e.addMessage(ctx, req.ID, constant.RoleAssistant, constant.MsgKindText,
				fmt.Sprintf("服务 %s 仓库：%s", repo.ServiceName, url), constant.StepBranch)
		}
		fresh := false
		if !e.git.Exists(local) {
			if err := e.git.Clone(ctx, repo.CloneURL, local); err != nil {
				repo.CloneStatus = constant.CloneStatusFailed
				repo.LocalPath = local
				_ = e.store.UpdateRepo(ctx, repo)
				return false, err
			}
			fresh = true
		}
		repo.CloneStatus = constant.CloneStatusCloned
		repo.LocalPath = local
		repo.BranchName = branch
		dirty, err := e.git.IsDirty(ctx, local)
		if err != nil {
			return false, err
		}
		if dirty {
			repo.BranchStatus = constant.BranchStatusFailed
			_ = e.store.UpdateRepo(ctx, repo)
			return false, errs.Newf(errs.CodeConflict, "仓库 %s 存在未提交变更，请先处理后再执行", repo.ServiceName)
		}
		switch {
		case e.git.BranchExists(ctx, local, branch):
			if err := e.git.Checkout(ctx, local, branch); err != nil {
				return false, err
			}
		case fresh:
			if err := e.git.CreateBranch(ctx, local, branch); err != nil {
				return false, err
			}
		default:
			if err := e.checkoutMaster(ctx, local); err != nil {
				return false, err
			}
			if err := e.git.Pull(ctx, local, "origin", constant.MasterBranch); err != nil {
				return false, err
			}
			if err := e.git.CreateBranch(ctx, local, branch); err != nil {
				return false, err
			}
		}
		base, err := e.git.Head(ctx, local)
		if err != nil {
			return false, err
		}
		repo.BaseCommit = base
		repo.BranchStatus = constant.BranchStatusCreated
		if err := e.store.UpdateRepo(ctx, repo); err != nil {
			return false, err
		}
		lines = append(lines, fmt.Sprintf("- %s：branch=%s，base=%s", repo.ServiceName, branch, base))
	}
	docsPath, mainRepo, err := EnsureMainDocsDir(req, repos)
	if err != nil {
		return false, err
	}
	if err := writeBranchDoc(docsPath, req, branch, lines); err != nil {
		return false, err
	}
	e.addMessage(ctx, req.ID, constant.RoleAssistant, constant.MsgKindText,
		fmt.Sprintf("主服务 %s 的需求目录已创建：%s\n\n可点击页面右上角「打开需求目录」，把需求文档移入该文件夹。",
			mainRepo.ServiceName, docsPath), constant.StepBranch)
	return true, nil
}

func (e *Engine) checkoutMaster(ctx context.Context, dir string) error {
	if err := e.git.Checkout(ctx, dir, constant.MasterBranch); err != nil {
		if err2 := e.git.Checkout(ctx, dir, constant.MainBranch); err2 != nil {
			return err
		}
	}
	return nil
}

func writeBranchDoc(docsDir string, req *model.Requirement, branch string, lines []string) error {
	path := filepath.Join(docsDir, "分支信息.md")
	content := "# 分支信息\n\n" +
		"- 需求：" + req.Name + "\n" +
		"- 分支：" + branch + "\n\n" +
		"## 各服务基线\n\n" + strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return errs.Newf(errs.CodeInternal, "写入分支信息失败: %v", err)
	}
	return nil
}
