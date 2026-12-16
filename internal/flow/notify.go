package flow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/model"
)

const (
	notifyTimeout        = 10 * time.Second
	notifySettingTimeout = 3 * time.Second
	notifyTimeLayout     = "2006-01-02 15:04:05"
)

// notifyStepDone pushes one step result to the configured WeCom webhook asynchronously.
func (e *Engine) notifyStepDone(req *model.Requirement, st *model.RequirementStep, finishedAt int64, status, detail string) {
	if finishedAt <= 0 {
		finishedAt = time.Now().Unix()
	}
	content := e.stepNotifyContent(req, st, finishedAt, status, detail)
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("步骤通知发送异常: %v", rec)
			}
		}()
		url := e.webhookURL()
		if url == "" {
			return
		}
		e.postWebhook(url, content)
	}()
}

// webhookURL prefers config.yaml/env, then the local settings entry.
func (e *Engine) webhookURL() string {
	if value := strings.TrimSpace(e.cfg.NotifyWebhook); value != "" {
		return value
	}
	ctx, cancel := context.WithTimeout(context.Background(), notifySettingTimeout)
	defer cancel()
	value, err := e.store.GetSetting(ctx, constant.SettingNotifyWebhook)
	if err != nil {
		log.Printf("读取通知配置失败: %v", err)
		return ""
	}
	return strings.TrimSpace(value)
}

func (e *Engine) stepNotifyContent(req *model.Requirement, st *model.RequirementStep, finishedAt int64, status, detail string) string {
	var b strings.Builder
	b.WriteString("**Huya_Pilot · 步骤" + status + "**\n")
	b.WriteString("> 需求：" + req.Name + "\n")
	b.WriteString("> 分支：" + req.BranchName + "\n")
	fmt.Fprintf(&b, "> 步骤：第 %d 步 · %s\n", st.StepNo, constant.StepTitle(st.StepNo))
	b.WriteString("> 状态：" + status + "\n")
	b.WriteString("> 耗时：" + formatStepDuration(st.StartedAt, finishedAt) + "\n")
	b.WriteString("> 完成时间：" + time.Unix(finishedAt, 0).Format(notifyTimeLayout) + "\n")
	if strings.TrimSpace(detail) != "" {
		b.WriteString("> 说明：" + detail + "\n")
	}
	return b.String()
}

func formatStepDuration(startedAt, finishedAt int64) string {
	if startedAt <= 0 || finishedAt < startedAt {
		return "—"
	}
	d := time.Duration(finishedAt-startedAt) * time.Second
	hours := int(d / time.Hour)
	minutes := int(d/time.Minute) % 60
	seconds := int(d/time.Second) % 60
	switch {
	case hours > 0:
		return fmt.Sprintf("%d 小时 %d 分", hours, minutes)
	case minutes > 0 && seconds > 0:
		return fmt.Sprintf("%d 分 %d 秒", minutes, seconds)
	case minutes > 0:
		return fmt.Sprintf("%d 分", minutes)
	default:
		return fmt.Sprintf("%d 秒", seconds)
	}
}

func (e *Engine) postWebhook(url, content string) {
	payload, err := json.Marshal(map[string]any{
		"msgtype":  "markdown",
		"markdown": map[string]string{"content": content},
	})
	if err != nil {
		log.Printf("步骤通知序列化失败: %v", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		log.Printf("步骤通知请求创建失败")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("步骤通知发送失败（网络错误）")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("步骤通知发送失败: HTTP %d", resp.StatusCode)
		return
	}
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		log.Printf("步骤通知响应解析失败: %v", err)
		return
	}
	if result.ErrCode != 0 {
		log.Printf("步骤通知被拒绝: errcode=%d errmsg=%s", result.ErrCode, result.ErrMsg)
	}
}
