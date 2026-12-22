package flow

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"take_it_easy/internal/claude"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/guard"
	"take_it_easy/internal/id"
	"take_it_easy/internal/prompt"
)

// runChat handles a user instruction sent outside the 12-step flow.
func (e *Engine) runChat(ctx context.Context, reqID int64, userMessage string) {
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return
	}
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		e.publishEvent(ctx, reqID, 0, constant.EventChatFailed, map[string]any{"error": "当前步骤正在执行中"})
		e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText,
			"当前步骤正在执行中，请等待完成后再发送指令。", req.CurrentStep)
		return
	}
	defer mu.Unlock()
	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	e.cancels.Store(reqID, cancel)
	defer e.cancels.Delete(reqID)
	e.chats.Store(reqID, true)
	e.publishEvent(ctx, reqID, 0, constant.EventChatStarted, map[string]any{"started_at": now(), "content": userMessage})
	if err := guard.Install(req.WorkspacePath); err != nil {
		msg := "初始化工作区失败：" + errs.MessageOf(err)
		e.chats.Delete(reqID)
		e.publishEvent(ctx, reqID, 0, constant.EventChatFailed, map[string]any{"error": msg})
		e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText, msg, req.CurrentStep)
		return
	}
	repos, _ := e.store.ListRepos(ctx, reqID)
	names := make([]string, 0, len(repos))
	for _, r := range repos {
		names = append(names, r.ServiceName)
	}
	sessionID, _ := e.store.GetActiveSession(ctx, reqID)
	resume := sessionID != ""
	if sessionID == "" {
		sessionID = id.UUID()
	}
	p := prompt.ActionPrompt(userMessage, req.Name, req.WorkspacePath, e.docsDir(ctx, req), req.BranchName, names)
	p += e.knowledgeContext(ctx, req, userMessage)
	res, err := e.runner.Run(ctx, claude.Options{
		Workspace: req.WorkspacePath,
		Prompt:    p,
		SessionID: sessionID,
		Resume:    resume,
		Settings:  filepath.Join(req.WorkspacePath, constant.ClaudeDirName, constant.SettingsFileName),
		Timeout:   time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute,
	}, func(ev claude.StreamEvent) {
		e.publishChatLog(ctx, reqID, ev)
	})
	if res != nil && res.SessionID != "" {
		_ = e.store.SaveSession(ctx, reqID, res.SessionID, "main")
	}
	if err != nil {
		if ctx.Err() != nil {
			notifyCtx := context.Background()
			e.chats.Delete(reqID)
			e.publishEvent(notifyCtx, reqID, 0, constant.EventChatFailed, map[string]any{"error": "已停止"})
			e.addMessage(notifyCtx, reqID, constant.RoleAssistant, constant.MsgKindText, "已停止执行。", req.CurrentStep)
			return
		}
		e.chats.Delete(reqID)
		e.publishEvent(ctx, reqID, 0, constant.EventChatFailed, map[string]any{"error": errs.MessageOf(err)})
		e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText,
			"执行失败："+errs.MessageOf(err), req.CurrentStep)
		return
	}
	if res != nil && strings.TrimSpace(res.Text) != "" {
		e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText, strings.TrimSpace(res.Text), req.CurrentStep)
	}
	e.chats.Delete(reqID)
	e.publishEvent(ctx, reqID, 0, constant.EventChatFinished, map[string]any{"ok": true})
}

func (e *Engine) publishChatLog(ctx context.Context, reqID int64, ev claude.StreamEvent) {
	e.publishEvent(ctx, reqID, 0, constant.EventChatLog, map[string]any{
		"stream_type": ev.Type,
		"subtype":     ev.Subtype,
		"text":        id.Short(ev.Text, constant.EventLogLimit),
		"tool_name":   ev.ToolName,
		"tool_input":  ev.ToolInput,
		"is_error":    ev.IsError,
	})
}
