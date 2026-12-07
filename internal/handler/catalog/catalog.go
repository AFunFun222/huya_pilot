package catalog

import (
	"context"
	"strings"

	"take_it_easy/internal/handler"
)

// Option 描述新建需求时可搜索的服务，aliases 用于模糊匹配。
type Option struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
}

// ListReq 服务目录查询请求。
type ListReq struct{}

// ListRsp 常用服务与已配置服务。
type ListRsp struct {
	Services []Option `json:"services"`
}

// List 返回新建需求时的服务候选。
type List struct {
	deps *handler.Deps
	req  *ListReq
	rsp  *ListRsp
}

// NewList 创建服务目录处理器。
func NewList(req *ListReq, rsp *ListRsp, deps *handler.Deps) *List {
	return &List{deps: deps, req: req, rsp: rsp}
}

// Before 无前置校验。
func (h *List) Before(ctx context.Context) error {
	return nil
}

// Do 合并 common_services 与 services，保持配置顺序并去重。
func (h *List) Do(ctx context.Context) error {
	seen := make(map[string]bool)
	out := make([]Option, 0, len(h.deps.Config.CommonServices)+len(h.deps.Config.Services))
	for _, name := range h.deps.Config.CommonServices {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, Option{Name: name, Aliases: h.aliases(name)})
	}
	for _, svc := range h.deps.Config.Services {
		if svc.Name == "" || seen[svc.Name] {
			continue
		}
		seen[svc.Name] = true
		out = append(out, Option{Name: svc.Name, Aliases: svc.Aliases})
	}
	h.rsp.Services = out
	return nil
}

// After 无后置处理。
func (h *List) After(ctx context.Context) error {
	return nil
}

func (h *List) aliases(name string) []string {
	svc, ok := h.deps.Config.ServiceByName(name)
	if !ok || len(svc.Aliases) == 0 {
		return []string{}
	}
	return svc.Aliases
}
