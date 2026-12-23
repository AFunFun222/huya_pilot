package flow

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"take_it_easy/internal/claude"
	"take_it_easy/internal/config"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/events"
	"take_it_easy/internal/gitx"
	"take_it_easy/internal/guard"
	"take_it_easy/internal/id"
	"take_it_easy/internal/model"
	"take_it_easy/internal/prompt"
	"take_it_easy/internal/store"
)

type Engine struct {
	cfg     *config.Config
	store   *store.Store
	runner  *claude.Runner
	git     *gitx.Client
	hub     *events.Hub
	sem     chan struct{}
	locks   sync.Map
	cancels sync.Map
	chats   sync.Map
}

func New(cfg *config.Config, st *store.Store, runner *claude.Runner, git *gitx.Client, hub *events.Hub) *Engine {
	return &Engine{
		cfg: cfg, store: st, runner: runner, git: git, hub: hub,
		sem: make(chan struct{}, cfg.Concurrency),
	}
}

func (e *Engine) lockFor(reqID int64) *sync.Mutex {
	v, _ := e.locks.LoadOrStore(reqID, &sync.Mutex{})
	return v.(*sync.Mutex)
}

// ChatActive reports whether a chat turn is currently running for the requirement.
func (e *Engine) ChatActive(reqID int64) bool {
	_, ok := e.chats.Load(reqID)
	return ok
}

func now() int64 {
	return time.Now().Unix()
}

func (e *Engine) Start(ctx context.Context, reqID int64) error {
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return errs.New(errs.CodeConflict, "流程正在执行中")
	}
	defer mu.Unlock()
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	switch req.Status {
	case constant.ReqStatusRunning:
		return errs.New(errs.CodeConflict, "流程正在执行中")
	case constant.ReqStatusWaitingHuman:
		return errs.New(errs.CodeConflict, "请先在对话中确认当前关卡")
	case constant.ReqStatusCompleted, constant.ReqStatusArchived, constant.ReqStatusAborted:
		return errs.New(errs.CodeConflict, "需求已结束，无法继续")
	}
	if err := e.store.EnsureSteps(ctx, reqID); err != nil {
		return err
	}
	if req.CurrentStep < constant.StepBranch {
		req.CurrentStep = constant.StepBranch
	}
	req.Status = constant.ReqStatusRunning
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return err
	}
	e.publishRequirement(ctx, reqID)
	go e.runLoop(context.Background(), reqID)
	return nil
}

func (e *Engine) runLoop(ctx context.Context, reqID int64) {
	mu := e.lockFor(reqID)
	mu.Lock()
	defer mu.Unlock()
	for {
		req, err := e.store.GetRequirement(ctx, reqID)
		if err != nil {
			return
		}
		if req.Status == constant.ReqStatusAborted || req.Status == constant.ReqStatusArchived || req.Status == constant.ReqStatusCompleted {
			return
		}
		no := req.CurrentStep
		if no < constant.StepBranch {
			no = constant.StepBranch
		}
		if no > constant.StepTotal {
			e.complete(ctx, req)
			return
		}
		st, err := e.store.GetStep(ctx, reqID, no)
		if err != nil {
			e.markReqFailed(ctx, reqID, no)
			return
		}
		switch st.Status {
		case constant.StepStatusWaitingHuman:
			e.setReqStatus(ctx, reqID, constant.ReqStatusWaitingHuman, no)
			return
		case constant.StepStatusRunning:
			return
		case constant.StepStatusSucceeded, constant.StepStatusSkipped:
			next := no + 1
			if next > constant.StepTotal {
				e.complete(ctx, req)
				return
			}
			e.setReqStatus(ctx, reqID, constant.ReqStatusRunning, next)
			continue
		}
		if paused, pauseErr := e.maybePauseForOral(ctx, req, st); pauseErr != nil {
			e.markReqFailed(ctx, reqID, no)
			return
		} else if paused {
			return
		}
		gate, err := e.executeStepLocked(ctx, req, st, false)
		if e.isStopped(ctx, reqID) {
			return
		}
		if err != nil {
			e.markReqFailed(ctx, reqID, no)
			return
		}
		if gate {
			e.setReqStatus(ctx, reqID, constant.ReqStatusWaitingHuman, no)
			return
		}
	}
}

