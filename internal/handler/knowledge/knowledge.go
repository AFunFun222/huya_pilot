package knowledge

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/model"
)

const (
	conventionNameMaxRunes    = 100
	conventionContentMaxRunes = 6000
)

// ListReq 查询知识库。
type ListReq struct{}

// ListRsp 返回全部技能与最近知识记录。
type ListRsp struct {
	Skills  []*model.KnowledgeSkill  `json:"skills"`
	Records []*model.KnowledgeRecord `json:"records"`
}

// List 列出知识库内容。
type List struct {
	deps *handler.Deps
	req  *ListReq
	rsp  *ListRsp
}

// NewList 创建知识库列表处理器。
func NewList(req *ListReq, rsp *ListRsp, deps *handler.Deps) *List {
	return &List{deps: deps, req: req, rsp: rsp}
}

// Before 无前置校验。
func (h *List) Before(ctx context.Context) error {
	return nil
}

// Do 读取技能和知识记录。
func (h *List) Do(ctx context.Context) error {
	skills, err := h.deps.Store.ListSkills(ctx)
	if err != nil {
		return err
	}
	records, err := h.deps.Store.ListKnowledgeRecords(ctx, 500)
	if err != nil {
		return err
	}
	h.rsp.Skills = skills
	h.rsp.Records = records
	return nil
}

// After 无后置处理。
func (h *List) After(ctx context.Context) error {
	return nil
}

// DistillReq 沉淀指定需求会话。
type DistillReq struct {
	RequirementID int64 `json:"-"`
}

// DistillRsp 返回本次沉淀的技能与记录。
type DistillRsp struct {
	Skills  []*model.KnowledgeSkill  `json:"skills"`
	Records []*model.KnowledgeRecord `json:"records"`
}

// Distill 把需求会话提炼为技能与 RAG 记录。
type Distill struct {
	deps *handler.Deps
	req  *DistillReq
	rsp  *DistillRsp
}

// NewDistill 创建会话沉淀处理器。
func NewDistill(req *DistillReq, rsp *DistillRsp, deps *handler.Deps) *Distill {
	return &Distill{deps: deps, req: req, rsp: rsp}
}

// Before 校验需求 ID。
func (h *Distill) Before(ctx context.Context) error {
	if h.req.RequirementID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

// Do 调用模型提炼并保存经验。
func (h *Distill) Do(ctx context.Context) error {
	result, err := h.deps.Engine.Distill(ctx, h.req.RequirementID)
	if err != nil {
		return err
	}
	h.rsp.Skills = result.Skills
	h.rsp.Records = result.Records
	return nil
}

// After 无后置处理。
func (h *Distill) After(ctx context.Context) error {
	return nil
}

// DeleteSkillReq 删除技能。
type DeleteSkillReq struct {
	ID int64 `json:"-"`
}

// DeleteSkillRsp 空响应。
type DeleteSkillRsp struct{}

// DeleteSkill 删除指定技能。
type DeleteSkill struct {
	deps *handler.Deps
	req  *DeleteSkillReq
	rsp  *DeleteSkillRsp
}

// NewDeleteSkill 创建技能删除处理器。
func NewDeleteSkill(req *DeleteSkillReq, rsp *DeleteSkillRsp, deps *handler.Deps) *DeleteSkill {
	return &DeleteSkill{deps: deps, req: req, rsp: rsp}
}

// Before 校验技能 ID。
func (h *DeleteSkill) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "技能 ID 非法")
	}
	return nil
}

// Do 删除技能。
func (h *DeleteSkill) Do(ctx context.Context) error {
	return h.deps.Store.DeleteSkill(ctx, h.req.ID)
}

// After 无后置处理。
func (h *DeleteSkill) After(ctx context.Context) error {
	return nil
}

