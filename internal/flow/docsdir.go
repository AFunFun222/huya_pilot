package flow

import (
	"os"
	"path/filepath"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

// MainDocsDir returns docs/<requirement name> under the primary service repo.
// The primary service is the first selected one (repos are ordered by id asc).
func MainDocsDir(reqName string, repo *model.RequirementRepo) string {
	return filepath.Join(repo.LocalPath, constant.DocsDirName, safeName(reqName))
}

// EnsureMainDocsDir creates the requirement folder under the primary service repo.
func EnsureMainDocsDir(req *model.Requirement, repos []*model.RequirementRepo) (string, *model.RequirementRepo, error) {
	if len(repos) == 0 {
		return "", nil, errs.New(errs.CodeInvalidParam, "请先选择并确认要克隆的服务")
	}
	main := repos[0]
	info, err := os.Stat(main.LocalPath)
	if err != nil {
		return "", nil, errs.Newf(errs.CodeConflict, "主服务 %s 仓库尚未克隆，请先执行第 1 步创建分支", main.ServiceName)
	}
	if !info.IsDir() {
		return "", nil, errs.Newf(errs.CodeConflict, "主服务 %s 仓库路径不是目录: %s", main.ServiceName, main.LocalPath)
	}
	dir := MainDocsDir(req.Name, main)
	for _, d := range []string{dir, filepath.Join(dir, constant.DocSplitDirName), filepath.Join(dir, constant.DocConfigDirName)} {
		if err := os.MkdirAll(d, constant.DirPerm); err != nil {
			return "", nil, errs.Newf(errs.CodeInternal, "创建主服务需求目录失败: %v", err)
		}
	}
	return dir, main, nil
}
