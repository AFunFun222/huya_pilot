package flow

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mozillazg/go-pinyin"

	"take_it_easy/internal/claude"
	"take_it_easy/internal/constant"
	"take_it_easy/internal/id"
)

// GenerateSlug asks claude for an English branch suffix and falls back to pinyin.
func (e *Engine) GenerateSlug(ctx context.Context, name string) string {
	fallback := pinyinSlug(name)
	prompt := fmt.Sprintf("把下面的需求名称翻译成一个英文小写、单词之间用下划线分隔的分支名，最多 30 个字符。只输出结果本身：不要引号、不要解释、不要包含 feature/、fix/、zjx_。需求名称：%s", name)
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(constant.SlugGenTimeoutSec)*time.Second)
	defer cancel()
	res, err := e.runner.Run(runCtx, claude.Options{
		Prompt:  prompt,
		Timeout: time.Duration(constant.SlugGenTimeoutSec) * time.Second,
	}, nil)
	if err != nil || res == nil {
		return fallback
	}
	if s := sanitizeSlug(res.Text); s != "" {
		return s
	}
	return fallback
}

func pinyinSlug(name string) string {
	if !hasNonASCII(name) {
		return id.Slug(name)
	}
	parts := pinyin.LazyPinyin(name, pinyin.NewArgs())
	if s := sanitizeSlug(strings.Join(parts, "_")); s != "" {
		return s
	}
	return id.Slug(name)
}

func hasNonASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return true
		}
	}
	return false
}

func sanitizeSlug(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		if out := sanitizeLine(line); out != "" {
			return out
		}
	}
	return ""
}

func sanitizeLine(line string) string {
	line = strings.ToLower(strings.TrimSpace(line))
	var b strings.Builder
	lastSep := false
	for _, r := range line {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastSep = false
		case !lastSep && b.Len() > 0:
			b.WriteByte('_')
			lastSep = true
		}
	}
	out := strings.Trim(b.String(), "_")
	for _, prefix := range []string{"feature_", "feature-", "fix_", "fix-", "zjx_", "zjx-"} {
		out = strings.TrimPrefix(out, prefix)
	}
	if len(out) > constant.SlugMaxLen {
		out = strings.Trim(out[:constant.SlugMaxLen], "_")
	}
	return out
}
