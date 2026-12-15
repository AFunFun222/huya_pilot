package flow

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"take_it_easy/internal/claude"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/id"
	"take_it_easy/internal/model"
	"take_it_easy/internal/prompt"
)

const monitorDocLimit = 40

type monitorInterface struct {
	Service string `json:"service"`
	Name    string `json:"name"`
	Change  string `json:"change"`
	File    string `json:"file"`
}

type monitorDocPayload struct {
	Prompt     string             `json:"prompt"`
	Interfaces []monitorInterface `json:"interfaces"`
	Docs       []string           `json:"docs"`
	Summary    string             `json:"summary"`
}

// RegenerateMonitor rebuilds the monitoring docs for an existing requirement.
func (e *Engine) RegenerateMonitor(ctx context.Context, reqID int64) error {
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return errs.New(errs.CodeConflict, "当前有任务执行中，请稍后再试")
	}
	defer mu.Unlock()
	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return errs.New(errs.CodeFailed, "任务已取消")
	}
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	plan := normalizePlan("", req.MonitorPlan)
	if err := e.generateMonitorDoc(ctx, req, plan); err != nil {
		return err
	}
	e.scanWorkspace(ctx, req)
	e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText,
		"监控方案已按本分支实际接口重新生成。", constant.StepDeliver)
	return nil
}

// generateMonitorDoc asks the agent to build the monitoring prompt from the real branch diff.
func (e *Engine) generateMonitorDoc(ctx context.Context, req *model.Requirement, plan string) error {
	repos, err := e.store.ListRepos(ctx, req.ID)
	if err != nil {
		return err
	}
	services := make([]string, 0, len(repos))
	promptRepos := make([]prompt.MonitorRepo, 0, len(repos))
	for _, r := range repos {
		dir := r.LocalPath
		if dir == "" {
			dir = filepath.Join(req.WorkspacePath, r.ServiceName)
		}
		services = append(services, r.ServiceName)
		promptRepos = append(promptRepos, prompt.MonitorRepo{Service: r.ServiceName, Dir: dir, BaseCommit: r.BaseCommit})
	}
	docs := e.monitorDocs(ctx, req, repos)
	p := prompt.MonitorDocPrompt(prompt.MonitorDocContext{
		RequirementName: req.Name,
		Description:     req.Description,
		DocsDir:         e.docsDir(ctx, req),
		MonitorPlan:     plan,
		Services:        services,
		Docs:            docs,
		Repos:           promptRepos,
	})
	res, err := e.runner.Run(ctx, claude.Options{
		Workspace: req.WorkspacePath,
		Prompt:    p,
		SessionID: id.UUID(),
		Resume:    false,
		Settings:  filepath.Join(req.WorkspacePath, constant.ClaudeDirName, constant.SettingsFileName),
		Timeout:   time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute,
	}, nil)
	if err != nil {
		return err
	}
	if res == nil || strings.TrimSpace(res.Text) == "" {
		return errs.New(errs.CodeFailed, "模型未返回监控方案")
	}
	payload, err := parseMonitorDocPayload(res.Text)
	if err != nil {
		return err
	}
	dir := e.docsDir(ctx, req)
	if err := os.MkdirAll(dir, constant.DirPerm); err != nil {
		return errs.Newf(errs.CodeInternal, "创建文档目录失败: %v", err)
	}
	md := monitorMarkdown(req.Name, plan, services, payload, docs)
	if err := os.WriteFile(filepath.Join(dir, "监控方案.md"), []byte(md), 0o644); err != nil {
		return errs.Newf(errs.CodeInternal, "写入监控方案失败: %v", err)
	}
	htmlPath := filepath.Join(dir, "监控报告模板.html")
	if err := os.WriteFile(htmlPath, []byte(monitorHTMLTemplate(req.Name, plan, services)), 0o644); err != nil {
		return errs.Newf(errs.CodeInternal, "写入报告模板失败: %v", err)
	}
	rel, _ := filepath.Rel(req.WorkspacePath, htmlPath)
	_ = e.store.UpsertArtifact(ctx, &model.Artifact{RequirementID: req.ID, Kind: "html", Path: rel, CreatedAt: now()})
	e.publishEvent(ctx, req.ID, 0, constant.EventArtifactNew, map[string]any{"path": rel, "kind": "html"})
	return nil
}

// monitorDocs lists requirement markdown docs as paths relative to the main service repo.
func (e *Engine) monitorDocs(ctx context.Context, req *model.Requirement, repos []*model.RequirementRepo) []string {
	dir := e.docsDir(ctx, req)
	base := ""
	if len(repos) > 0 {
		base = repos[0].LocalPath
		if base == "" {
			base = filepath.Join(req.WorkspacePath, repos[0].ServiceName)
		}
	}
	out := make([]string, 0, 16)
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(path), ".md") {
			return nil
		}
		rel := path
		if base != "" {
			if r, relErr := filepath.Rel(base, path); relErr == nil {
				rel = r
			}
		}
		out = append(out, filepath.ToSlash(rel))
		if len(out) >= monitorDocLimit {
			return fs.SkipAll
		}
		return nil
	})
	return out
}

