package flow

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"take_it_easy/internal/claude"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/id"
	"take_it_easy/internal/model"
	"take_it_easy/internal/prompt"
)

const (
	distillSkillMaxRunes  = 6000
	distillRecordMaxRunes = 500
	knowledgeMaxRunes     = 7000
	knowledgeSkillLimit   = 3
	knowledgeRecordLimit  = 8

	knowledgeConventionLimit           = 20
	knowledgeConventionContentMaxRunes = 1500
	knowledgeConventionMaxRunes        = 8000
)

type distillSkill struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	WhenToUse   string     `json:"when_to_use"`
	Content     string     `json:"content"`
	Tags        stringList `json:"tags"`
}

type distillRecord struct {
	Content string     `json:"content"`
	Tags    stringList `json:"tags"`
}

type stringList []string

// UnmarshalJSON accepts either a string array or a comma separated string.
func (s *stringList) UnmarshalJSON(data []byte) error {
	var arr []string
	if err := json.Unmarshal(data, &arr); err == nil {
		*s = arr
		return nil
	}
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		parts := strings.FieldsFunc(str, func(r rune) bool {
			return r == ',' || r == '，' || r == '、'
		})
		*s = parts
		return nil
	}
	*s = nil
	return nil
}

type distillPayload struct {
	Skills  []distillSkill  `json:"skills"`
	Records []distillRecord `json:"records"`
}

type conventionPayload struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	WhenToUse   string     `json:"when_to_use"`
	Content     string     `json:"content"`
	Tags        stringList `json:"tags"`
}

// DistillResult is the reusable knowledge extracted from one session.
type DistillResult struct {
	Skills  []*model.KnowledgeSkill  `json:"skills"`
	Records []*model.KnowledgeRecord `json:"records"`
}

// Distill turns the requirement session into skills and knowledge records.
func (e *Engine) Distill(ctx context.Context, reqID int64) (*DistillResult, error) {
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return nil, errs.New(errs.CodeConflict, "当前有任务执行中，请稍后再试")
	}
	defer mu.Unlock()
	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return nil, errs.New(errs.CodeFailed, "任务已取消")
	}
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return nil, err
	}
	messages, err := e.store.ListMessages(ctx, reqID, constant.MessageListLimit)
	if err != nil {
		return nil, err
	}
	conversation := buildDistillConversation(messages)
	if conversation == "" {
		return nil, errs.New(errs.CodeInvalidParam, "会话内容为空，无法提炼")
	}
	p := prompt.DistillPrompt(req.Name, req.Description, conversation)
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(e.cfg.StepTimeoutMinutes)*time.Minute)
	defer cancel()
	res, err := e.runner.Run(runCtx, claude.Options{
		Workspace: req.WorkspacePath,
		Prompt:    p,
		SessionID: id.UUID(),
		Resume:    false,
		Settings:  filepath.Join(req.WorkspacePath, constant.ClaudeDirName, constant.SettingsFileName),
		Timeout:   time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute,
	}, nil)
	if err != nil {
		return nil, err
	}
	if res == nil || strings.TrimSpace(res.Text) == "" {
		return nil, errs.New(errs.CodeFailed, "模型未返回提炼结果")
	}
	payload, err := parseDistillPayload(res.Text)
	if err != nil {
		return nil, err
	}
	skills, records := normalizeDistilled(payload, reqID)
	if len(skills) == 0 {
		skills = append(skills, buildFallbackSkill(req, records))
	}
	skill := skills[0]
	skill.Name = fmt.Sprintf("%s（%s）", req.Name, req.Slug)
	skill.SourceRequirementID = reqID
	if err := e.store.ReplaceRequirementKnowledge(ctx, reqID, skill, records); err != nil {
		return nil, err
	}
	return &DistillResult{Skills: []*model.KnowledgeSkill{skill}, Records: records}, nil
}