func (e *Engine) RunStep(ctx context.Context, reqID int64, stepNo int, clean bool) error {
	if stepNo < constant.StepBranch || stepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return errs.New(errs.CodeConflict, "流程正在执行中，请先停止或等待完成")
	}
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		mu.Unlock()
		return err
	}
	if req.Status == constant.ReqStatusArchived || req.Status == constant.ReqStatusAborted || req.Status == constant.ReqStatusCompleted {
		mu.Unlock()
		return errs.New(errs.CodeConflict, "需求已结束，无法执行")
	}
	if err := e.store.EnsureSteps(ctx, reqID); err != nil {
		mu.Unlock()
		return err
	}
	if err := e.store.ResetStep(ctx, reqID, stepNo); err != nil {
		mu.Unlock()
		return err
	}
	if req.CurrentStep < constant.StepBranch {
		req.CurrentStep = stepNo
	}
	e.setReqStatus(ctx, reqID, constant.ReqStatusRunning, req.CurrentStep)
	mu.Unlock()
	go e.runSingle(context.Background(), reqID, stepNo, clean)
	return nil
}

func (e *Engine) runSingle(ctx context.Context, reqID int64, stepNo int, clean bool) {
	mu := e.lockFor(reqID)
	mu.Lock()
	defer mu.Unlock()
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return
	}
	if req.Status == constant.ReqStatusAborted || req.Status == constant.ReqStatusArchived {
		return
	}
	st, err := e.store.GetStep(ctx, reqID, stepNo)
	if err != nil {
		return
	}
	if paused, pauseErr := e.maybePauseForOral(ctx, req, st); pauseErr != nil {
		_ = e.store.UpdateRequirementStatus(ctx, reqID, constant.ReqStatusFailed)
		e.publishRequirement(ctx, reqID)
		return
	} else if paused {
		return
	}
	gate, err := e.executeStepLocked(ctx, req, st, clean)
	if e.isStopped(ctx, reqID) {
		return
	}
	if err != nil {
		_ = e.store.UpdateRequirementStatus(ctx, reqID, constant.ReqStatusFailed)
		e.publishRequirement(ctx, reqID)
		return
	}
	if gate {
		_ = e.store.UpdateRequirementStatus(ctx, reqID, constant.ReqStatusWaitingHuman)
		e.publishRequirement(ctx, reqID)
		return
	}
	e.setReqStatus(ctx, reqID, constant.ReqStatusRunning, req.CurrentStep)
}

func (e *Engine) Confirm(ctx context.Context, reqID int64, stepNo int, decision, comment string, services []string, skipSplit bool) error {
	if stepNo < constant.StepBranch || stepNo > constant.StepTotal {
		return errs.New(errs.CodeInvalidParam, "步骤号非法")
	}
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return errs.New(errs.CodeConflict, "流程正在执行中，请等待当前步骤结束")
	}
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		mu.Unlock()
		return err
	}
	st, err := e.store.GetStep(ctx, reqID, stepNo)
	if err != nil {
		mu.Unlock()
		return err
	}
	if st.Status != constant.StepStatusWaitingHuman {
		mu.Unlock()
		return errs.New(errs.CodeConflict, "该步骤当前不在等待确认状态")
	}
	advance := false
	switch decision {
	case constant.DecisionApprove:
		if stepNo == constant.StepDeliver {
			if err := e.executeDeliverActionsLocked(ctx, req, st, services); err != nil {
				st.ErrorMsg = errs.MessageOf(err)
				_ = e.store.UpdateStep(ctx, st)
				e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText, "执行交付动作失败："+errs.MessageOf(err), stepNo)
				mu.Unlock()
				return err
			}
		}
		if stepNo == constant.StepConfig {
			plan := normalizePlan(comment, req.MonitorPlan)
			req.MonitorPlan = plan
			req.MonitorPlanConfirmed = 1
		}
		if stepNo == constant.StepGrill {
			if mode := normalizeDevMode(comment); mode != "" {
				req.DevMode = mode
			}
			messages, err := e.store.ListMessages(ctx, reqID, constant.MessageListLimit)
			if err != nil {
				mu.Unlock()
				return err
			}
			if err := e.recordGrillConversation(req, messages); err != nil {
				mu.Unlock()
				return errs.Newf(errs.CodeInternal, "写入执行记录失败: %v", err)
			}
		}
		st.Status = constant.StepStatusSucceeded
		st.FinishedAt = now()
		if err := e.store.UpdateStep(ctx, st); err != nil {
			mu.Unlock()
			return err
		}
		next := stepNo + 1
		if stepNo == constant.StepRadius && skipSplit {
			if splitStep, err := e.store.GetStep(ctx, reqID, constant.StepSplit); err == nil {
				splitStep.Status = constant.StepStatusSkipped
				splitStep.FinishedAt = now()
				if err := e.store.UpdateStep(ctx, splitStep); err == nil {
					e.publishStepEvent(ctx, reqID, splitStep, constant.EventStepFinished, map[string]any{"step_no": splitStep.StepNo, "status": splitStep.Status})
					e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText, "已按你的选择跳过第 7 步「拆分需求文档」。", stepNo)
				}
			}
			next = constant.StepConfig
		}
		if next > constant.StepTotal {
			req.CurrentStep = constant.StepTotal
			req.Status = constant.ReqStatusCompleted
		} else {
			if stepNo >= req.CurrentStep {
				req.CurrentStep = next
			}
			req.Status = constant.ReqStatusRunning
		}
		if err := e.store.UpdateRequirement(ctx, req); err != nil {
			mu.Unlock()
			return err
		}
		e.publishStepEvent(ctx, reqID, st, constant.EventStepFinished, map[string]any{"step_no": stepNo, "status": st.Status})
		e.publishRequirement(ctx, reqID)
		advance = true
	case constant.DecisionRevise:
		if strings.TrimSpace(comment) != "" {
			e.addMessage(ctx, reqID, constant.RoleUser, constant.MsgKindText, comment, stepNo)
		}
	case constant.DecisionRedo:
		if err := e.store.ResetStep(ctx, reqID, stepNo); err != nil {
			mu.Unlock()
			return err
		}
		req.CurrentStep = stepNo
		req.Status = constant.ReqStatusRunning
		if err := e.store.UpdateRequirement(ctx, req); err != nil {
			mu.Unlock()
			return err
		}
		e.publishRequirement(ctx, reqID)
		advance = true
	default:
		mu.Unlock()
		return errs.Newf(errs.CodeInvalidParam, "未知的确认动作: %s", decision)
	}
	mu.Unlock()
	if advance {
		go e.runLoop(context.Background(), reqID)
	}
	return nil
}

