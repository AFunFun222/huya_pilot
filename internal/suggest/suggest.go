package suggest

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"take_it_easy/internal/config"
	"take_it_easy/internal/id"
	"take_it_easy/internal/model"
	"take_it_easy/internal/store"
)

type Evidence struct {
	Type    string `json:"type"`
	Summary string `json:"summary"`
	Ref     string `json:"ref"`
}

type Suggester struct {
	cfg   *config.Config
	store *store.Store
}

func New(cfg *config.Config, st *store.Store) *Suggester {
	return &Suggester{cfg: cfg, store: st}
}

type builder struct {
	name     string
	score    int64
	evidence []Evidence
}

func (b *builder) add(score int64, ev Evidence) {
	if score > b.score {
		b.score = score
	}
	for _, old := range b.evidence {
		if old == ev {
			return
		}
	}
	b.evidence = append(b.evidence, ev)
}

// Suggest returns candidate services with evidence drawn from keywords,
// module dependencies and historical co-occurrence.
func (s *Suggester) Suggest(ctx context.Context, req *model.Requirement) ([]*model.ServiceCandidate, error) {
	repos, err := s.store.ListRepos(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	selected := make([]string, 0, len(repos))
	for _, r := range repos {
		selected = append(selected, r.ServiceName)
	}
	text := strings.ToLower(req.Name + " " + req.Description)
	builders := map[string]*builder{}
	ensure := func(name string) *builder {
		if b, ok := builders[name]; ok {
			return b
		}
		b := &builder{name: name}
		builders[name] = b
		return b
	}
	for _, svc := range s.cfg.Services {
		hit := strings.Contains(text, strings.ToLower(svc.Name))
		if !hit {
			for _, alias := range svc.Aliases {
				if alias != "" && strings.Contains(text, strings.ToLower(alias)) {
					hit = true
					break
				}
			}
		}
		if hit {
			ensure(svc.Name).add(60, Evidence{Type: "keyword", Summary: "需求文本命中服务名或别名", Ref: svc.Name})
		}
	}
	for _, repo := range repos {
		deps := moduleDependencies(repo.LocalPath)
		for _, dep := range deps {
			b := ensure(dep.name)
			b.add(80, Evidence{Type: "dependency", Summary: "已选服务的 go.mod 依赖该模块", Ref: dep.ref})
		}
		ensure(repo.ServiceName).add(100, Evidence{Type: "selected", Summary: "已选择的服务", Ref: repo.LocalPath})
	}
	if len(selected) > 0 {
		names, err := s.store.ServiceCooccurrence(ctx, req.ID, selected)
		if err == nil {
			for _, name := range names {
				ensure(name).add(40, Evidence{Type: "history", Summary: "历史需求中与已选服务共同出现", Ref: name})
			}
		}
	}
	list := make([]*builder, 0, len(builders))
	for _, b := range builders {
		if b.name == "" {
			continue
		}
		list = append(list, b)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score == list[j].score {
			return list[i].name < list[j].name
		}
		return list[i].score > list[j].score
	})
	out := make([]*model.ServiceCandidate, 0, len(list))
	for _, b := range list {
		raw, _ := json.Marshal(b.evidence)
		out = append(out, &model.ServiceCandidate{
			RequirementID: req.ID,
			ServiceName:   b.name,
			CloneURL:      s.cfg.CloneURLByName(b.name),
			EvidenceJSON:  string(raw),
			Score:         b.score,
			Decision:      "pending",
		})
	}
	return out, nil
}

type depHit struct {
	name string
	ref  string
}

func moduleDependencies(repoPath string) []depHit {
	if repoPath == "" {
		return nil
	}
	f, err := os.Open(filepath.Join(repoPath, "go.mod"))
	if err != nil {
		return nil
	}
	defer f.Close()
	seen := map[string]bool{}
	out := make([]depHit, 0)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		idx := strings.Index(line, "git.huya.info/projecta/")
		if idx < 0 {
			continue
		}
		path := line[idx+len("git.huya.info/projecta/"):]
		fields := strings.Fields(path)
		if len(fields) == 0 {
			continue
		}
		parts := strings.Split(fields[0], "/")
		name := parts[len(parts)-1]
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, depHit{name: name, ref: filepath.Join(repoPath, "go.mod") + ": " + id.Short(line, 120)})
	}
	return out
}
