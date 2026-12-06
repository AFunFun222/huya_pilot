package requirement

import (
	"context"
	"path/filepath"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/model"
)

type SuggestReq struct {
	ID int64 `json:"-"`
}

type SuggestRsp struct {
	Candidates []*model.ServiceCandidate `json:"candidates"`
}

type Suggest struct {
	deps *handler.Deps
	req  *SuggestReq
	rsp  *SuggestRsp
}

func NewSuggest(req *SuggestReq, rsp *SuggestRsp, deps *handler.Deps) *Suggest {
	return &Suggest{deps: deps, req: req, rsp: rsp}
}

func (h *Suggest) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

func (h *Suggest) Do(ctx context.Context) error {
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	list, err := h.deps.Suggester.Suggest(ctx, r)
	if err != nil {
		return err
	}
	if err := h.deps.Store.ReplaceCandidates(ctx, h.req.ID, list); err != nil {
		return err
	}
	saved, err := h.deps.Store.ListCandidates(ctx, h.req.ID)
	if err != nil {
		return err
	}
	h.rsp.Candidates = saved
	return nil
}

func (h *Suggest) After(ctx context.Context) error {
	return nil
}

type ServiceItem struct {
	Name     string `json:"name"`
	CloneURL string `json:"clone_url"`
}

type CloneReq struct {
	ID       int64         `json:"-"`
	Services []ServiceItem `json:"services"`
}

type CloneRsp struct {
	Repos []*model.RequirementRepo `json:"repos"`
}

type Clone struct {
	deps *handler.Deps
	req  *CloneReq
	rsp  *CloneRsp
}

func NewClone(req *CloneReq, rsp *CloneRsp, deps *handler.Deps) *Clone {
	return &Clone{deps: deps, req: req, rsp: rsp}
}

func (h *Clone) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	if len(h.req.Services) == 0 {
		return errs.New(errs.CodeInvalidParam, "至少选择一个服务")
	}
	for i := range h.req.Services {
		h.req.Services[i].Name = strings.TrimSpace(h.req.Services[i].Name)
		if h.req.Services[i].Name == "" {
			return errs.New(errs.CodeInvalidParam, "服务名不能为空")
		}
		if strings.ContainsAny(h.req.Services[i].Name, `/\`) {
			return errs.Newf(errs.CodeInvalidParam, "服务名非法: %s", h.req.Services[i].Name)
		}
	}
	return nil
}

func (h *Clone) Do(ctx context.Context) error {
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	existing, err := h.deps.Store.ListRepos(ctx, r.ID)
	if err != nil {
		return err
	}
	existingByName := make(map[string]*model.RequirementRepo, len(existing))
	for _, repo := range existing {
		existingByName[repo.ServiceName] = repo
	}
	for _, svc := range h.req.Services {
		url := svc.CloneURL
		if url == "" {
			if u, ok := h.deps.Config.LookupCloneURL(svc.Name); ok {
				url = u
			}
		}
		if repo, ok := existingByName[svc.Name]; ok {
			if repo.CloneURL == "" && url != "" {
				repo.CloneURL = url
				if err := h.deps.Store.UpdateRepo(ctx, repo); err != nil {
					return err
				}
			}
			continue
		}
		repo := &model.RequirementRepo{
			RequirementID: r.ID,
			ServiceName:   svc.Name,
			CloneURL:      url,
			LocalPath:     filepath.Join(r.WorkspacePath, svc.Name),
			BranchName:    r.BranchName,
			CloneStatus:   constant.CloneStatusPending,
			BranchStatus:  constant.BranchStatusPending,
		}
		if err := h.deps.Store.CreateRepo(ctx, repo); err != nil {
			return err
		}
		_ = h.deps.Store.SetCandidateDecision(ctx, r.ID, svc.Name, "accepted")
	}
	repos, err := h.deps.Store.ListRepos(ctx, r.ID)
	if err != nil {
		return err
	}
	h.rsp.Repos = repos
	return nil
}

func (h *Clone) After(ctx context.Context) error {
	return nil
}