func (e *Engine) Skip(ctx context.Context, reqID int64, stepNo int) error {
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return errs.New(errs.CodeConflict, "流程正在执行中，请等待当前步骤结束")
	}
	defer mu.Unlock()
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	if req.Status == constant.ReqStatusRunning {
		return errs.New(errs.CodeConflict, "流程正在执行中")
	}
	st, err := e.store.GetStep(ctx, reqID, stepNo)
	if err != nil {
		return err
	}
	st.Status = constant.StepStatusSkipped
	st.FinishedAt = now()
	if err := e.store.UpdateStep(ctx, st); err != nil {
		return err
	}
	e.notifyStepDone(req, st, st.FinishedAt, "已跳过", "")
	next := stepNo + 1
	if next > constant.StepTotal {
		e.complete(ctx, req)
		return nil
	}
	if stepNo >= req.CurrentStep {
		req.CurrentStep = next
	}
	req.Status = constant.ReqStatusRunning
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return err
	}
	e.publishRequirement(ctx, reqID)
	go e.runLoop(context.Background(), reqID)
	return nil
}

func (e *Engine) Cancel(ctx context.Context, reqID int64) error {
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	req.Status = constant.ReqStatusAborted
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return err
	}
	e.publishRequirement(ctx, reqID)
	return nil
}

// StopStep cancels the currently running step and leaves the requirement failed so it can be retried.
func (e *Engine) StopStep(ctx context.Context, reqID int64, stepNo int) error {
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	if req.CurrentStep != stepNo {
		return errs.New(errs.CodeConflict, "只能停止当前执行中的步骤")
	}
	st, err := e.store.GetStep(ctx, reqID, stepNo)
	if err != nil {
		return err
	}
	if st.Status != constant.StepStatusRunning {
		return errs.New(errs.CodeConflict, "该步骤当前不在执行中")
	}
	if v, ok := e.cancels.Load(reqID); ok {
		if cancel, ok := v.(context.CancelFunc); ok {
			cancel()
		}
	}
	waitCtx, cancel := context.WithTimeout(ctx, time.Duration(constant.StopWaitTimeoutSec)*time.Second)
	defer cancel()
	mu := e.lockFor(reqID)
	acquired := make(chan struct{})
	go func() {
		mu.Lock()
		mu.Unlock()
		close(acquired)
	}()
	select {
	case <-acquired:
	case <-waitCtx.Done():
		return errs.New(errs.CodeConflict, "等待步骤停止超时，请稍后重试")
	}
	if cur, err := e.store.GetStep(ctx, reqID, stepNo); err == nil && cur.Status == constant.StepStatusRunning {
		cur.Status = constant.StepStatusFailed
		cur.ErrorMsg = "已停止执行"
		cur.FinishedAt = now()
		_ = e.store.UpdateStep(ctx, cur)
	}
	if r, err := e.store.GetRequirement(ctx, reqID); err == nil && r.Status == constant.ReqStatusRunning {
		r.Status = constant.ReqStatusFailed
		_ = e.store.UpdateRequirement(ctx, r)
		e.publishRequirement(ctx, reqID)
	}
	return nil
}

