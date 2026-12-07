package claude

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"time"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/id"
)

type StreamEvent struct {
	Type      string
	Subtype   string
	Text      string
	ToolName  string
	ToolInput string
	SessionID string
	IsError   bool
	Raw       string
}

type Options struct {
	Workspace string
	Prompt    string
	SessionID string
	Resume    bool
	Settings  string
	Timeout   time.Duration
}

type Result struct {
	SessionID string
	Text      string
	ExitCode  int
	IsError   bool
	Duration  time.Duration
}

type Runner struct {
	Bin string
}

func New(bin string) *Runner {
	if strings.TrimSpace(bin) == "" {
		bin = "claude"
	}
	return &Runner{Bin: bin}
}

type rawLine struct {
	Type      string `json:"type"`
	Subtype   string `json:"subtype"`
	SessionID string `json:"session_id"`
	Result    string `json:"result"`
	IsError   bool   `json:"is_error"`
	Message   struct {
		Content []struct {
			Type    string          `json:"type"`
			Text    string          `json:"text"`
			Name    string          `json:"name"`
			Input   json.RawMessage `json:"input"`
			Content json.RawMessage `json:"content"`
		} `json:"content"`
	} `json:"message"`
}

func parseLine(line string) []StreamEvent {
	var raw rawLine
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return []StreamEvent{{Type: constant.EventRaw, Raw: line, Text: line}}
	}
	base := StreamEvent{Subtype: raw.Subtype, SessionID: raw.SessionID, Raw: line}
	switch raw.Type {
	case "system":
		base.Type = "system"
		return []StreamEvent{base}
	case "assistant":
		out := make([]StreamEvent, 0, len(raw.Message.Content))
		for _, block := range raw.Message.Content {
			ev := base
			switch block.Type {
			case "text":
				ev.Type = constant.EventAssistant
				ev.Text = block.Text
				if strings.TrimSpace(ev.Text) != "" {
					out = append(out, ev)
				}
			case "tool_use":
				ev.Type = constant.EventTool
				ev.ToolName = block.Name
				ev.ToolInput = id.Short(string(block.Input), constant.ToolInputMaxRunes)
				out = append(out, ev)
			}
		}
		if len(out) == 0 {
			base.Type = constant.EventAssistant
			out = append(out, base)
		}
		return out
	case "user":
		base.Type = "tool_result"
		rawContent, _ := json.Marshal(raw.Message.Content)
		base.Text = id.Short(string(rawContent), constant.ToolInputMaxRunes)
		return []StreamEvent{base}
	case "result":
		base.Type = constant.EventResult
		base.Text = raw.Result
		base.IsError = raw.IsError
		return []StreamEvent{base}
	default:
		base.Type = constant.EventRaw
		return []StreamEvent{base}
	}
}

// Run executes one claude turn and streams normalized events to emit.
func (r *Runner) Run(ctx context.Context, opts Options, emit func(StreamEvent)) (*Result, error) {
	if strings.TrimSpace(opts.Prompt) == "" {
		return nil, errs.New(errs.CodeInvalidParam, "prompt 不能为空")
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = time.Duration(constant.DefaultStepTimeoutMinutes) * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	args := []string{
		"-p", opts.Prompt,
		"--output-format", "stream-json",
		"--verbose",
		"--permission-mode", "bypassPermissions",
	}
	if opts.Workspace != "" {
		args = append(args, "--add-dir", opts.Workspace)
	}
	if opts.Settings != "" {
		args = append(args, "--settings", opts.Settings)
	}
	if opts.Resume && opts.SessionID != "" {
		args = append(args, "--resume", opts.SessionID)
	} else if !opts.Resume && opts.SessionID != "" {
		args = append(args, "--session-id", opts.SessionID)
	}
	cmd := exec.CommandContext(runCtx, r.Bin, args...)
	prepareProcess(cmd)
	cmd.Dir = opts.Workspace
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "创建 stdout 管道失败: %v", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return nil, errs.Newf(errs.CodeFailed, "启动 claude 失败: %v", err)
	}
	result := &Result{}
	var lastText strings.Builder
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		for _, ev := range parseLine(line) {
			if ev.SessionID != "" {
				result.SessionID = ev.SessionID
			}
			if ev.Type == constant.EventResult {
				result.Text = ev.Text
				result.IsError = ev.IsError || strings.HasPrefix(strings.ToLower(ev.Subtype), "error")
			}
			if ev.Type == constant.EventAssistant && strings.TrimSpace(ev.Text) != "" {
				lastText.Reset()
				lastText.WriteString(ev.Text)
			}
			if emit != nil {
				emit(ev)
			}
		}
	}
	scanErr := scanner.Err()
	waitErr := cmd.Wait()
	result.Duration = time.Since(start)
	if result.Text == "" {
		result.Text = lastText.String()
	}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return result, errs.Newf(errs.CodeFailed, "claude 执行超时（%s）", timeout)
	}
	if waitErr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		return result, errs.Newf(errs.CodeFailed, "claude 退出码 %d: %s", result.ExitCode, id.Short(msg, 600))
	}
	if scanErr != nil {
		return result, errs.Newf(errs.CodeFailed, "读取 claude 输出失败: %v", scanErr)
	}
	if result.IsError {
		return result, errs.Newf(errs.CodeFailed, "claude 返回错误: %s", id.Short(result.Text, 600))
	}
	return result, nil
}
