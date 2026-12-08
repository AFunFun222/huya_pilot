package flow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

func (e *Engine) runMonitorGate(ctx context.Context, req *model.Requirement, st *model.RequirementStep) (bool, error) {
	return true, nil
}

func (e *Engine) generateMonitorDoc(ctx context.Context, req *model.Requirement, plan string) error {
	repos, err := e.store.ListRepos(ctx, req.ID)
	if err != nil {
		return err
	}
	services := make([]string, 0, len(repos))
	for _, r := range repos {
		services = append(services, r.ServiceName)
	}
	p := monitorPrompt(req.Name, plan, services)
	dir := e.docsDir(ctx, req)
	if err := os.MkdirAll(dir, constant.DirPerm); err != nil {
		return errs.Newf(errs.CodeInternal, "创建文档目录失败: %v", err)
	}
	md := fmt.Sprintf("# 监控方案\n\n- 方案：%s\n- 需求：%s\n- 服务：%s\n\n## 投喂给线上 Agent 的 Prompt\n\n```text\n%s\n```\n\n## HTML 报告模板\n\n见同目录 监控报告模板.html\n",
		planName(plan), req.Name, strings.Join(services, ", "), p)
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

func planName(plan string) string {
	if plan == constant.MonitorPlanA {
		return "a（2 小时高频）"
	}
	return "b（24 小时递减）"
}

func monitorPrompt(name, plan string, services []string) string {
	cadence := "发布后前 1 小时每 15 分钟输出一份报告，之后每小时输出一份，满 24 小时停止并汇总一份总报告"
	if plan == constant.MonitorPlanA {
		cadence = "发布后前 30 分钟每 10 分钟输出一份报告，后 90 分钟每 20 分钟输出一份，满 2 小时停止并汇总一份总报告"
	}
	svc := strings.Join(services, "、")
	if svc == "" {
		svc = "本次发布涉及的服务"
	}
	return fmt.Sprintf("你负责监控需求「%s」发布后的线上表现。监控对象：%s，重点接口以 PRD 为准。请持续观察接口 QPS、成功率、失败率、P99 耗时、错误码分布、异常日志与下游依赖状态，并对照 PRD 验收点逐条判断返回结果是否符合预期。节奏：%s。每份报告包含时间窗、核心指标与基线对比、异常明细（trace_id 与日志片段）、PRD 对照结论、风险与建议。若成功率跌破基线或出现 P0 级异常，立即单独告警，不必等待下一个周期。报告统一以 HTML 输出。", name, svc, cadence)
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
<h2>PRD 验收点对照</h2>
<table><thead><tr><th>验收点</th><th>预期</th><th>实际</th><th>结论</th></tr></thead>
<tbody>{{PRD_CHECK}}</tbody></table>
<h2>结论与建议</h2>
<p>{{CONCLUSION}}</p>
</body>
</html>
`, name, name, strings.Join(services, "、"), planName(plan))
}