// StopChat cancels the active chat or grilling turn without changing step state.
func (e *Engine) StopChat(ctx context.Context, reqID int64) error {
	if _, ok := e.chats.Load(reqID); !ok {
		return errs.New(errs.CodeConflict, "当前没有正在执行的对话")
	}
	if v, ok := e.cancels.Load(reqID); ok {
		if cancel, ok := v.(context.CancelFunc); ok {
			cancel()
		}
	}
	return nil
}

// Stop cancels any running step, marks the requirement aborted, and waits for the loop to exit.
func (e *Engine) Stop(ctx context.Context, reqID int64) error {
	if v, ok := e.cancels.Load(reqID); ok {
		if cancel, ok := v.(context.CancelFunc); ok {
			cancel()
		}
	}
	if err := e.store.UpdateRequirementStatus(ctx, reqID, constant.ReqStatusAborted); err != nil {
		return err
	}
	waitCtx, cancel := context.WithTimeout(ctx, time.Duration(constant.StopWaitTimeoutSec)*time.Second)
	defer cancel()
	mu := e.lockFor(reqID)
	acquired := make(chan struct{})
	go func() {
		mu.Lock()
		mu.Unlock()
		close(acquired)
	}()
	select {
	case <-acquired:
		return nil
	case <-waitCtx.Done():
		return errs.New(errs.CodeConflict, "等待流程停止超时，请稍后重试删除")
	}
}

// Rollback resets the target step and all later steps so the workflow can rerun from there.
func (e *Engine) Rollback(ctx context.Context, reqID int64, stepNo int) error {
	if stepNo < constant.StepBranch || stepNo > constant.StepTotal {
		return errs.Newf(errs.CodeInvalidParam, "步骤号必须在 %d-%d 之间", constant.StepBranch, constant.StepTotal)
	}
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return errs.New(errs.CodeConflict, "流程正在执行中，请等待当前步骤结束")
	}
	defer mu.Unlock()
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	if req.Status == constant.ReqStatusRunning {
		return errs.New(errs.CodeConflict, "流程正在执行中，请先终止后再回退")
	}
	if stepNo > req.CurrentStep {
		return errs.Newf(errs.CodeInvalidParam, "只能回退到第 %d 步或更早的步骤", req.CurrentStep)
	}
	if err := e.store.EnsureSteps(ctx, reqID); err != nil {
		return err
	}
	if err := e.store.ResetStepsFrom(ctx, reqID, stepNo); err != nil {
		return err
	}
	req.CurrentStep = stepNo
	req.Status = constant.ReqStatusDraft
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return err
	}
	e.publishRequirement(ctx, reqID)
	return nil
}

func (e *Engine) SendMessage(ctx context.Context, reqID int64, content string) error {
	content = strings.TrimSpace(content)
	if content == "" {
		return errs.New(errs.CodeInvalidParam, "消息不能为空")
	}
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return err
	}
	if err := e.addMessage(ctx, reqID, constant.RoleUser, constant.MsgKindText, content, req.CurrentStep); err != nil {
		return err
	}
	st, err := e.store.GetStep(ctx, reqID, constant.StepGrill)
	if err != nil {
		return err
	}
	if req.CurrentStep == constant.StepGrill && st.Status == constant.StepStatusWaitingHuman {
		go e.continueGrill(context.Background(), reqID, content)
		return nil
	}
	go e.runChat(context.Background(), reqID, content)
	return nil
}