// DistillConvention turns the requirement session into one user behavior convention.
func (e *Engine) DistillConvention(ctx context.Context, reqID int64) (*model.KnowledgeSkill, error) {
	mu := e.lockFor(reqID)
	if !mu.TryLock() {
		return nil, errs.New(errs.CodeConflict, "当前有任务执行中，请稍后再试")
	}
	defer mu.Unlock()
	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return nil, errs.New(errs.CodeFailed, "任务已取消")
	}
	req, err := e.store.GetRequirement(ctx, reqID)
	if err != nil {
		return nil, err
	}
	messages, err := e.store.ListMessages(ctx, reqID, constant.MessageListLimit)
	if err != nil {
		return nil, err
	}
	conversation := buildDistillConversation(messages)
	if conversation == "" {
		return nil, errs.New(errs.CodeInvalidParam, "会话内容为空，无法提炼约定")
	}
	p := prompt.DistillConventionPrompt(req.Name, req.Description, conversation)
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(e.cfg.StepTimeoutMinutes)*time.Minute)
	defer cancel()
	res, err := e.runner.Run(runCtx, claude.Options{
		Workspace: req.WorkspacePath,
		Prompt:    p,
		SessionID: id.UUID(),
		Resume:    false,
		Settings:  filepath.Join(req.WorkspacePath, constant.ClaudeDirName, constant.SettingsFileName),
		Timeout:   time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute,
	}, nil)
	if err != nil {
		return nil, err
	}
	if res == nil || strings.TrimSpace(res.Text) == "" {
		return nil, errs.New(errs.CodeFailed, "模型未返回约定提炼结果")
	}
	payload, err := parseConventionPayload(res.Text)
	if err != nil {
		return nil, err
	}
	content := strings.TrimSpace(payload.Content)
	if content == "" {
		return nil, errs.New(errs.CodeInvalidParam, "本次会话没有提炼出可沉淀的约定")
	}
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = fmt.Sprintf("%s（约定）", req.Name)
	}
	tags, _ := json.Marshal(normalizeTags([]string(payload.Tags)))
	skill := &model.KnowledgeSkill{
		Name:        name,
		Description: strings.TrimSpace(payload.Description),
		WhenToUse:   strings.TrimSpace(payload.WhenToUse),
		Content:     id.Short(content, distillSkillMaxRunes),
		Tags:        string(tags),
	}
	if err := e.store.ReplaceRequirementConvention(ctx, reqID, skill); err != nil {
		return nil, err
	}
	return skill, nil
}

