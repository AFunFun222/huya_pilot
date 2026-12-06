package guard

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
)

type Guard struct {
	workspace string
}

func New(workspace string) *Guard {
	return &Guard{workspace: filepath.Clean(workspace)}
}

func (g *Guard) Workspace() string {
	return g.workspace
}

var sensitivePatterns = []string{
	".ssh", ".aws", ".gnupg", ".kube", ".env", "id_rsa", "id_ed25519",
}

var protectedNames = []string{constant.GuardFileName, constant.SettingsFileName}

func normalize(cmd string) string {
	return strings.ToLower(strings.Join(strings.Fields(cmd), " "))
}

// CheckCommand blocks destructive or out-of-scope shell commands.
func (g *Guard) CheckCommand(cmd string) error {
	n := normalize(cmd)
	if n == "" {
		return nil
	}
	switch {
	case strings.Contains(n, "git push") && strings.Contains(n, "master"):
		return errs.New(errs.CodeForbidden, "红线：禁止推送 master")
	case strings.Contains(n, "git merge") && strings.Contains(n, "master"):
		return errs.New(errs.CodeForbidden, "红线：禁止合并到 master")
	case strings.Contains(n, "git reset --hard"):
		return errs.New(errs.CodeForbidden, "红线：禁止 git reset --hard")
	case strings.Contains(n, "git push") && (strings.Contains(n, "--force") || strings.Contains(n, " -f ") || strings.Contains(n, " +")):
		return errs.New(errs.CodeForbidden, "红线：禁止 force push")
	case (strings.Contains(n, "cd-dev") || strings.Contains(n, "cdctl")) &&
		(strings.Contains(n, "prod") || strings.Contains(n, "production") || strings.Contains(n, "线上") || strings.Contains(n, "正式")):
		return errs.New(errs.CodeForbidden, "红线：禁止发布生产环境")
	case strings.HasPrefix(n, "sudo ") || strings.Contains(n, " sudo "):
		return errs.New(errs.CodeForbidden, "红线：禁止 sudo")
	case strings.Contains(n, ".claude/"+constant.GuardFileName) || strings.Contains(n, ".claude/"+constant.SettingsFileName):
		return errs.New(errs.CodeForbidden, "红线：禁止修改守卫配置")
	case strings.Contains(n, "git branch") && strings.Contains(n, "master") &&
		(strings.Contains(n, " -d ") || strings.Contains(n, " -d") || strings.Contains(n, " -D")):
		return errs.New(errs.CodeForbidden, "红线：禁止删除 master 分支")
	case strings.Contains(n, "rm -rf /") || strings.Contains(n, "rm -rf ~"):
		return errs.New(errs.CodeForbidden, "红线：禁止删除根目录或家目录")
	case strings.Contains(n, "rm -rf .") && !strings.Contains(n, "rm -rf ./"):
		return errs.New(errs.CodeForbidden, "红线：禁止宽泛删除")
	}
	for _, p := range sensitivePatterns {
		if strings.Contains(n, p) {
			return errs.Newf(errs.CodeForbidden, "红线：禁止访问敏感凭据 %s", p)
		}
	}
	return nil
}

func (g *Guard) CheckPath(path string, write bool) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	p := path
	if !filepath.IsAbs(p) {
		p = filepath.Join(g.workspace, p)
	}
	p = filepath.Clean(p)
	if write {
		if !g.inside(p) {
			return errs.Newf(errs.CodeForbidden, "红线：禁止写入工作区之外的路径 %s", p)
		}
		if g.protected(p) {
			return errs.Newf(errs.CodeForbidden, "红线：禁止修改守卫配置 %s", p)
		}
	}
	low := strings.ToLower(p)
	for _, s := range sensitivePatterns {
		if strings.Contains(low, s) {
			return errs.Newf(errs.CodeForbidden, "红线：禁止访问敏感凭据 %s", p)
		}
	}
	return nil
}

func (g *Guard) inside(p string) bool {
	if g.workspace == "" || g.workspace == "." {
		return false
	}
	if p == g.workspace {
		return true
	}
	return strings.HasPrefix(p, g.workspace+string(os.PathSeparator))
}

