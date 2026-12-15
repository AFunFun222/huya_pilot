package flow

import (
	"context"

	"take_it_easy/internal/prompt"
)

// promptOverride returns the saved template of a step; empty means use the built-in one.
func (e *Engine) promptOverride(ctx context.Context, stepNo int) (string, error) {
	return e.store.GetSetting(ctx, prompt.OverrideKey(stepNo))
}
