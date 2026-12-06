package flow

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"take_it_easy/internal/config"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
)

// resolveCloneURL finds a service repository in this order:
// history -> direct local clone -> catalog -> deep local search -> GitLab API -> group probing.
func (e *Engine) resolveCloneURL(ctx context.Context, service string) (string, error) {
	if url, err := e.store.FindRepoCloneURL(ctx, service); err == nil && url != "" {
		return url, nil
	}
	if url, ok := e.findLocalDirect(ctx, service); ok {
		return url, nil
	}
	if url, ok := e.cfg.LookupCloneURL(service); ok {
		return url, nil
	}
	if url, ok := e.findLocalDeep(ctx, service); ok {
		return url, nil
	}
	if url, ok := e.searchGitLab(ctx, service); ok {
		return url, nil
	}
	candidates := make([]string, 0, len(e.cfg.ServiceSearchGroups)+1)
	seen := map[string]bool{}
	add := func(path string) {
		url := fmt.Sprintf(e.cfg.CloneURLTemplate, path)
		if seen[url] {
			return
		}
		seen[url] = true
		candidates = append(candidates, url)
	}
	for _, group := range e.cfg.ServiceSearchGroups {
		group = strings.Trim(strings.TrimSpace(group), "/")
		if group == "" {
			continue
		}
		add(group + "/" + service)
	}
	add(service)
	for _, url := range candidates {
		checkCtx, cancel := context.WithTimeout(ctx, time.Duration(constant.ServiceSearchSec)*time.Second)
		err := e.git.LsRemote(checkCtx, url)
		cancel()
		if err == nil {
			return url, nil
		}
	}
	return "", errs.Newf(errs.CodeFailed, "无法定位服务 %s 的仓库地址；请把本地 clone 放到 local_search_roots，或配置 GITLAB_TOKEN，或手动填写 clone 地址", service)
}

func (e *Engine) findLocalDirect(ctx context.Context, service string) (string, bool) {
	for _, root := range e.cfg.LocalSearchRoots {
		root = config.ExpandHome(strings.TrimSpace(root))
		if root == "" {
			continue
		}
		if url, ok := e.remoteOf(ctx, filepath.Join(root, service)); ok {
			return url, true
		}
	}
	return "", false
}

func (e *Engine) findLocalDeep(ctx context.Context, service string) (string, bool) {
	for _, root := range e.cfg.LocalSearchRoots {
		root = config.ExpandHome(strings.TrimSpace(root))
		if root == "" {
			continue
		}
		if url, ok := e.walkForService(ctx, root, service); ok {
			return url, true
		}
	}
	return "", false
}

func (e *Engine) remoteOf(ctx context.Context, dir string) (string, bool) {
	if !e.git.Exists(dir) {
		return "", false
	}
	url, err := e.git.RemoteURL(ctx, dir)
	if err != nil || strings.TrimSpace(url) == "" {
		return "", false
	}
	return strings.TrimSpace(url), true
}

func (e *Engine) walkForService(ctx context.Context, root, service string) (string, bool) {
	cleanRoot := filepath.Clean(root)
	baseDepth := strings.Count(cleanRoot, string(os.PathSeparator))
	found := ""
	_ = filepath.WalkDir(cleanRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		depth := strings.Count(filepath.Clean(path), string(os.PathSeparator)) - baseDepth
		if depth > constant.LocalSearchMaxDepth {
			return filepath.SkipDir
		}
		if path != cleanRoot && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if d.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if d.Name() == service {
			if url, ok := e.remoteOf(ctx, path); ok {
				found = url
				return filepath.SkipAll
			}
		}
		return nil
	})
	return found, found != ""
}

type gitlabProject struct {
	Path              string `json:"path"`
	Name              string `json:"name"`
	PathWithNamespace string `json:"path_with_namespace"`
	SSHURLToRepo      string `json:"ssh_url_to_repo"`
	HTTPURLToRepo     string `json:"http_url_to_repo"`
}

func (e *Engine) searchGitLab(ctx context.Context, service string) (string, bool) {
	if e.cfg.GitLabAPIURL == "" || e.cfg.GitLabToken == "" {
		return "", false
	}
	endpoint := strings.TrimRight(e.cfg.GitLabAPIURL, "/") + "/projects"
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", false
	}
	q := u.Query()
	q.Set("search", service)
	q.Set("per_page", "20")
	q.Set("simple", "true")
	u.RawQuery = q.Encode()
	reqCtx, cancel := context.WithTimeout(ctx, time.Duration(constant.GitLabSearchSec)*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("PRIVATE-TOKEN", e.cfg.GitLabToken)
	client := &http.Client{Timeout: time.Duration(constant.GitLabSearchSec) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", false
	}
	var projects []gitlabProject
	if err := json.NewDecoder(io.LimitReader(resp.Body, constant.GitLabRespLimit)).Decode(&projects); err != nil {
		return "", false
	}
	for _, p := range projects {
		if p.Path != service && p.Name != service && !strings.HasSuffix(p.PathWithNamespace, "/"+service) {
			continue
		}
		if p.SSHURLToRepo != "" {
			return p.SSHURLToRepo, true
		}
		if p.HTTPURLToRepo != "" {
			return p.HTTPURLToRepo, true
		}
	}
	return "", false
}