func (g *Guard) protected(p string) bool {
	base := filepath.Base(p)
	for _, name := range protectedNames {
		if base != name {
			continue
		}
		return strings.Contains(filepath.ToSlash(p), "/"+constant.ClaudeDirName+"/")
	}
	return false
}

type ToolInput struct {
	Command      string `json:"command"`
	FilePath     string `json:"file_path"`
	NotebookPath string `json:"notebook_path"`
	Path         string `json:"path"`
}

type HookInput struct {
	SessionID string    `json:"session_id"`
	Cwd       string    `json:"cwd"`
	ToolName  string    `json:"tool_name"`
	ToolInput ToolInput `json:"tool_input"`
}

func (g *Guard) CheckTool(tool string, in ToolInput) error {
	switch tool {
	case "Bash":
		return g.CheckCommand(in.Command)
	case "Write", "Edit", "MultiEdit", "NotebookEdit":
		p := in.FilePath
		if p == "" {
			p = in.NotebookPath
		}
		if p == "" {
			p = in.Path
		}
		return g.CheckPath(p, true)
	case "Read":
		p := in.FilePath
		if p == "" {
			p = in.Path
		}
		return g.CheckPath(p, false)
	case "Grep", "Glob", "LS":
		return g.CheckPath(in.Path, false)
	default:
		return nil
	}
}

// HandleHook reads a Claude Code PreToolUse payload and writes a deny decision when needed.
func HandleHook(workspace string, in io.Reader, out io.Writer) error {
	var input HookInput
	if err := json.NewDecoder(in).Decode(&input); err != nil {
		return nil
	}
	g := New(workspace)
	if err := g.CheckTool(input.ToolName, input.ToolInput); err != nil {
		reason := errs.MessageOf(err)
		resp := map[string]any{
			"hookSpecificOutput": map[string]any{
				"hookEventName":            "PreToolUse",
				"permissionDecision":       "deny",
				"permissionDecisionReason": reason,
			},
		}
		enc := json.NewEncoder(out)
		return enc.Encode(resp)
	}
	return nil
}

// Install writes guard.sh and workspace-scoped Claude settings.
func Install(workspace string) error {
	if workspace == "" {
		return errs.New(errs.CodeInvalidParam, "workspace 不能为空")
	}
	dir := filepath.Join(workspace, constant.ClaudeDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return errs.Newf(errs.CodeInternal, "创建 .claude 目录失败: %v", err)
	}
	exe, err := os.Executable()
	if err != nil {
		return errs.Newf(errs.CodeInternal, "定位可执行文件失败: %v", err)
	}
	guardPath := filepath.Join(dir, constant.GuardFileName)
	script := fmt.Sprintf("#!/bin/sh\nEXE=%q\nif [ ! -x \"$EXE\" ]; then EXE=\"$(command -v take_it_easy)\"; fi\nexec \"$EXE\" guard-hook --workspace %q\n", exe, workspace)
	_ = os.Chmod(guardPath, 0o755)
	if err := os.WriteFile(guardPath, []byte(script), 0o555); err != nil {
		return errs.Newf(errs.CodeInternal, "写入 guard.sh 失败: %v", err)
	}
	settings := map[string]any{
		"hooks": map[string]any{
			"PreToolUse": []map[string]any{
				{
					"matcher": "Bash|Write|Edit|MultiEdit|Read|NotebookEdit|Grep|Glob|LS",
					"hooks": []map[string]any{
						{"type": "command", "command": fmt.Sprintf("%q", guardPath)},
					},
				},
			},
		},
	}
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return errs.Newf(errs.CodeInternal, "生成 settings.json 失败: %v", err)
	}
	settingsPath := filepath.Join(dir, constant.SettingsFileName)
	_ = os.Chmod(settingsPath, 0o644)
	if err := os.WriteFile(settingsPath, raw, 0o444); err != nil {
		return errs.Newf(errs.CodeInternal, "写入 settings.json 失败: %v", err)
	}
	return nil
}