func (e *Engine) executeStepLocked(ctx context.Context, req *model.Requirement, st *model.RequirementStep, clean bool) (bool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	e.cancels.Store(req.ID, cancel)
	defer e.cancels.Delete(req.ID)
	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return false, errs.New(errs.CodeFailed, "任务已取消")
	}
	st.Status = constant.StepStatusRunning
	st.Attempt++
	st.StartedAt = now()
	st.FinishedAt = 0
	st.ErrorMsg = ""
	if err := e.store.UpdateStep(ctx, st); err != nil {
		return false, err
	}
	e.publishStepEvent(ctx, req.ID, st, constant.EventStepStarted, map[string]any{"step_no": st.StepNo, "attempt": st.Attempt})
	var (
		gate bool
		err  error
	)
	switch st.StepNo {
	case constant.StepBranch:
		gate, err = e.runBranch(ctx, req, st)
	case constant.StepDeliver:
		gate, err = e.runDeliverPlan(ctx, req, st)
	default:
		gate, err = e.runClaudeStep(ctx, req, st, clean)
	}
	if err == nil && st.StepNo == constant.StepSplit {
		err = e.commitDocs(ctx, req, st)
	}
	if err != nil {
		msg := errs.MessageOf(err)
		if ctx.Err() != nil {
			msg = "已停止执行"
		}
		st.Status = constant.StepStatusFailed
		st.ErrorMsg = msg
		st.FinishedAt = now()
		_ = e.store.UpdateStep(ctx, st)
		e.addMessage(ctx, req.ID, constant.RoleAssistant, constant.MsgKindText,
			"步骤「"+constant.StepTitle(st.StepNo)+"」"+msg+"。", st.StepNo)
		e.publishStepEvent(ctx, req.ID, st, constant.EventStepFailed, map[string]any{"step_no": st.StepNo, "error": st.ErrorMsg})
		e.notifyStepDone(req, st, st.FinishedAt, "失败", st.ErrorMsg)
		return false, err
	}
	if gate {
		st.Status = constant.StepStatusWaitingHuman
	} else {
		st.Status = constant.StepStatusSucceeded
		st.FinishedAt = now()
	}
	if err := e.store.UpdateStep(ctx, st); err != nil {
		return false, err
	}
	e.scanWorkspace(ctx, req)
	if gate {
		e.addMessage(ctx, req.ID, constant.RoleAssistant, constant.MsgKindGate, gateMessage(st.StepNo), st.StepNo)
		e.publishStepEvent(ctx, req.ID, st, constant.EventStepGate, map[string]any{"step_no": st.StepNo, "title": constant.StepTitle(st.StepNo)})
		e.notifyStepDone(req, st, time.Now().Unix(), "等待确认", "")
		return true, nil
	}
	e.publishStepEvent(ctx, req.ID, st, constant.EventStepFinished, map[string]any{"step_no": st.StepNo, "status": st.Status})
	e.notifyStepDone(req, st, st.FinishedAt, "已完成", "")
	return false, nil
}

func (e *Engine) runClaudeStep(ctx context.Context, req *model.Requirement, st *model.RequirementStep, clean bool) (bool, error) {
	if err := guard.Install(req.WorkspacePath); err != nil {
		return false, err
	}
	sessionID, err := e.store.GetActiveSession(ctx, req.ID)
	if err != nil {
		return false, err
	}
	resume := sessionID != "" && !clean
	if clean || sessionID == "" {
		sessionID = id.UUID()
	}
	timeout := time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute
	if st.StepNo == constant.StepTest {
		timeout = time.Duration(e.cfg.TestTimeoutMinutes) * time.Minute
	}
	repos, _ := e.store.ListRepos(ctx, req.ID)
	svcNames := make([]string, 0, len(repos))
	for _, r := range repos {
		svcNames = append(svcNames, r.ServiceName)
	}
	docsDir := e.docsDir(ctx, req)
	if err := os.MkdirAll(docsDir, constant.DirPerm); err != nil {
		return false, errs.Newf(errs.CodeInternal, "创建文档目录失败: %v", err)
	}
	override, err := e.promptOverride(ctx, st.StepNo)
	if err != nil {
		return false, err
	}
	p := prompt.Build(st.StepNo, prompt.StepContext{
		RequirementName: req.Name,
		Description:     req.Description,
		Workspace:       req.WorkspacePath,
		DocsDir:         docsDir,
		Services:        svcNames,
		BranchName:      req.BranchName,
		DevMode:         req.DevMode,
		MonitorPlan:     req.MonitorPlan,
	}, override)
	p += e.knowledgeContext(ctx, req, strings.Join(svcNames, " "))
	res, err := e.runner.Run(ctx, claude.Options{
		Workspace: req.WorkspacePath,
		Prompt:    p,
		SessionID: sessionID,
		Resume:    resume,
		Settings:  filepath.Join(req.WorkspacePath, constant.ClaudeDirName, constant.SettingsFileName),
		Timeout:   timeout,
	}, func(ev claude.StreamEvent) {
		e.saveStreamEvent(ctx, req, st, ev)
	})
	if res != nil && res.SessionID != "" {
		sessionID = res.SessionID
	}
	if err != nil {
		if sessionID != "" {
			_ = e.store.SaveSession(ctx, req.ID, sessionID, "main")
		}
		return false, err
	}
	if res == nil {
		return false, errs.New(errs.CodeFailed, "claude 未返回结果")
	}
	if sessionID != "" {
		if err := e.store.SaveSession(ctx, req.ID, sessionID, "main"); err != nil {
			return false, err
		}
	}
	resText := res.Text
	if st.StepNo == constant.StepGrill {
		if round := extractGrillRound(res.Text); round != nil {
			e.addGrillQuestions(ctx, req.ID, round)
			resText = stripGrillBlocks(res.Text)
		}
	}
	switch st.StepNo {
	case constant.StepReqDoc, constant.StepRadius, constant.StepCode, constant.StepTest:
		if err := e.recordStepOutput(req, st.StepNo, resText); err != nil {
			return false, errs.Newf(errs.CodeInternal, "写入执行记录失败: %v", err)
		}
	}
	summary := id.Short(strings.TrimSpace(resText), constant.SummaryMaxRunes)
	output, _ := json.Marshal(map[string]string{"summary": summary})
	st.OutputJSON = string(output)
	if summary != "" {
		e.addMessage(ctx, req.ID, constant.RoleAssistant, constant.MsgKindResult, summary, st.StepNo)
	}
	return e.cfg.ConfirmEveryStep || constant.IsGateStep(st.StepNo), nil
}

