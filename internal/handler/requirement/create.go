package requirement

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/util/gconv"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/flow"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/id"
	"take_it_easy/internal/model"
)

type CreateReq struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Category     string   `json:"category"`
	Slug         string   `json:"slug"`
	RepoGroupURL string   `json:"repo_group_url"`
	Services     []string `json:"services"`
}

type CreateRsp struct {
	Requirement *model.Requirement `json:"requirement"`
}

type Create struct {
	deps *handler.Deps
	req  *CreateReq
	rsp  *CreateRsp
}

func NewCreate(req *CreateReq, rsp *CreateRsp, deps *handler.Deps) *Create {
	return &Create{deps: deps, req: req, rsp: rsp}
}

func (h *Create) Before(ctx context.Context) error {
	h.req.Name = strings.TrimSpace(h.req.Name)
	if h.req.Name == "" {
		return errs.New(errs.CodeInvalidParam, "需求名称不能为空")
	}
	if h.req.Category == "" {
		h.req.Category = constant.CategoryFeature
	}
	if h.req.Category != constant.CategoryFeature && h.req.Category != constant.CategoryFix {
		return errs.New(errs.CodeInvalidParam, "需求类型必须是 feature 或 fix")
	}
	h.req.Description = strings.TrimSpace(h.req.Description)
	h.req.Services = normalizeServices(h.req.Services)
	for _, name := range h.req.Services {
		if strings.ContainsAny(name, `/\`) {
			return errs.Newf(errs.CodeInvalidParam, "服务名非法: %s", name)
		}
	}
	return nil
}

func (h *Create) Do(ctx context.Context) error {
	base := strings.TrimSpace(h.req.Slug)
	if base != "" {
		base = id.Slug(base)
	} else {
		base = h.deps.Engine.GenerateSlug(ctx, h.req.Name)
	}
	if base == "" {
		base = id.Slug(h.req.Name)
	}
	slug := base
	for i := 2; ; i++ {
		existing, err := h.deps.Store.GetRequirementBySlug(ctx, slug)
		if err != nil {
			return err
		}
		if existing == nil {
			break
		}
		slug = fmt.Sprintf("%s_%s", base, gconv.String(i))
	}
	prefix := constant.BranchFeaturePrefix
	if h.req.Category == constant.CategoryFix {
		prefix = constant.BranchFixPrefix
	}
	branch := fmt.Sprintf("%s/%s_%s", prefix, h.deps.Config.BranchPrefix, slug)
	workspace := filepath.Join(h.deps.Config.CodeRoot(), branch)
	if err := os.MkdirAll(workspace, constant.DirPerm); err != nil {
		return errs.Newf(errs.CodeInternal, "创建工作区失败: %v", err)
	}
	groupURL := h.req.RepoGroupURL
	if groupURL == "" {
		groupURL = h.deps.Config.RepoGroupURL
	}
	r := &model.Requirement{
		Name:          h.req.Name,
		Description:   h.req.Description,
		Slug:          slug,
		Category:      h.req.Category,
		BranchName:    branch,
		WorkspacePath: workspace,
		RepoGroupURL:  groupURL,
		Status:        constant.ReqStatusDraft,
		CurrentStep:   0,
		MonitorPlan:   constant.DefaultMonitorPlan,
	}
	if err := h.deps.Store.CreateRequirement(ctx, r); err != nil {
		return err
	}
	if err := h.deps.Store.EnsureSteps(ctx, r.ID); err != nil {
		return err
	}
	if err := h.createRepos(ctx, r); err != nil {
		return err
	}
	h.rsp.Requirement = r
	return nil
}

func (h *Create) createRepos(ctx context.Context, r *model.Requirement) error {
	names := make([]string, 0, len(h.req.Services))
	for _, name := range h.req.Services {
		url := ""
		if u, ok := h.deps.Config.LookupCloneURL(name); ok {
			url = u
		}
		repo := &model.RequirementRepo{
			RequirementID: r.ID,
			ServiceName:   name,
			CloneURL:      url,
			LocalPath:     filepath.Join(r.WorkspacePath, name),
			BranchName:    r.BranchName,
			CloneStatus:   constant.CloneStatusPending,
			BranchStatus:  constant.BranchStatusPending,
		}
		if err := h.deps.Store.CreateRepo(ctx, repo); err != nil {
			return err
		}
		_ = h.deps.Store.SetCandidateDecision(ctx, r.ID, name, "accepted")
		names = append(names, name)
	}
	var content string
	if len(names) == 0 {
		content = fmt.Sprintf("已创建需求，分支：%s。\n\n还没有登记服务，可以点击右上角「服务」补充。", r.BranchName)
	} else {
		content = fmt.Sprintf("已创建需求，分支：%s。\n\n已登记服务：%s。\n\n第一步会自动搜索未知服务的仓库地址并 clone；需要调整可点击右上角「服务」。",
			r.BranchName, strings.Join(names, "、"))
	}
	_ = h.deps.Store.AddMessage(ctx, &model.Message{
		RequirementID: r.ID,
		Role:          constant.RoleAssistant,
		Kind:          constant.MsgKindText,
		Content:       content,
		RelatedStep:   constant.StepBranch,
	})
	return nil
}

func normalizeServices(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, item := range in {
		parts := strings.FieldsFunc(item, func(r rune) bool {
			return r == ',' || r == '，' || r == '、' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
		})
		for _, part := range parts {
			name := strings.TrimSpace(part)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

func (h *Create) After(ctx context.Context) error {
	return nil
}

type ListReq struct {
	Group string `json:"-"`
}

type ListRsp struct {
	Requirements []*model.Requirement `json:"requirements"`
}

type List struct {
	deps *handler.Deps
	req  *ListReq
	rsp  *ListRsp
}

func NewList(req *ListReq, rsp *ListRsp, deps *handler.Deps) *List {
	return &List{deps: deps, req: req, rsp: rsp}
}

func (h *List) Before(ctx context.Context) error {
	return nil
}

func (h *List) Do(ctx context.Context) error {
	statuses := groupStatuses(h.req.Group)
	list, err := h.deps.Store.ListRequirements(ctx, statuses)
	if err != nil {
		return err
	}
	h.rsp.Requirements = list
	return nil
}

func (h *List) After(ctx context.Context) error {
	return nil
}

func groupStatuses(group string) []string {
	switch group {
	case "active":
		return []string{constant.ReqStatusDraft, constant.ReqStatusRunning, constant.ReqStatusWaitingHuman, constant.ReqStatusFailed}
	case "history":
		return []string{constant.ReqStatusCompleted}
	case "archived":
		return []string{constant.ReqStatusArchived, constant.ReqStatusAborted}
	default:
		return nil
	}
}

type GetReq struct {
	ID int64 `json:"-"`
}

type GetRsp struct {
	Detail *model.Detail `json:"detail"`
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
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

func (h *Get) Do(ctx context.Context) error {
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	if err := h.deps.Store.EnsureSteps(ctx, r.ID); err != nil {
		return err
	}
	steps, err := h.deps.Store.ListSteps(ctx, r.ID)
	if err != nil {
		return err
	}
	repos, err := h.deps.Store.ListRepos(ctx, r.ID)
	if err != nil {
		return err
	}
	artifacts, err := h.deps.Store.ListArtifacts(ctx, r.ID)
	if err != nil {
		return err
	}
	candidates, err := h.deps.Store.ListCandidates(ctx, r.ID)
	if err != nil {
		return err
	}
	h.rsp.Detail = &model.Detail{Requirement: r, Steps: steps, Repos: repos, Artifacts: artifacts, Candidates: candidates}
	h.rsp.Detail.ChatActive = h.deps.Engine.ChatActive(r.ID)
	if len(repos) > 0 {
		h.rsp.Detail.MainService = repos[0].ServiceName
		h.rsp.Detail.MainDocsPath = flow.MainDocsDir(r.Name, repos[0])
	}
	return nil
}

func (h *Get) After(ctx context.Context) error {
	return nil
}
