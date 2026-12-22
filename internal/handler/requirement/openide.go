package requirement

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
)

const (
	goLandAppName    = "GoLand"
	goLandCLI        = "goland"
	ideLaunchTimeout = 30 * time.Second
)

// OpenIDEReq 用 IDE 打开本次需求的工作区目录。
type OpenIDEReq struct {
	ID int64 `json:"-"`
}

// OpenIDERsp 返回实际打开的目录与命中的命令。
type OpenIDERsp struct {
	Path    string `json:"path"`
	Command string `json:"command"`
}

// OpenIDE 调起本机 GoLand 打开需求工作区。
type OpenIDE struct {
	deps *handler.Deps
	req  *OpenIDEReq
	rsp  *OpenIDERsp
}

// NewOpenIDE 创建打开 IDE 的处理器。
func NewOpenIDE(req *OpenIDEReq, rsp *OpenIDERsp, deps *handler.Deps) *OpenIDE {
	return &OpenIDE{deps: deps, req: req, rsp: rsp}
}

// Before 校验需求 ID。
func (h *OpenIDE) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

// Do 确认工作区存在后调起 IDE。
func (h *OpenIDE) Do(ctx context.Context) error {
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	dir := strings.TrimSpace(r.WorkspacePath)
	if dir == "" {
		return errs.New(errs.CodeInvalidParam, "工作区目录为空，请先开始流程")
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return errs.Newf(errs.CodeFailed, "工作区目录不存在: %s", dir)
	}
	used, err := openInIDE(ctx, h.deps.Config.IDECommand, dir)
	if err != nil {
		return err
	}
	h.rsp.Path = dir
	h.rsp.Command = used
	return nil
}

// After 无后置处理。
func (h *OpenIDE) After(ctx context.Context) error {
	return nil
}

func openInIDE(ctx context.Context, ideCommand, dir string) (string, error) {
	if cmd := strings.TrimSpace(ideCommand); cmd != "" {
		if err := runOpenCommand(ctx, cmd, dir); err != nil {
			return cmd, err
		}
		return cmd, nil
	}
	candidates := []string{goLandCLI}
	if runtime.GOOS == "darwin" {
		candidates = []string{"open -a " + goLandAppName, goLandCLI}
	}
	var failures []string
	for _, candidate := range candidates {
		if err := runOpenCommand(ctx, candidate, dir); err != nil {
			failures = append(failures, errs.MessageOf(err))
			continue
		}
		return candidate, nil
	}
	return "", errs.Newf(errs.CodeFailed, "打开 GoLand 失败：%s", strings.Join(failures, "；"))
}

func runOpenCommand(ctx context.Context, raw, dir string) error {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return errs.New(errs.CodeInvalidParam, "IDE 启动命令为空")
	}
	args := append(append([]string{}, fields[1:]...), dir)
	ctx, cancel := context.WithTimeout(ctx, ideLaunchTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, fields[0], args...).CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return errs.Newf(errs.CodeFailed, "打开 GoLand 失败: %v: %s", err, msg)
		}
		return errs.Newf(errs.CodeFailed, "打开 GoLand 失败: %v", err)
	}
	return nil
}