func (e *Engine) continueGrill(ctx context.Context, reqID int64, userMessage string) {
	mu := e.lockFor(reqID)
	mu.Lock()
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
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		e.publishEvent(ctx, reqID, 0, constant.EventChatFailed, map[string]any{"error": "需求不存在"})
		return
	}
	if err := guard.Install(req.WorkspacePath); err != nil {
		e.publishEvent(ctx, reqID, 0, constant.EventChatFailed, map[string]any{"error": errs.MessageOf(err)})
		return
	}
	st, err := e.store.GetStep(ctx, reqID, constant.StepGrill)
	if err != nil || st.Status != constant.StepStatusWaitingHuman {
		e.publishEvent(ctx, reqID, 0, constant.EventChatFailed, map[string]any{"error": "当前不在问答等待状态"})
		return
	}
	e.chats.Store(reqID, true)
	e.publishEvent(ctx, reqID, 0, constant.EventChatStarted, map[string]any{"started_at": now(), "content": userMessage})
	st.Status = constant.StepStatusRunning
	_ = e.store.UpdateStep(ctx, st)
	e.publishStepEvent(ctx, reqID, st, constant.EventStepStarted, map[string]any{"step_no": st.StepNo, "mode": "chat"})
	sessionID, _ := e.store.GetActiveSession(ctx, reqID)
	resume := sessionID != ""
	if sessionID == "" {
		sessionID = id.UUID()
	}
	res, err := e.runner.Run(ctx, claude.Options{
		Workspace: req.WorkspacePath,
		Prompt:    prompt.ChatPrompt(userMessage) + e.knowledgeContext(ctx, req, userMessage),
		SessionID: sessionID,
		Resume:    resume,
		Settings:  filepath.Join(req.WorkspacePath, constant.ClaudeDirName, constant.SettingsFileName),
		Timeout:   time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute,
	}, func(ev claude.StreamEvent) {
		e.saveStreamEvent(ctx, req, st, ev)
		e.publishChatLog(ctx, reqID, ev)
	})
	if res != nil && res.SessionID != "" {
		sessionID = res.SessionID
		_ = e.store.SaveSession(ctx, reqID, sessionID, "main")
	}
	if err != nil {
		if ctx.Err() != nil {
			notifyCtx := context.Background()
			e.chats.Delete(reqID)
			e.publishEvent(notifyCtx, reqID, 0, constant.EventChatFailed, map[string]any{"error": "已停止"})
			st.Status = constant.StepStatusWaitingHuman
			_ = e.store.UpdateStep(notifyCtx, st)
			e.addMessage(notifyCtx, reqID, constant.RoleAssistant, constant.MsgKindText, "已停止回答。", st.StepNo)
			return
		}
		e.chats.Delete(reqID)
		e.publishEvent(ctx, reqID, 0, constant.EventChatFailed, map[string]any{"error": errs.MessageOf(err)})
		st.Status = constant.StepStatusWaitingHuman
		_ = e.store.UpdateStep(ctx, st)
		e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText, "继续问答失败："+errs.MessageOf(err), st.StepNo)
		return
	}
	advanced := false
	if res != nil && strings.TrimSpace(res.Text) != "" {
		round := extractGrillRound(res.Text)
		if round != nil {
			e.addGrillQuestions(ctx, reqID, round)
		}
		text := devModeMarker.ReplaceAllString(stripGrillBlocks(res.Text), "")
		if text != "" {
			e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText, text, st.StepNo)
		}
		if round == nil && !e.cfg.ConfirmEveryStep {
			if mode := extractDevMode(res.Text); mode != "" {
				if err := e.finishGrill(ctx, req, st, mode); err != nil {
					e.addMessage(ctx, reqID, constant.RoleAssistant, constant.MsgKindText, "自动进入下一步失败："+errs.MessageOf(err), st.StepNo)
				} else {
					advanced = true
				}
			}
		}
	}
	if advanced {
		e.chats.Delete(reqID)
		e.publishEvent(ctx, reqID, 0, constant.EventChatFinished, map[string]any{"ok": true})
		return
	}
	e.chats.Delete(reqID)
	e.publishEvent(ctx, reqID, 0, constant.EventChatFinished, map[string]any{"ok": true})
	st.Status = constant.StepStatusWaitingHuman
	_ = e.store.UpdateStep(ctx, st)
	e.setReqStatus(ctx, reqID, constant.ReqStatusWaitingHuman, constant.StepGrill)
}