// UpdateSkillReq 编辑技能。
type UpdateSkillReq struct {
	ID          int64    `json:"-"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	WhenToUse   string   `json:"when_to_use"`
	Content     string   `json:"content"`
	Tags        []string `json:"tags"`
}

// UpdateSkillRsp 空响应。
type UpdateSkillRsp struct{}

// UpdateSkill 保存技能编辑内容。
type UpdateSkill struct {
	deps *handler.Deps
	req  *UpdateSkillReq
	rsp  *UpdateSkillRsp
}

// NewUpdateSkill 创建技能编辑处理器。
func NewUpdateSkill(req *UpdateSkillReq, rsp *UpdateSkillRsp, deps *handler.Deps) *UpdateSkill {
	return &UpdateSkill{deps: deps, req: req, rsp: rsp}
}

// Before 校验必填项。
func (h *UpdateSkill) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "技能 ID 非法")
	}
	h.req.Name = strings.TrimSpace(h.req.Name)
	if h.req.Name == "" {
		return errs.New(errs.CodeInvalidParam, "技能名称不能为空")
	}
	h.req.Content = strings.TrimSpace(h.req.Content)
	if h.req.Content == "" {
		return errs.New(errs.CodeInvalidParam, "技能内容不能为空")
	}
	return nil
}

// Do 更新技能。
func (h *UpdateSkill) Do(ctx context.Context) error {
	tags, _ := json.Marshal(h.req.Tags)
	return h.deps.Store.UpdateSkill(ctx, &model.KnowledgeSkill{
		ID:          h.req.ID,
		Name:        h.req.Name,
		Description: strings.TrimSpace(h.req.Description),
		WhenToUse:   strings.TrimSpace(h.req.WhenToUse),
		Content:     h.req.Content,
		Tags:        string(tags),
	})
}

// After 无后置处理。
func (h *UpdateSkill) After(ctx context.Context) error {
	return nil
}

// UpdateRecordReq 编辑知识记录。
type UpdateRecordReq struct {
	ID      int64    `json:"-"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

// UpdateRecordRsp 空响应。
type UpdateRecordRsp struct{}

// UpdateRecord 保存知识记录编辑内容。
type UpdateRecord struct {
	deps *handler.Deps
	req  *UpdateRecordReq
	rsp  *UpdateRecordRsp
}

// NewUpdateRecord 创建知识记录编辑处理器。
func NewUpdateRecord(req *UpdateRecordReq, rsp *UpdateRecordRsp, deps *handler.Deps) *UpdateRecord {
	return &UpdateRecord{deps: deps, req: req, rsp: rsp}
}

// Before 校验必填项。
func (h *UpdateRecord) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "知识记录 ID 非法")
	}
	h.req.Content = strings.TrimSpace(h.req.Content)
	if h.req.Content == "" {
		return errs.New(errs.CodeInvalidParam, "知识记录内容不能为空")
	}
	return nil
}

// Do 更新知识记录。
func (h *UpdateRecord) Do(ctx context.Context) error {
	tags, _ := json.Marshal(h.req.Tags)
	return h.deps.Store.UpdateKnowledgeRecord(ctx, &model.KnowledgeRecord{
		ID:      h.req.ID,
		Content: h.req.Content,
		Tags:    string(tags),
	})
}

// After 无后置处理。
func (h *UpdateRecord) After(ctx context.Context) error {
	return nil
}

// OptimizeReq 让 Agent 优化选中的技能。
type OptimizeReq struct {
	SkillIDs    []int64 `json:"skill_ids"`
	Instruction string  `json:"instruction"`
}

// OptimizeRsp 返回优化后的技能与说明。
type OptimizeRsp struct {
	Skills  []*model.KnowledgeSkill `json:"skills"`
	Summary string                  `json:"summary"`
}

// Optimize 调用 Agent 重写指定技能。
type Optimize struct {
	deps *handler.Deps
	req  *OptimizeReq
	rsp  *OptimizeRsp
}

// NewOptimize 创建技能优化处理器。
func NewOptimize(req *OptimizeReq, rsp *OptimizeRsp, deps *handler.Deps) *Optimize {
	return &Optimize{deps: deps, req: req, rsp: rsp}
}

// Before 校验参数。
func (h *Optimize) Before(ctx context.Context) error {
	if len(h.req.SkillIDs) == 0 {
		return errs.New(errs.CodeInvalidParam, "请选择需要优化的 Skills")
	}
	h.req.Instruction = strings.TrimSpace(h.req.Instruction)
	if h.req.Instruction == "" {
		return errs.New(errs.CodeInvalidParam, "优化要求不能为空")
	}
	return nil
}

// Do 执行技能优化。
func (h *Optimize) Do(ctx context.Context) error {
	result, err := h.deps.Engine.OptimizeKnowledge(ctx, h.req.SkillIDs, h.req.Instruction)
	if err != nil {
		return err
	}
	h.rsp.Skills = result.Skills
	h.rsp.Summary = result.Summary
	return nil
}

// After 无后置处理。
func (h *Optimize) After(ctx context.Context) error {
	return nil
}

// DeleteRecordReq 删除知识记录。
type DeleteRecordReq struct {
	ID int64 `json:"-"`
}

// DeleteRecordRsp 空响应。
type DeleteRecordRsp struct{}

// DeleteRecord 删除指定知识记录。
type DeleteRecord struct {
	deps *handler.Deps
	req  *DeleteRecordReq
	rsp  *DeleteRecordRsp
}