// knowledgeContext retrieves user conventions and relevant skills, then renders them for a prompt.
func (e *Engine) knowledgeContext(ctx context.Context, req *model.Requirement, query string) string {
	skills, err := e.store.ListSkills(ctx)
	if err != nil {
		return ""
	}
	records, err := e.store.ListKnowledgeRecords(ctx, 500)
	if err != nil {
		records = nil
	}
	conventions := make([]*model.KnowledgeSkill, 0)
	taskSkills := make([]*model.KnowledgeSkill, 0, len(skills))
	for _, sk := range skills {
		if sk.Kind == constant.KnowledgeKindConvention {
			conventions = append(conventions, sk)
			continue
		}
		taskSkills = append(taskSkills, sk)
	}
	if len(taskSkills) == 0 && len(records) == 0 && len(conventions) == 0 {
		return ""
	}
	repos, _ := e.store.ListRepos(ctx, req.ID)
	services := make([]string, 0, len(repos))
	for _, r := range repos {
		services = append(services, r.ServiceName)
	}
	text := strings.ToLower(strings.Join([]string{query, req.Name, req.Description, strings.Join(services, " ")}, " "))

	type scoredSkill struct {
		skill *model.KnowledgeSkill
		score int
	}
	skillHits := make([]scoredSkill, 0)
	for _, sk := range taskSkills {
		score := tagsScore(sk.Tags, text)
		if sk.Name != "" && strings.Contains(text, strings.ToLower(sk.Name)) {
			score += 5
		}
		if score > 0 {
			skillHits = append(skillHits, scoredSkill{skill: sk, score: score})
		}
	}
	sort.SliceStable(skillHits, func(i, j int) bool {
		if skillHits[i].score == skillHits[j].score {
			return skillHits[i].skill.ID > skillHits[j].skill.ID
		}
		return skillHits[i].score > skillHits[j].score
	})

	type scoredRecord struct {
		record *model.KnowledgeRecord
		score  int
	}
	recordHits := make([]scoredRecord, 0)
	for _, r := range records {
		score := tagsScore(r.Tags, text)
		if score > 0 {
			recordHits = append(recordHits, scoredRecord{record: r, score: score})
		}
	}
	sort.SliceStable(recordHits, func(i, j int) bool {
		if recordHits[i].score == recordHits[j].score {
			return recordHits[i].record.ID > recordHits[j].record.ID
		}
		return recordHits[i].score > recordHits[j].score
	})

	if len(skillHits) == 0 && len(recordHits) == 0 && len(conventions) == 0 {
		return ""
	}
	var b strings.Builder
	if len(conventions) > 0 {
		b.WriteString("\n\n## 用户约定（所有步骤与对话必须遵守）\n")
		b.WriteString("以下规则来自用户对 Agent 行为的明确要求，优先级高于其他经验；与任务指令冲突时先向用户确认。\n")
		for i, sk := range conventions {
			if i >= knowledgeConventionLimit {
				break
			}
			b.WriteString("\n### ")
			b.WriteString(sk.Name)
			b.WriteString("\n")
			if sk.WhenToUse != "" {
				b.WriteString("适用场景：" + sk.WhenToUse + "\n")
			}
			b.WriteString(id.Short(sk.Content, knowledgeConventionContentMaxRunes))
			b.WriteString("\n")
		}
	}
	if len(skillHits) > 0 {
		b.WriteString("\n\n## 项目沉淀经验（来自历史会话，按相关性检索，供参考）\n")
	}
	for i, hit := range skillHits {
		if i >= knowledgeSkillLimit {
			break
		}
		sk := hit.skill
		b.WriteString("\n### ")
		b.WriteString(sk.Name)
		b.WriteString("\n")
		if sk.WhenToUse != "" {
			b.WriteString("适用场景：" + sk.WhenToUse + "\n")
		}
		b.WriteString(id.Short(sk.Content, 1500))
		b.WriteString("\n")
	}
	if len(recordHits) > 0 {
		b.WriteString("\n### 已知事实与约定\n")
		for i, hit := range recordHits {
			if i >= knowledgeRecordLimit {
				break
			}
			b.WriteString("- ")
			b.WriteString(id.Short(hit.record.Content, 300))
			b.WriteString("\n")
		}
	}
	return id.Short(b.String(), knowledgeMaxRunes+knowledgeConventionMaxRunes)
}

func tagsScore(tagsJSON, text string) int {
	var tags []string
	if err := json.Unmarshal([]byte(tagsJSON), &tags); err != nil {
		return 0
	}
	score := 0
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if len([]rune(tag)) < 2 {
			continue
		}
		if strings.Contains(text, tag) {
			score += 3
		}
	}
	return score
}

func buildDistillConversation(messages []*model.Message) string {
	var b strings.Builder
	total := 0
	for _, m := range messages {
		if m.Kind == constant.MsgKindQuestions {
			continue
		}
		text := strings.TrimSpace(m.Content)
		if text == "" {
			continue
		}
		role := "助手"
		if m.Role == constant.RoleUser {
			role = "用户"
		}
		line := role + "：" + id.Short(text, 1200) + "\n"
		if total+len(line) > 30000 {
			break
		}
		b.WriteString(line)
		total += len(line)
	}
	return strings.TrimSpace(b.String())
}

func parseDistillPayload(text string) (*distillPayload, error) {
	candidates := jsonCandidates(text)
	for i := len(candidates) - 1; i >= 0; i-- {
		var payload distillPayload
		if err := json.Unmarshal([]byte(candidates[i]), &payload); err != nil {
			continue
		}
		if len(payload.Skills) > 0 || len(payload.Records) > 0 {
			return &payload, nil
		}
	}
	return nil, errs.Newf(errs.CodeFailed, "未能从模型输出中解析出经验数据：%s", id.Short(strings.TrimSpace(text), 300))
}

