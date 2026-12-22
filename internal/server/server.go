package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/util/gconv"

	"take_it_easy/internal/basics"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	cathandler "take_it_easy/internal/handler/catalog"
	khandler "take_it_easy/internal/handler/knowledge"
	phandler "take_it_easy/internal/handler/promptcfg"
	reqhandler "take_it_easy/internal/handler/requirement"
	sethandler "take_it_easy/internal/handler/setting"
	"take_it_easy/internal/model"
	"take_it_easy/internal/web"
)

type Server struct {
	deps *handler.Deps
	mux  *http.ServeMux
}

func New(deps *handler.Deps) *Server {
	s := &Server{deps: deps, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Routes() http.Handler {
	return recoverer(requestLogger(s.mux))
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /api/requirements", s.createRequirement)
	s.mux.HandleFunc("GET /api/requirements", s.listRequirements)
	s.mux.HandleFunc("GET /api/requirements/{id}", s.getRequirement)
	s.mux.HandleFunc("POST /api/requirements/{id}/start", s.startRequirement)
	s.mux.HandleFunc("POST /api/requirements/{id}/oral", s.submitOral)
	s.mux.HandleFunc("POST /api/requirements/{id}/cancel", s.cancelRequirement)
	s.mux.HandleFunc("POST /api/requirements/{id}/delete", s.deleteRequirement)
	s.mux.HandleFunc("POST /api/requirements/{id}/steps/{no}/run", s.runStep)
	s.mux.HandleFunc("POST /api/requirements/{id}/steps/{no}/confirm", s.confirmStep)
	s.mux.HandleFunc("POST /api/requirements/{id}/steps/{no}/skip", s.skipStep)
	s.mux.HandleFunc("POST /api/requirements/{id}/steps/{no}/rollback", s.rollbackStep)
	s.mux.HandleFunc("POST /api/requirements/{id}/steps/{no}/stop", s.stopStep)
	s.mux.HandleFunc("GET /api/requirements/{id}/steps/{no}/logs", s.stepLogs)
	s.mux.HandleFunc("GET /api/requirements/{id}/messages", s.listMessages)
	s.mux.HandleFunc("POST /api/requirements/{id}/messages", s.sendMessage)
	s.mux.HandleFunc("POST /api/requirements/{id}/chat/stop", s.stopChat)
	s.mux.HandleFunc("POST /api/requirements/{id}/services/suggest", s.suggestServices)
	s.mux.HandleFunc("POST /api/requirements/{id}/services/clone", s.cloneServices)
	s.mux.HandleFunc("GET /api/requirements/{id}/artifacts", s.listArtifacts)
	s.mux.HandleFunc("GET /api/requirements/{id}/document", s.readDocument)
	s.mux.HandleFunc("GET /api/requirements/{id}/record", s.readRecord)
	s.mux.HandleFunc("POST /api/requirements/{id}/reveal", s.revealRequirement)
	s.mux.HandleFunc("POST /api/requirements/{id}/open-ide", s.openIDE)
	s.mux.HandleFunc("POST /api/requirements/{id}/monitor/regenerate", s.regenerateMonitor)
	s.mux.HandleFunc("GET /api/requirements/{id}/events", s.handleEvents)
	s.mux.HandleFunc("GET /api/settings", s.getSettings)
	s.mux.HandleFunc("PATCH /api/settings", s.updateSettings)
	s.mux.HandleFunc("GET /api/prompts", s.getPrompts)
	s.mux.HandleFunc("PUT /api/prompts/{step}", s.updatePrompt)
	s.mux.HandleFunc("DELETE /api/prompts/{step}", s.resetPrompt)
	s.mux.HandleFunc("GET /api/services", s.listServices)
	s.mux.HandleFunc("GET /api/knowledge", s.listKnowledge)
	s.mux.HandleFunc("POST /api/knowledge/optimize", s.optimizeKnowledge)
	s.mux.HandleFunc("POST /api/knowledge/conventions", s.createConvention)
	s.mux.HandleFunc("DELETE /api/knowledge/skills/{id}", s.deleteKnowledgeSkill)
	s.mux.HandleFunc("PUT /api/knowledge/skills/{id}", s.updateKnowledgeSkill)
	s.mux.HandleFunc("DELETE /api/knowledge/records/{id}", s.deleteKnowledgeRecord)
	s.mux.HandleFunc("PUT /api/knowledge/records/{id}", s.updateKnowledgeRecord)
	s.mux.HandleFunc("POST /api/requirements/{id}/knowledge/distill", s.distillKnowledge)
	s.mux.HandleFunc("POST /api/requirements/{id}/knowledge/conventions/distill", s.distillConvention)
	s.mux.Handle("/", web.Handler())
}

func pathID(r *http.Request) int64 {
	return gconv.Int64(r.PathValue("id"))
}

func pathStep(r *http.Request) int {
	return gconv.Int(r.PathValue("no"))
}

func (s *Server) createRequirement(w http.ResponseWriter, r *http.Request) {
	var req reqhandler.CreateReq
	if err := handler.Bind(r, &req); err != nil {
		handler.WriteError(w, err)
		return
	}
	rsp := &reqhandler.CreateRsp{}
	h := reqhandler.NewCreate(&req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) listRequirements(w http.ResponseWriter, r *http.Request) {
	group := r.URL.Query().Get("group")
	if group == "" {
		group = "all"
	}
	req := &reqhandler.ListReq{Group: group}
	rsp := &reqhandler.ListRsp{}
	h := reqhandler.NewList(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) getRequirement(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.GetReq{ID: pathID(r)}
	rsp := &reqhandler.GetRsp{}
	h := reqhandler.NewGet(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) startRequirement(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.StartReq{ID: pathID(r)}
	rsp := &reqhandler.StartRsp{}
	h := reqhandler.NewStart(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) submitOral(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
		Skip    bool   `json:"skip"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &reqhandler.OralReq{ID: pathID(r), Content: body.Content, Skip: body.Skip}
	rsp := &reqhandler.OralRsp{}
	h := reqhandler.NewOral(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) cancelRequirement(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.CancelReq{ID: pathID(r)}
	rsp := &reqhandler.CancelRsp{}
	h := reqhandler.NewCancel(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) deleteRequirement(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ConfirmName string `json:"confirm_name"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &reqhandler.DeleteReq{ID: pathID(r), ConfirmName: body.ConfirmName}
	rsp := &reqhandler.DeleteRsp{}
	h := reqhandler.NewDelete(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) runStep(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CleanContext bool `json:"clean_context"`
	}
	if r.ContentLength > 0 {
		if err := handler.Bind(r, &body); err != nil {
			handler.WriteError(w, err)
			return
		}
	}
	req := &reqhandler.RunStepReq{ID: pathID(r), StepNo: pathStep(r), CleanContext: body.CleanContext}
	rsp := &reqhandler.RunStepRsp{}
	h := reqhandler.NewRunStep(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) confirmStep(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Decision  string   `json:"decision"`
		Comment   string   `json:"comment"`
		Services  []string `json:"services"`
		SkipSplit bool     `json:"skip_split"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &reqhandler.ConfirmReq{ID: pathID(r), StepNo: pathStep(r), Decision: body.Decision,
		Comment: body.Comment, Services: body.Services, SkipSplit: body.SkipSplit}
	rsp := &reqhandler.ConfirmRsp{}
	h := reqhandler.NewConfirm(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) skipStep(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.SkipReq{ID: pathID(r), StepNo: pathStep(r)}
	rsp := &reqhandler.SkipRsp{}
	h := reqhandler.NewSkip(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) rollbackStep(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.RollbackReq{ID: pathID(r), StepNo: pathStep(r)}
	rsp := &reqhandler.RollbackRsp{}
	h := reqhandler.NewRollback(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) stopStep(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.StopStepReq{ID: pathID(r), StepNo: pathStep(r)}
	rsp := &reqhandler.StopStepRsp{}
	h := reqhandler.NewStopStep(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) stepLogs(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.StepLogsReq{
		ID:     pathID(r),
		StepNo: pathStep(r),
		Limit:  gconv.Int(r.URL.Query().Get("limit")),
	}
	rsp := &reqhandler.StepLogsRsp{}
	h := reqhandler.NewStepLogs(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.MessagesReq{ID: pathID(r)}
	rsp := &reqhandler.MessagesRsp{}
	h := reqhandler.NewMessages(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &reqhandler.SendMessageReq{ID: pathID(r), Content: body.Content}
	rsp := &reqhandler.SendMessageRsp{}
	h := reqhandler.NewSendMessage(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) stopChat(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.StopChatReq{ID: pathID(r)}
	rsp := &reqhandler.StopChatRsp{}
	h := reqhandler.NewStopChat(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) suggestServices(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.SuggestReq{ID: pathID(r)}
	rsp := &reqhandler.SuggestRsp{}
	h := reqhandler.NewSuggest(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) cloneServices(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Services []reqhandler.ServiceItem `json:"services"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &reqhandler.CloneReq{ID: pathID(r), Services: body.Services}
	rsp := &reqhandler.CloneRsp{}
	h := reqhandler.NewClone(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) listArtifacts(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.ArtifactsReq{ID: pathID(r)}
	rsp := &reqhandler.ArtifactsRsp{}
	h := reqhandler.NewArtifacts(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) readDocument(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.DocumentReq{ID: pathID(r), Path: r.URL.Query().Get("path")}
	rsp := &reqhandler.DocumentRsp{}
	h := reqhandler.NewDocument(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) readRecord(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.RecordReq{ID: pathID(r)}
	rsp := &reqhandler.RecordRsp{}
	h := reqhandler.NewRecord(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) revealRequirement(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.RevealReq{ID: pathID(r)}
	rsp := &reqhandler.RevealRsp{}
	h := reqhandler.NewReveal(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) openIDE(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.OpenIDEReq{ID: pathID(r)}
	rsp := &reqhandler.OpenIDERsp{}
	h := reqhandler.NewOpenIDE(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) regenerateMonitor(w http.ResponseWriter, r *http.Request) {
	req := &reqhandler.MonitorReq{ID: pathID(r)}
	rsp := &reqhandler.MonitorRsp{}
	h := reqhandler.NewMonitor(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) listServices(w http.ResponseWriter, r *http.Request) {
	req := &cathandler.ListReq{}
	rsp := &cathandler.ListRsp{}
	h := cathandler.NewList(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) listKnowledge(w http.ResponseWriter, r *http.Request) {
	req := &khandler.ListReq{}
	rsp := &khandler.ListRsp{}
	h := khandler.NewList(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) optimizeKnowledge(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SkillIDs    []int64 `json:"skill_ids"`
		Instruction string  `json:"instruction"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &khandler.OptimizeReq{SkillIDs: body.SkillIDs, Instruction: body.Instruction}
	rsp := &khandler.OptimizeRsp{}
	h := khandler.NewOptimize(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) distillKnowledge(w http.ResponseWriter, r *http.Request) {
	req := &khandler.DistillReq{RequirementID: pathID(r)}
	rsp := &khandler.DistillRsp{}
	h := khandler.NewDistill(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) createConvention(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		WhenToUse   string   `json:"when_to_use"`
		Content     string   `json:"content"`
		Tags        []string `json:"tags"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &khandler.CreateConventionReq{Name: body.Name, Description: body.Description,
		WhenToUse: body.WhenToUse, Content: body.Content, Tags: body.Tags}
	rsp := &khandler.CreateConventionRsp{}
	h := khandler.NewCreateConvention(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) distillConvention(w http.ResponseWriter, r *http.Request) {
	req := &khandler.DistillConventionReq{RequirementID: pathID(r)}
	rsp := &khandler.DistillConventionRsp{}
	h := khandler.NewDistillConvention(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) deleteKnowledgeSkill(w http.ResponseWriter, r *http.Request) {
	req := &khandler.DeleteSkillReq{ID: pathID(r)}
	rsp := &khandler.DeleteSkillRsp{}
	h := khandler.NewDeleteSkill(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) deleteKnowledgeRecord(w http.ResponseWriter, r *http.Request) {
	req := &khandler.DeleteRecordReq{ID: pathID(r)}
	rsp := &khandler.DeleteRecordRsp{}
	h := khandler.NewDeleteRecord(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) updateKnowledgeSkill(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		WhenToUse   string   `json:"when_to_use"`
		Content     string   `json:"content"`
		Tags        []string `json:"tags"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &khandler.UpdateSkillReq{
		ID: pathID(r), Name: body.Name, Description: body.Description,
		WhenToUse: body.WhenToUse, Content: body.Content, Tags: body.Tags,
	}
	rsp := &khandler.UpdateSkillRsp{}
	h := khandler.NewUpdateSkill(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) updateKnowledgeRecord(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string   `json:"content"`
		Tags    []string `json:"tags"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &khandler.UpdateRecordReq{ID: pathID(r), Content: body.Content, Tags: body.Tags}
	rsp := &khandler.UpdateRecordRsp{}
	h := khandler.NewUpdateRecord(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	req := &sethandler.GetReq{}
	rsp := &sethandler.GetRsp{}
	h := sethandler.NewGet(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) updateSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &sethandler.UpdateReq{Key: body.Key, Value: body.Value}
	rsp := &sethandler.UpdateRsp{}
	h := sethandler.NewUpdate(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) getPrompts(w http.ResponseWriter, r *http.Request) {
	req := &phandler.GetReq{}
	rsp := &phandler.GetRsp{}
	h := phandler.NewGet(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) updatePrompt(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Template string `json:"template"`
	}
	if err := handler.Bind(r, &body); err != nil {
		handler.WriteError(w, err)
		return
	}
	req := &phandler.UpdateReq{StepNo: gconv.Int(r.PathValue("step")), Template: body.Template}
	rsp := &phandler.UpdateRsp{}
	h := phandler.NewUpdate(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) resetPrompt(w http.ResponseWriter, r *http.Request) {
	req := &phandler.ResetReq{StepNo: gconv.Int(r.PathValue("step"))}
	rsp := &phandler.ResetRsp{}
	h := phandler.NewReset(req, rsp, s.deps)
	if err := basics.HandlerRequest(r.Context(), h); err != nil {
		handler.WriteError(w, err)
		return
	}
	handler.WriteOK(w, rsp)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if id <= 0 {
		handler.WriteError(w, errs.New(errs.CodeInvalidParam, "需求 ID 非法"))
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		handler.WriteError(w, errs.New(errs.CodeInternal, "当前连接不支持流式输出"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	lastID := gconv.Int64(r.Header.Get("Last-Event-ID"))
	if lastID == 0 {
		lastID = gconv.Int64(r.URL.Query().Get("last_id"))
	}
	subID, ch := s.deps.Hub.Subscribe(id)
	defer s.deps.Hub.Unsubscribe(id, subID)
	lastID = s.replayEvents(r.Context(), w, id, lastID)
	flusher.Flush()
	ticker := time.NewTicker(constant.SseHeartbeatSeconds * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, open := <-ch:
			if !open {
				return
			}
			if ev.ID <= lastID {
				continue
			}
			writeSSE(w, &ev)
			lastID = ev.ID
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) replayEvents(ctx context.Context, w http.ResponseWriter, reqID, lastID int64) int64 {
	if lastID == 0 {
		events, err := s.deps.Store.ListRecentEvents(ctx, reqID, constant.SseRecentLimit)
		if err != nil {
			return lastID
		}
		for _, ev := range events {
			writeSSE(w, ev)
			lastID = ev.ID
		}
		return lastID
	}
	for {
		events, err := s.deps.Store.ListEventsAfter(ctx, reqID, lastID, constant.SseReplayLimit)
		if err != nil || len(events) == 0 {
			return lastID
		}
		for _, ev := range events {
			if ev.ID <= lastID {
				continue
			}
			writeSSE(w, ev)
			lastID = ev.ID
		}
		if len(events) < constant.SseReplayLimit {
			return lastID
		}
	}
}

func writeSSE(w http.ResponseWriter, ev *model.StepEvent) {
	payload := json.RawMessage(ev.PayloadJSON)
	if len(payload) == 0 || !json.Valid(payload) {
		payload = json.RawMessage("{}")
	}
	msg := map[string]any{
		"id":             ev.ID,
		"type":           ev.Type,
		"requirement_id": ev.RequirementID,
		"step_id":        ev.StepID,
		"seq":            ev.Seq,
		"payload":        payload,
		"created_at":     ev.CreatedAt,
	}
	raw, err := json.Marshal(msg)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "id: %d\ndata: %s\n\n", ev.ID, raw)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, sw.status, time.Since(start))
		}
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				handler.WriteError(w, errs.New(errs.CodeInternal, "服务内部错误"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