// finishGrill marks the grilling step done with the recommended mode and starts the next step.
func (e *Engine) finishGrill(ctx context.Context, req *model.Requirement, st *model.RequirementStep, mode string) error {
	messages, err := e.store.ListMessages(ctx, req.ID, constant.MessageListLimit)
	if err != nil {
		return err
	}
	if err := e.recordGrillConversation(req, messages); err != nil {
		return errs.Newf(errs.CodeInternal, "写入执行记录失败: %v", err)
	}
	st.Status = constant.StepStatusSucceeded
	st.FinishedAt = now()
	if err := e.store.UpdateStep(ctx, st); err != nil {
		return err
	}
	req.DevMode = mode
	req.CurrentStep = constant.StepGrill + 1
	req.Status = constant.ReqStatusRunning
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return err
	}
	e.publishStepEvent(ctx, req.ID, st, constant.EventStepFinished, map[string]any{"step_no": st.StepNo, "status": st.Status, "dev_mode": mode})
	e.publishRequirement(ctx, req.ID)
	go e.runLoop(context.Background(), req.ID)
	return nil
}

func (e *Engine) saveStreamEvent(ctx context.Context, req *model.Requirement, st *model.RequirementStep, ev claude.StreamEvent) {
	payload := map[string]any{
		"step_no":     st.StepNo,
		"stream_type": ev.Type,
		"subtype":     ev.Subtype,
		"text":        id.Short(ev.Text, constant.EventLogLimit),
		"tool_name":   ev.ToolName,
		"tool_input":  ev.ToolInput,
		"is_error":    ev.IsError,
		"raw":         id.Short(ev.Raw, constant.EventLogLimit),
	}
	e.publishStepEvent(ctx, req.ID, st, constant.EventStepLog, payload)
}

func (e *Engine) addMessage(ctx context.Context, reqID int64, role, kind, content string, step int) error {
	if strings.TrimSpace(content) == "" {
		return nil
	}
	m := &model.Message{RequirementID: reqID, Role: role, Kind: kind, Content: content, RelatedStep: step}
	if err := e.store.AddMessage(ctx, m); err != nil {
		return err
	}
	e.publishEvent(ctx, reqID, 0, constant.EventMessageNew, m)
	return nil
}

func gateMessage(step int) string {
	switch step {
	case constant.StepBranch:
		return "分支已创建并记录基线 commit，请确认后进入需求整理。"
	case constant.StepReqDoc:
		return "需求描述已生成并写入执行记录，请确认后进入解析整理。"
	case constant.StepParse:
		return "多格式文件已解析整理，请检查 需求解析整理.md 是否完整。"
	case constant.StepAnalyze:
		return "需求分析报告已生成，请检查影响面与验收标准是否认可。"
	case constant.StepGrill:
		return "请回答 Agent 的追问。问答结束后，在确认框填写 tdd 或 sdd，再点击确认。"
	case constant.StepRadius:
		return "最小修改半径评审已生成，请确认方案是否可以进入编码。"
	case constant.StepSplit:
		return "拆分文档已生成，请检查「拆分」目录下的子文档，确认后进入配置。"
	case constant.StepConfig:
		return "SQL 与 Apollo 配置文档已生成，请确认；可在确认框填写监控方案 a（2 小时高频）或 b（24 小时递减，默认）。具体监控 Prompt 将在第 11 步按本分支实际接口生成。"
	case constant.StepCode:
		return "代码开发已完成，请检查各仓 diff 与编码说明，确认后进入测试。"
	case constant.StepTest:
		return "测试报告已生成，请检查失败项；可要求修复后重跑。"
	case constant.StepDeliver:
		return "发布草案与监控方案已生成。确认后将执行 commit、push 与测试分支合并；生产发布永不执行。"
	default:
		return "请确认是否继续下一步。"
	}
}