func parseConventionPayload(text string) (*conventionPayload, error) {
	candidates := jsonCandidates(text)
	for i := len(candidates) - 1; i >= 0; i-- {
		var payload conventionPayload
		if err := json.Unmarshal([]byte(candidates[i]), &payload); err != nil {
			continue
		}
		if strings.TrimSpace(payload.Content) != "" {
			return &payload, nil
		}
	}
	return nil, errs.Newf(errs.CodeFailed, "未能从模型输出中解析出约定：%s", id.Short(strings.TrimSpace(text), 300))
}

// jsonCandidates extracts fenced json blocks and the outermost json object.
func jsonCandidates(text string) []string {
	candidates := make([]string, 0, 4)
	for _, match := range grillJSONBlock.FindAllStringSubmatch(text, -1) {
		candidates = append(candidates, strings.TrimSpace(match[1]))
	}
	if start := strings.Index(text, "{"); start >= 0 {
		if end := strings.LastIndex(text, "}"); end > start {
			candidates = append(candidates, strings.TrimSpace(text[start:end+1]))
		}
	}
	return candidates
}

func normalizeDistilled(payload *distillPayload, reqID int64) ([]*model.KnowledgeSkill, []*model.KnowledgeRecord) {
	seenSkill := make(map[string]bool)
	skills := make([]*model.KnowledgeSkill, 0, len(payload.Skills))
	for _, item := range payload.Skills {
		name := strings.TrimSpace(item.Name)
		if name == "" || seenSkill[name] {
			continue
		}
		seenSkill[name] = true
		tags, _ := json.Marshal(normalizeTags([]string(item.Tags)))
		skills = append(skills, &model.KnowledgeSkill{
			Name:                name,
			Description:         strings.TrimSpace(item.Description),
			WhenToUse:           strings.TrimSpace(item.WhenToUse),
			Content:             id.Short(strings.TrimSpace(item.Content), distillSkillMaxRunes),
			Tags:                string(tags),
			SourceRequirementID: reqID,
		})
		if len(skills) >= 1 {
			break
		}
	}
	seenRecord := make(map[string]bool)
	records := make([]*model.KnowledgeRecord, 0, len(payload.Records))
	for _, item := range payload.Records {
		content := strings.TrimSpace(item.Content)
		if content == "" || seenRecord[content] {
			continue
		}
		seenRecord[content] = true
		tags, _ := json.Marshal(normalizeTags([]string(item.Tags)))
		records = append(records, &model.KnowledgeRecord{
			Content:             id.Short(content, distillRecordMaxRunes),
			Tags:                string(tags),
			SourceRequirementID: reqID,
		})
		if len(records) >= 30 {
			break
		}
	}
	return skills, records
}

// OptimizeResult is the rewritten skill set plus the agent's summary.
type OptimizeResult struct {
	Skills  []*model.KnowledgeSkill `json:"skills"`
	Summary string                  `json:"summary"`
}

type optimizeSkill struct {
	ID          int64      `json:"id"`
	Description string     `json:"description"`
	WhenToUse   string     `json:"when_to_use"`
	Content     string     `json:"content"`
	Tags        stringList `json:"tags"`
}

type optimizePayload struct {
	Skills  []optimizeSkill `json:"skills"`
	Summary string          `json:"summary"`
}

