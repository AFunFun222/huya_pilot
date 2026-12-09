package flow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"take_it_easy/internal/claude"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/guard"
	"take_it_easy/internal/id"
	"take_it_easy/internal/model"
	"take_it_easy/internal/prompt"
)

func (e *Engine) runDeliverPlan(ctx context.Context, req *model.Requirement, st *model.RequirementStep) (bool, error) {
	if err := e.ensureDirs(req); err != nil {
		return false, err
	}
	repos, err := e.store.ListRepos(ctx, req.ID)
	if err != nil {
		return false, err
	}
	var b strings.Builder
	b.WriteString("# 发布草案\n\n")
	b.WriteString(fmt.Sprintf("- 需求：%s\n- 分支：%s\n\n", req.Name, req.BranchName))
	b.WriteString("## 逐仓动作\n\n")
	for _, repo := range repos {
		target := e.cfg.TargetBranch(repo.ServiceName)
		b.WriteString(fmt.Sprintf("### %s\n\n", repo.ServiceName))
		if repo.BaseCommit != "" {
			dir := repo.LocalPath
			if dir == "" {
				dir = filepath.Join(req.WorkspacePath, repo.ServiceName)
			}
			if stat, err := e.git.DiffStat(ctx, dir, repo.BaseCommit); err == nil && strings.TrimSpace(stat) != "" {
				b.WriteString("```\n" + stat + "\n```\n\n")
			}
		}
		b.WriteString(fmt.Sprintf("- 提交：`git add -A && git commit -m \"%s\"`\n", req.Name))
		b.WriteString(fmt.Sprintf("- 推送：`git push origin %s`\n", req.BranchName))
		if target != "" && target != constant.MasterBranch {
			b.WriteString(fmt.Sprintf("- 合并：`git checkout %s && git merge --no-ff %s && git push origin %s`\n", target, req.BranchName, target))
		} else {
			b.WriteString("- 合并：未配置测试分支映射，需要人工指定\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("## 发布\n\n")
	b.WriteString("- 测试环境：使用 `/cd-dev` 生成参数并人工确认后执行\n")
	b.WriteString("- 生产环境：**红线禁止**，本工具只生成草案\n")
	docsDir := e.docsDir(ctx, req)
	if err := os.MkdirAll(docsDir, constant.DirPerm); err != nil {
		return false, errs.Newf(errs.CodeInternal, "创建文档目录失败: %v", err)
	}
	path := filepath.Join(docsDir, "发布草案.md")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return false, errs.Newf(errs.CodeInternal, "写入发布草案失败: %v", err)
	}
	return true, nil
}

func (e *Engine) executeDeliverActionsLocked(ctx context.Context, req *model.Requirement, st *model.RequirementStep, services []string) error {
	repos, err := e.store.ListRepos(ctx, req.ID)
	if err != nil {
		return err
	}
	selected := make(map[string]bool, len(services))
	for _, s := range services {
		selected[s] = true
	}
	lines := make([]string, 0, len(repos))
	for _, repo := range repos {
		if len(selected) > 0 && !selected[repo.ServiceName] {
			continue
		}
		dir := repo.LocalPath
		if dir == "" {
			dir = filepath.Join(req.WorkspacePath, repo.ServiceName)
		}
		if !e.git.Exists(dir) {
			return errs.Newf(errs.CodeFailed, "仓库 %s 不存在，无法交付", repo.ServiceName)
		}
		dirty, err := e.git.IsDirty(ctx, dir)
		if err != nil {
			return err
		}
		msg := fmt.Sprintf("%s: %s", req.Category, req.Name)
		if dirty {
			if err := e.checkAndAudit(ctx, req, st, "git add -A"); err != nil {
				return err
			}
			if err := e.checkAndAudit(ctx, req, st, "git commit -m "+msg); err != nil {
				return err
			}
			if err := e.git.AddCommit(ctx, dir, msg); err != nil {
				return err
			}
		}
		if err := e.checkAndAudit(ctx, req, st, "git push origin "+req.BranchName); err != nil {
			return err
		}
		if err := e.git.Push(ctx, dir, req.BranchName); err != nil {
			return err
		}
		target := e.cfg.TargetBranch(repo.ServiceName)
		if target != "" && target != constant.MasterBranch {
			if err := e.checkAndAudit(ctx, req, st, "git merge "+req.BranchName+" "+target); err != nil {
				return err
			}
			if err := e.git.CheckoutBranch(ctx, dir, target); err != nil {
				return err
			}
			mergeMsg := fmt.Sprintf("merge %s into %s", req.BranchName, target)
			autoResolved := false
			if err := e.git.Merge(ctx, dir, req.BranchName, mergeMsg); err != nil {
				if !e.cfg.AutoResolveConflicts {
					_, _ = e.git.Run(ctx, dir, "merge", "--abort")
					_ = e.git.Checkout(ctx, dir, req.BranchName)
					return err
				}
				resolved, resolveErr := e.resolveMergeConflict(ctx, req, dir, req.BranchName, target, mergeMsg)
				if resolveErr != nil {
					_, _ = e.git.Run(ctx, dir, "merge", "--abort")
					_ = e.git.Checkout(ctx, dir, req.BranchName)
					return errs.Newf(errs.CodeFailed, "合并 %s 到 %s 冲突，自动解决失败：%v", req.BranchName, target, resolveErr)
				}
				autoResolved = resolved
			}
			if err := e.checkAndAudit(ctx, req, st, "git push origin "+target); err != nil {
				return err
			}
			if err := e.git.Push(ctx, dir, target); err != nil {
				return err
			}
			if err := e.git.Checkout(ctx, dir, req.BranchName); err != nil {
				return err
			}
			if autoResolved {
				lines = append(lines, fmt.Sprintf("- %s：已自动解决合并冲突，已推送 %s，已合并到 %s", repo.ServiceName, req.BranchName, target))
			} else {
				lines = append(lines, fmt.Sprintf("- %s：已推送 %s，已合并到 %s", repo.ServiceName, req.BranchName, target))
			}
		} else {
			lines = append(lines, fmt.Sprintf("- %s：已推送 %s，未配置测试分支", repo.ServiceName, req.BranchName))
		}
	}
	record := "# 发布记录\n\n" + strings.Join(lines, "\n") + "\n"
	docsDir := e.docsDir(ctx, req)
	if err := os.MkdirAll(docsDir, constant.DirPerm); err != nil {
		return errs.Newf(errs.CodeInternal, "创建文档目录失败: %v", err)
	}
	path := filepath.Join(docsDir, "发布记录.md")
	if err := os.WriteFile(path, []byte(record), 0o644); err != nil {
		return errs.Newf(errs.CodeInternal, "写入发布记录失败: %v", err)
	}
	return nil
}

func (e *Engine) resolveMergeConflict(ctx context.Context, req *model.Requirement, dir, branch, target, mergeMsg string) (bool, error) {
	files, err := e.git.UnmergedFiles(ctx, dir)
	if err != nil {
		return false, err
	}
	if len(files) == 0 {
		return false, errs.New(errs.CodeFailed, "合并失败但未检测到冲突文件")
	}
	p := prompt.MergeConflictPrompt(dir, branch, target, files)
	res, err := e.runner.Run(ctx, claude.Options{
		Workspace: req.WorkspacePath,
		Prompt:    p,
		SessionID: id.UUID(),
		Resume:    false,
		Settings:  filepath.Join(req.WorkspacePath, constant.ClaudeDirName, constant.SettingsFileName),
		Timeout:   time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute,
	}, nil)
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, errs.New(errs.CodeFailed, "冲突解决模型未返回结果")
	}
	remaining, err := e.git.UnmergedFiles(ctx, dir)
	if err != nil {
		return false, err
	}
	if len(remaining) > 0 {
		return false, errs.Newf(errs.CodeFailed, "%d 个文件仍有冲突: %s", len(remaining), strings.Join(remaining, ", "))
	}
	markers, err := e.git.HasConflictMarkers(ctx, dir)
	if err != nil {
		return false, err
	}
	if markers {
		return false, errs.New(errs.CodeFailed, "解决后的文件仍包含冲突标记")
	}
	if e.git.MergeCommitted(ctx, dir) {
		return true, nil
	}
	if err := e.git.AddCommit(ctx, dir, mergeMsg); err != nil {
		return false, err
	}
	return true, nil
}

func (e *Engine) checkAndAudit(ctx context.Context, req *model.Requirement, st *model.RequirementStep, cmd string) error {
	g := guard.New(req.WorkspacePath)
	checkErr := g.CheckCommand(cmd)
	audit := &model.RedlineAudit{
		RequirementID: req.ID,
		StepID:        st.ID,
		Command:       cmd,
		Verdict:       "allowed",
	}
	if checkErr != nil {
		audit.Verdict = "denied"
		audit.Reason = errs.MessageOf(checkErr)
		e.publishStepEvent(ctx, req.ID, st, constant.EventRedlineDeny, map[string]any{"command": cmd, "reason": audit.Reason})
	}
	_ = e.store.AddAudit(ctx, audit)
	return checkErr
}