func normalizePlan(comment, fallback string) string {
	c := strings.ToLower(strings.TrimSpace(comment))
	if c == constant.MonitorPlanA || c == constant.MonitorPlanB {
		return c
	}
	if fallback == constant.MonitorPlanA || fallback == constant.MonitorPlanB {
		return fallback
	}
	return constant.DefaultMonitorPlan
}

func normalizeDevMode(comment string) string {
	c := strings.ToLower(strings.TrimSpace(comment))
	switch {
	case strings.Contains(c, "tdd"):
		return "tdd"
	case strings.Contains(c, "sdd"):
		return "sdd"
	default:
		return ""
	}
}

func (e *Engine) publishRequirement(ctx context.Context, reqID int64) {
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return
	}
	e.publishEvent(ctx, reqID, 0, constant.EventRequirementUp, req)
}

func (e *Engine) publishStepEvent(ctx context.Context, reqID int64, st *model.RequirementStep, typ string, payload any) {
	e.publishEvent(ctx, reqID, st.ID, typ, payload)
}

func (e *Engine) publishEvent(ctx context.Context, reqID, stepID int64, typ string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ev := &model.StepEvent{
		RequirementID: reqID,
		StepID:        stepID,
		Type:          typ,
		PayloadJSON:   string(raw),
		CreatedAt:     now(),
	}
	if err := e.store.AppendEvent(ctx, ev); err != nil {
		return
	}
	e.hub.Publish(*ev)
}

func (e *Engine) setReqStatus(ctx context.Context, reqID int64, status string, step int) {
	if err := e.store.UpdateRequirementStep(ctx, reqID, step, status); err != nil {
		return
	}
	e.publishRequirement(ctx, reqID)
}

func (e *Engine) markReqFailed(ctx context.Context, reqID int64, step int) {
	if err := e.store.UpdateRequirementStep(ctx, reqID, step, constant.ReqStatusFailed); err != nil {
		return
	}
	e.publishRequirement(ctx, reqID)
}

func (e *Engine) isStopped(ctx context.Context, reqID int64) bool {
	r, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return true
	}
	return r.Status == constant.ReqStatusAborted || r.Status == constant.ReqStatusArchived
}

func (e *Engine) complete(ctx context.Context, req *model.Requirement) {
	req.Status = constant.ReqStatusCompleted
	if err := e.store.UpdateRequirement(ctx, req); err != nil {
		return
	}
	e.addMessage(ctx, req.ID, constant.RoleAssistant, constant.MsgKindResult, fmt.Sprintf("全部 %d 步已完成。", constant.StepTotal), constant.StepTotal)
	e.publishRequirement(ctx, req.ID)
}

func (e *Engine) docsDir(ctx context.Context, req *model.Requirement) string {
	repos, err := e.store.ListRepos(ctx, req.ID)
	if err == nil && len(repos) > 0 {
		main := repos[0]
		local := main.LocalPath
		if local == "" {
			local = filepath.Join(req.WorkspacePath, main.ServiceName)
		}
		if info, statErr := os.Stat(local); statErr == nil && info.IsDir() {
			return filepath.Join(local, constant.DocsDirName, safeName(req.Name))
		}
	}
	return filepath.Join(req.WorkspacePath, constant.DocsDirName, safeName(req.Name))
}

func (e *Engine) workspace(req *model.Requirement) string {
	return req.WorkspacePath
}

func safeName(name string) string {
	n := strings.TrimSpace(name)
	n = strings.NewReplacer("/", "_", "\\", "_", "..", "_").Replace(n)
	if n == "" {
		return "requirement"
	}
	return n
}

func (e *Engine) ensureDirs(req *model.Requirement) error {
	dirs := []string{
		req.WorkspacePath,
		filepath.Join(req.WorkspacePath, constant.LogsDirName),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, constant.DirPerm); err != nil {
			return errs.Newf(errs.CodeInternal, "创建目录失败: %v", err)
		}
	}
	return nil
}
