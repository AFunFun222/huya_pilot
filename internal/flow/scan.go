package flow

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/model"
)

// scanWorkspace indexes documents and config artifacts produced by each step.
func (e *Engine) scanWorkspace(ctx context.Context, req *model.Requirement) {
	root := e.docsDir(ctx, req)
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(req.WorkspacePath, path)
		if relErr != nil {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		docType := documentType(path, ext)
		_ = e.store.UpsertDocument(ctx, &model.Document{
			RequirementID: req.ID,
			DocType:       docType,
			Path:          rel,
			SourceFiles:   "[]",
			CreatedAt:     now(),
		})
		if ext == ".sql" || ext == ".yaml" || ext == ".yml" || ext == ".html" {
			kind := strings.TrimPrefix(ext, ".")
			if kind == "yml" {
				kind = "yaml"
			}
			_ = e.store.UpsertArtifact(ctx, &model.Artifact{
				RequirementID: req.ID,
				Kind:          kind,
				Path:          rel,
				CreatedAt:     now(),
			})
		}
		return nil
	})
}

func documentType(path, ext string) string {
	switch {
	case strings.Contains(filepath.ToSlash(path), "/"+constant.DocConfigDirName+"/"):
		return "config"
	case strings.Contains(filepath.ToSlash(path), "/"+constant.DocSplitDirName+"/"):
		return "split"
	case strings.HasSuffix(path, "测试报告.md"):
		return "test"
	case strings.HasSuffix(path, "监控方案.md"):
		return "monitor"
	case strings.HasSuffix(path, "发布草案.md"), strings.HasSuffix(path, "发布记录.md"):
		return "release"
	case strings.HasSuffix(path, "需求分析报告.md"):
		return "analysis"
	case strings.HasSuffix(path, "需求解析整理.md"):
		return "parsed"
	case strings.HasSuffix(path, "问答记录.md"):
		return "qa"
	case strings.HasSuffix(path, "最小修改半径评审.md"):
		return "radius"
	case strings.HasSuffix(path, "需求描述.md"):
		return "requirement"
	case ext == ".md":
		return "other"
	default:
		return "attachment"
	}
}