func parseMonitorDocPayload(text string) (*monitorDocPayload, error) {
	candidates := jsonCandidates(text)
	for i := len(candidates) - 1; i >= 0; i-- {
		var payload monitorDocPayload
		if err := json.Unmarshal([]byte(candidates[i]), &payload); err != nil {
			continue
		}
		if strings.TrimSpace(payload.Prompt) != "" {
			return &payload, nil
		}
	}
	return nil, errs.Newf(errs.CodeFailed, "未能从模型输出中解析出监控 Prompt：%s", id.Short(strings.TrimSpace(text), 300))
}

func monitorMarkdown(reqName, plan string, services []string, payload *monitorDocPayload, docs []string) string {
	var b strings.Builder
	b.WriteString("# 监控方案\n\n")
	fmt.Fprintf(&b, "- 方案：%s\n- 需求：%s\n- 服务：%s\n\n", planName(plan), reqName, strings.Join(services, "、"))
	if payload.Summary != "" {
		b.WriteString("> " + payload.Summary + "\n\n")
	}
	b.WriteString("## 本分支接口变更\n\n")
	if len(payload.Interfaces) == 0 {
		b.WriteString("- 未识别到接口变更，请结合参考文档人工确认。\n")
	} else {
		for _, item := range payload.Interfaces {
			fmt.Fprintf(&b, "- %s · %s · %s · %s\n", item.Service, item.Name, item.Change, item.File)
		}
	}
	b.WriteString("\n## 参考文档\n\n")
	refs := payload.Docs
	if len(refs) == 0 {
		refs = docs
	}
	if len(refs) == 0 {
		b.WriteString("- 未找到需求文档\n")
	} else {
		for _, d := range refs {
			b.WriteString("- " + d + "\n")
		}
	}
	b.WriteString("\n## 投喂给线上 Agent 的 Prompt\n\n```text\n")
	b.WriteString(payload.Prompt)
	b.WriteString("\n```\n\n## HTML 报告模板\n\n见同目录 监控报告模板.html\n")
	return b.String()
}

func planName(plan string) string {
	if plan == constant.MonitorPlanA {
		return "a（2 小时高频）"
	}
	return "b（24 小时递减）"
}

func monitorHTMLTemplate(name, plan string, services []string) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<title>发布监控报告 - %s</title>
<style>
body{font-family:-apple-system,"PingFang SC",sans-serif;max-width:960px;margin:40px auto;padding:0 20px;color:#1a1a1a;background:#fff}
h1{font-size:24px;margin-bottom:4px}
.meta{color:#6b6b6b;font-size:13px;margin-bottom:24px}
.grid{display:grid;grid-template-columns:repeat(5,1fr);gap:12px;margin:20px 0}
.card{border:1px solid #e8e8e8;border-radius:10px;padding:14px}
.card .k{font-size:12px;color:#6b6b6b}
.card .v{font-size:22px;font-weight:600;margin-top:6px}
table{width:100%%;border-collapse:collapse;font-size:13px;margin:12px 0}
th,td{border-bottom:1px solid #eee;text-align:left;padding:8px 6px}
.tag{display:inline-block;padding:2px 8px;border-radius:999px;font-size:12px;border:1px solid #e8e8e8}
.ok{color:#1f8a5b;border-color:#bfe3d0}
.warn{color:#b7791f;border-color:#f0d9a8}
.bad{color:#c53030;border-color:#f3c1c1}
code{background:#f7f7f8;padding:1px 4px;border-radius:4px}
</style>
</head>
<body>
<h1>发布监控报告</h1>
<div class="meta">需求：%s ｜ 服务：%s ｜ 方案：%s ｜ 时间窗：{{TIME_WINDOW}}</div>
<p><span class="tag {{STATUS_CLASS}}">{{STATUS}}</span></p>
<h2>核心指标</h2>
<div class="grid">
<div class="card"><div class="k">QPS</div><div class="v">{{QPS}}</div></div>
<div class="card"><div class="k">成功率</div><div class="v">{{SUCCESS_RATE}}</div></div>
<div class="card"><div class="k">失败率</div><div class="v">{{FAIL_RATE}}</div></div>
<div class="card"><div class="k">P99</div><div class="v">{{P99}}</div></div>
<div class="card"><div class="k">错误数</div><div class="v">{{ERRORS}}</div></div>
</div>
<h2>异常明细</h2>
<table><thead><tr><th>时间</th><th>接口</th><th>错误码</th><th>trace_id</th><th>摘要</th></tr></thead>
<tbody>{{ANOMALIES}}</tbody></table>
<h2>需求文档验收点对照</h2>
<table><thead><tr><th>验收点</th><th>预期</th><th>实际</th><th>结论</th></tr></thead>
<tbody>{{DOC_CHECK}}</tbody></table>
<h2>结论与建议</h2>
<p>{{CONCLUSION}}</p>
</body>
</html>
`, name, name, strings.Join(services, "、"), planName(plan))
}
