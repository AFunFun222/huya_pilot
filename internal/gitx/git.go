package gitx

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/id"
)

type Client struct{}

func New() *Client {
	return &Client{}
}

func (c *Client) Run(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, errs.Newf(errs.CodeFailed, "git %s 失败: %s", strings.Join(args, " "), id.Short(text, 600))
	}
	return text, nil
}

func (c *Client) Clone(ctx context.Context, url, target string) error {
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return errs.Newf(errs.CodeInternal, "创建目录失败: %v", err)
	}
	_, err := c.Run(ctx, parent, "clone", url, target)
	return err
}

func (c *Client) Exists(target string) bool {
	info, err := os.Stat(filepath.Join(target, ".git"))
	return err == nil && info.IsDir()
}

func (c *Client) IsDirty(ctx context.Context, dir string) (bool, error) {
	out, err := c.Run(ctx, dir, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

func (c *Client) CurrentBranch(ctx context.Context, dir string) (string, error) {
	out, err := c.Run(ctx, dir, "rev-parse", "--abbrev-ref", "HEAD")
	return strings.TrimSpace(out), err
}

func (c *Client) BranchExists(ctx context.Context, dir, branch string) bool {
	_, err := c.Run(ctx, dir, "rev-parse", "--verify", "refs/heads/"+branch)
	return err == nil
}

func (c *Client) Checkout(ctx context.Context, dir, branch string) error {
	_, err := c.Run(ctx, dir, "checkout", branch)
	return err
}

func (c *Client) Pull(ctx context.Context, dir, remote, branch string) error {
	_, err := c.Run(ctx, dir, "pull", remote, branch)
	return err
}

func (c *Client) CreateBranch(ctx context.Context, dir, branch string) error {
	_, err := c.Run(ctx, dir, "checkout", "-b", branch)
	return err
}

func (c *Client) Head(ctx context.Context, dir string) (string, error) {
	out, err := c.Run(ctx, dir, "rev-parse", "HEAD")
	return strings.TrimSpace(out), err
}

func (c *Client) AddCommit(ctx context.Context, dir, message string) error {
	if _, err := c.Run(ctx, dir, "add", "-A"); err != nil {
		return err
	}
	_, err := c.Run(ctx, dir, "commit", "-m", message)
	return err
}

func (c *Client) Push(ctx context.Context, dir, branch string) error {
	_, err := c.Run(ctx, dir, "push", "origin", branch)
	return err
}

func (c *Client) Fetch(ctx context.Context, dir string) error {
	_, err := c.Run(ctx, dir, "fetch", "origin")
	return err
}

func (c *Client) CheckoutBranch(ctx context.Context, dir, branch string) error {
	if c.BranchExists(ctx, dir, branch) {
		if err := c.Checkout(ctx, dir, branch); err != nil {
			return err
		}
		return c.Pull(ctx, dir, "origin", branch)
	}
	if err := c.Fetch(ctx, dir); err != nil {
		return err
	}
	_, err := c.Run(ctx, dir, "checkout", "-b", branch, "origin/"+branch)
	return err
}

func (c *Client) Merge(ctx context.Context, dir, source, message string) error {
	_, err := c.Run(ctx, dir, "merge", "--no-ff", source, "-m", message)
	return err
}

// UnmergedFiles lists files with merge conflicts.
func (c *Client) UnmergedFiles(ctx context.Context, dir string) ([]string, error) {
	out, err := c.Run(ctx, dir, "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSpace(out), "\n"), nil
}

// HasConflictMarkers reports whether conflict markers remain in the worktree.
func (c *Client) HasConflictMarkers(ctx context.Context, dir string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "grep", "-n", "-E", "^(<<<<<<<|=======|>>>>>>>)", "--", ".")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return false, nil
		}
		return false, errs.Newf(errs.CodeFailed, "检查冲突标记失败: %s", id.Short(strings.TrimSpace(string(out)), 300))
	}
	return strings.TrimSpace(string(out)) != "", nil
}

// MergeCommitted reports whether the repository is no longer in a merge state.
func (c *Client) MergeCommitted(ctx context.Context, dir string) bool {
	_, err := c.Run(ctx, dir, "rev-parse", "-q", "--verify", "MERGE_HEAD")
	return err != nil
}

func (c *Client) DiffStat(ctx context.Context, dir, base string) (string, error) {
	return c.Run(ctx, dir, "diff", "--stat", base+"..HEAD")
}

// LsRemote checks whether a remote repository is reachable.
func (c *Client) LsRemote(ctx context.Context, url string) error {
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--heads", url)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_SSH_COMMAND=ssh -o BatchMode=yes -o ConnectTimeout=5",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return errs.Newf(errs.CodeFailed, "ls-remote 失败: %s", id.Short(strings.TrimSpace(string(out)), 200))
	}
	if strings.TrimSpace(string(out)) == "" {
		return errs.Newf(errs.CodeNotFound, "远程仓库为空或不存在")
	}
	return nil
}

// RemoteURL returns the origin URL of an existing clone.
func (c *Client) RemoteURL(ctx context.Context, dir string) (string, error) {
	out, err := c.Run(ctx, dir, "remote", "get-url", "origin")
	return strings.TrimSpace(out), err
}
