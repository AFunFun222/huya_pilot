package flow

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/model"
)

// GrillOption 是第五步问答中的一个选项。
type GrillOption struct {
	Key    string `json:"key"`
	Text   string `json:"text"`
	Detail string `json:"detail,omitempty"`
}

// GrillQuestion 是第五步问答中的一个问题。
type GrillQuestion struct {
	ID              string        `json:"id"`
	Title           string        `json:"title"`
	Question        string        `json:"question,omitempty"`
	Context         string        `json:"context,omitempty"`
	Options         []GrillOption `json:"options"`
	Multiple        bool          `json:"multiple"`
	AllowOther      *bool         `json:"allow_other,omitempty"`
	Recommended     string        `json:"recommended,omitempty"`
	RecommendReason string        `json:"recommend_reason,omitempty"`
}

// GrillRound 是一次追问的完整问题列表。
type GrillRound struct {
	Round     int             `json:"round"`
	Questions []GrillQuestion `json:"questions"`
}

var (
	grillJSONBlock = regexp.MustCompile("(?s)```json\\s*(.*?)```")
	devModeMarker  = regexp.MustCompile(`(?i)<!--\s*dev_mode\s*:\s*(tdd|sdd)\s*-->`)
)

// extractDevMode reads the machine-readable marker the agent appends when grilling is done.
func extractDevMode(text string) string {
	match := devModeMarker.FindStringSubmatch(text)
	if len(match) < 2 {
		return ""
	}
	return strings.ToLower(match[1])
}

func extractGrillRound(text string) *GrillRound {
	matches := grillJSONBlock.FindAllStringSubmatch(text, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		var round GrillRound
		if err := json.Unmarshal([]byte(strings.TrimSpace(matches[i][1])), &round); err != nil {
			continue
		}
		normalizeGrillRound(&round)
		if len(round.Questions) == 0 {
			continue
		}
		return &round
	}
	return nil
}

func stripGrillBlocks(text string) string {
	return strings.TrimSpace(grillJSONBlock.ReplaceAllString(text, ""))
}

func normalizeGrillRound(round *GrillRound) {
	questions := make([]GrillQuestion, 0, len(round.Questions))
	seen := make(map[string]bool, len(round.Questions))
	for i := range round.Questions {
		q := round.Questions[i]
		q.ID = strings.TrimSpace(q.ID)
		if q.ID == "" {
			q.ID = fmt.Sprintf("q%d", i+1)
		}
		if seen[q.ID] {
			q.ID = fmt.Sprintf("%s_%d", q.ID, i+1)
		}
		seen[q.ID] = true
		q.Title = strings.TrimSpace(q.Title)
		if q.Title == "" {
			q.Title = strings.TrimSpace(q.Question)
		}
		q.Question = ""
		q.Context = strings.TrimSpace(q.Context)
		options := make([]GrillOption, 0, len(q.Options))
		for j, opt := range q.Options {
			key := strings.TrimSpace(opt.Key)
			if key == "" {
				key = string(rune('A' + j))
			}
			text := strings.TrimSpace(opt.Text)
			if text == "" {
				continue
			}
			options = append(options, GrillOption{Key: key, Text: text, Detail: strings.TrimSpace(opt.Detail)})
		}
		q.Options = options
		q.Recommended = strings.TrimSpace(q.Recommended)
		q.RecommendReason = strings.TrimSpace(q.RecommendReason)
		q.Recommended = resolveOptionKey(q, q.Recommended)
		if q.Recommended == "" {
			q.RecommendReason = ""
		}
		if q.AllowOther == nil {
			allow := true
			q.AllowOther = &allow
		}
		if q.Title == "" || (len(q.Options) == 0 && !*q.AllowOther) {
			continue
		}
		questions = append(questions, q)
	}
	round.Questions = questions
}

func resolveOptionKey(q GrillQuestion, value string) string {
	if value == "" {
		return ""
	}
	for _, opt := range q.Options {
		if strings.EqualFold(opt.Key, value) {
			return opt.Key
		}
	}
	for _, opt := range q.Options {
		if strings.TrimSpace(opt.Text) == value {
			return opt.Key
		}
	}
	return ""
}

func (e *Engine) addGrillQuestions(ctx context.Context, reqID int64, round *GrillRound) {
	raw, err := json.Marshal(round)
	if err != nil {
		return
	}
	m := &model.Message{
		RequirementID: reqID,
		Role:          constant.RoleAssistant,
		Kind:          constant.MsgKindQuestions,
		Content:       string(raw),
		RelatedStep:   constant.StepGrill,
	}
	if err := e.store.AddMessage(ctx, m); err != nil {
		return
	}
	e.publishEvent(ctx, reqID, 0, constant.EventMessageNew, m)
}
