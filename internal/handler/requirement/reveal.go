package requirement

import (
	"context"
	"os/exec"
	"runtime"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/flow"
	"take_it_easy/internal/handler"
)

const (
	openCmdDarwin  = "open"
	openCmdWindows = "explorer.exe"
	openCmdLinux   = "xdg-open"
)

// RevealReq 打开主服务下的需求目录。
type RevealReq struct {
	ID int64 `json:"-"`
}

// RevealRsp 返回实际打开的需求目录。
type RevealRsp struct {
	Path string `json:"path"`
}

// Reveal 在系统文件管理器中打开主服务下的需求目录。
type Reveal struct {
	deps *handler.Deps
	req  *RevealReq
	rsp  *RevealRsp
}

// NewReveal 创建打开需求目录的处理器。
func NewReveal(req *RevealReq, rsp *RevealRsp, deps *handler.Deps) *Reveal {
	return &Reveal{deps: deps, req: req, rsp: rsp}
}

// Before 校验需求 ID。
func (h *Reveal) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

// Do 确保目录存在并在文件管理器中打开。
func (h *Reveal) Do(ctx context.Context) error {
	r, err := h.deps.Store.GetRequirement(ctx, h.req.ID)
	if err != nil {
		return err
	}
	repos, err := h.deps.Store.ListRepos(ctx, h.req.ID)
	if err != nil {
		return err
	}
	dir, _, err := flow.EnsureMainDocsDir(r, repos)
	if err != nil {
		return err
	}
	if err := openInFileManager(dir); err != nil {
		return err
	}
	h.rsp.Path = dir
	return nil
}

// After 无后置处理。
func (h *Reveal) After(ctx context.Context) error {
	return nil
}

func openInFileManager(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command(openCmdDarwin, path)
	case "windows":
		cmd = exec.Command(openCmdWindows, path)
	default:
		cmd = exec.Command(openCmdLinux, path)
	}
	if err := cmd.Start(); err != nil {
		return errs.Newf(errs.CodeFailed, "打开目录失败: %v", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