// OptimizeKnowledge rewrites the selected skills according to the user's instruction.
func (e *Engine) OptimizeKnowledge(ctx context.Context, ids []int64, instruction string) (*OptimizeResult, error) {
	if len(ids) == 0 {
		return nil, errs.New(errs.CodeInvalidParam, "请选择需要优化的 Skills")
	}
	instruction = strings.TrimSpace(instruction)
	if instruction == "" {
		return nil, errs.New(errs.CodeInvalidParam, "优化要求不能为空")
	}
	skills, err := e.store.ListSkillsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(skills) == 0 {
		return nil, errs.New(errs.CodeNotFound, "所选 Skills 不存在")
	}
	type skillInput struct {
		ID          int64    `json:"id"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
		WhenToUse   string   `json:"when_to_use"`
		Content     string   `json:"content"`
		Tags        []string `json:"tags"`
	}
	inputs := make([]skillInput, 0, len(skills))
	for _, sk := range skills {
		var tags []string
		_ = json.Unmarshal([]byte(sk.Tags), &tags)
		inputs = append(inputs, skillInput{
			ID: sk.ID, Name: sk.Name, Description: sk.Description,
			WhenToUse: sk.WhenToUse, Content: sk.Content, Tags: tags,
		})
	}
	rawInputs, err := json.Marshal(inputs)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "序列化技能失败: %v", err)
	}
	p := prompt.OptimizeSkillPrompt(string(rawInputs), instruction)
	select {
	case e.sem <- struct{}{}:
		defer func() { <-e.sem }()
	case <-ctx.Done():
		return nil, errs.New(errs.CodeFailed, "任务已取消")
	}
	res, err := e.runner.Run(ctx, claude.Options{
		Prompt:    p,
		SessionID: id.UUID(),
		Resume:    false,
		Timeout:   time.Duration(e.cfg.StepTimeoutMinutes) * time.Minute,
	}, nil)
	if err != nil {
		return nil, err
	}
	if res == nil || strings.TrimSpace(res.Text) == "" {
		return nil, errs.New(errs.CodeFailed, "模型未返回优化结果")
	}
	payload, err := parseOptimizePayload(res.Text)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*model.KnowledgeSkill, len(skills))
	for _, sk := range skills {
		byID[sk.ID] = sk
	}
	updates := make([]*model.KnowledgeSkill, 0, len(payload.Skills))
	for _, item := range payload.Skills {
		existing, ok := byID[item.ID]
		if !ok {
			continue
		}
		tags, _ := json.Marshal(normalizeTags([]string(item.Tags)))
		existing.Description = strings.TrimSpace(item.Description)
		existing.WhenToUse = strings.TrimSpace(item.WhenToUse)
		existing.Content = id.Short(strings.TrimSpace(item.Content), distillSkillMaxRunes)
		existing.Tags = string(tags)
		updates = append(updates, existing)
	}
	if len(updates) == 0 {
		return nil, errs.New(errs.CodeFailed, "模型未返回有效的技能修改")
	}
	if err := e.store.UpdateSkillContents(ctx, updates); err != nil {
		return nil, err
	}
	return &OptimizeResult{Skills: updates, Summary: strings.TrimSpace(payload.Summary)}, nil
}

func parseOptimizePayload(text string) (*optimizePayload, error) {
	candidates := jsonCandidates(text)
	for i := len(candidates) - 1; i >= 0; i-- {
		var payload optimizePayload
		if err := json.Unmarshal([]byte(candidates[i]), &payload); err != nil {
			continue
		}
		if len(payload.Skills) > 0 {
			return &payload, nil
		}
	}
	return nil, errs.Newf(errs.CodeFailed, "未能从模型输出中解析出优化结果：%s", id.Short(strings.TrimSpace(text), 300))
}

func buildFallbackSkill(req *model.Requirement, records []*model.KnowledgeRecord) *model.KnowledgeSkill {
	var b strings.Builder
	for _, r := range records {
		b.WriteString("- ")
		b.WriteString(r.Content)
		b.WriteString("\n")
	}
	tags, _ := json.Marshal([]string{req.Slug})
	return &model.KnowledgeSkill{
		Name:        fmt.Sprintf("%s（%s）", req.Name, req.Slug),
		Description: "本次会话的经验总结",
		WhenToUse:   "处理同类需求或修改相同服务时",
		Content:     b.String(),
		Tags:        string(tags),
	}
}

func normalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, tag)
	}
	return out
}