// NewDeleteRecord 创建知识记录删除处理器。
func NewDeleteRecord(req *DeleteRecordReq, rsp *DeleteRecordRsp, deps *handler.Deps) *DeleteRecord {
	return &DeleteRecord{deps: deps, req: req, rsp: rsp}
}

// Before 校验记录 ID。
func (h *DeleteRecord) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "知识记录 ID 非法")
	}
	return nil
}

// Do 删除知识记录。
func (h *DeleteRecord) Do(ctx context.Context) error {
	return h.deps.Store.DeleteKnowledgeRecord(ctx, h.req.ID)
}

// After 无后置处理。
func (h *DeleteRecord) After(ctx context.Context) error {
	return nil
}

// CreateConventionReq 手动新增用户约定。
type CreateConventionReq struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	WhenToUse   string   `json:"when_to_use"`
	Content     string   `json:"content"`
	Tags        []string `json:"tags"`
}

// CreateConventionRsp 返回新建的约定。
type CreateConventionRsp struct {
	Skill *model.KnowledgeSkill `json:"skill"`
}

// CreateConvention 保存一条用户手动编写的约定。
type CreateConvention struct {
	deps *handler.Deps
	req  *CreateConventionReq
	rsp  *CreateConventionRsp
}

// NewCreateConvention 创建约定新增处理器。
func NewCreateConvention(req *CreateConventionReq, rsp *CreateConventionRsp, deps *handler.Deps) *CreateConvention {
	return &CreateConvention{deps: deps, req: req, rsp: rsp}
}

// Before 校验名称与内容。
func (h *CreateConvention) Before(ctx context.Context) error {
	h.req.Name = strings.TrimSpace(h.req.Name)
	h.req.Content = strings.TrimSpace(h.req.Content)
	if h.req.Name == "" {
		return errs.New(errs.CodeInvalidParam, "约定名称不能为空")
	}
	if utf8.RuneCountInString(h.req.Name) > conventionNameMaxRunes {
		return errs.Newf(errs.CodeInvalidParam, "约定名称不能超过 %d 个字符", conventionNameMaxRunes)
	}
	if h.req.Content == "" {
		return errs.New(errs.CodeInvalidParam, "约定内容不能为空")
	}
	if utf8.RuneCountInString(h.req.Content) > conventionContentMaxRunes {
		return errs.Newf(errs.CodeInvalidParam, "约定内容不能超过 %d 个字符", conventionContentMaxRunes)
	}
	return nil
}

// Do 写入约定技能。
func (h *CreateConvention) Do(ctx context.Context) error {
	tags, _ := json.Marshal(h.req.Tags)
	skill := &model.KnowledgeSkill{
		Name:        h.req.Name,
		Description: strings.TrimSpace(h.req.Description),
		WhenToUse:   strings.TrimSpace(h.req.WhenToUse),
		Content:     h.req.Content,
		Tags:        string(tags),
		Kind:        constant.KnowledgeKindConvention,
	}
	if err := h.deps.Store.CreateSkill(ctx, skill); err != nil {
		return err
	}
	h.rsp.Skill = skill
	return nil
}

// After 无后置处理。
func (h *CreateConvention) After(ctx context.Context) error {
	return nil
}

// DistillConventionReq 从需求会话提炼约定。
type DistillConventionReq struct {
	RequirementID int64 `json:"-"`
}

// DistillConventionRsp 返回提炼出的约定。
type DistillConventionRsp struct {
	Skill *model.KnowledgeSkill `json:"skill"`
}

// DistillConvention 把需求会话提炼为用户行为约定。
type DistillConvention struct {
	deps *handler.Deps
	req  *DistillConventionReq
	rsp  *DistillConventionRsp
}

// NewDistillConvention 创建约定提炼处理器。
func NewDistillConvention(req *DistillConventionReq, rsp *DistillConventionRsp, deps *handler.Deps) *DistillConvention {
	return &DistillConvention{deps: deps, req: req, rsp: rsp}
}

// Before 校验需求 ID。
func (h *DistillConvention) Before(ctx context.Context) error {
	if h.req.RequirementID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

// Do 调用模型提炼并保存约定。
func (h *DistillConvention) Do(ctx context.Context) error {
	skill, err := h.deps.Engine.DistillConvention(ctx, h.req.RequirementID)
	if err != nil {
		return err
	}
	h.rsp.Skill = skill
	return nil
}

// After 无后置处理。
func (h *DistillConvention) After(ctx context.Context) error {
	return nil
}
