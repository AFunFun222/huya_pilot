package basics

import "context"

type Handler interface {
	Before(ctx context.Context) error
	Do(ctx context.Context) error
	After(ctx context.Context) error
}

// HandlerRequest runs the Before-Do-After chain in order.
// After always executes once Do has been entered.
func HandlerRequest(ctx context.Context, h Handler) error {
	if err := h.Before(ctx); err != nil {
		return err
	}
	if err := h.Do(ctx); err != nil {
		_ = h.After(ctx)
		return err
	}
	return h.After(ctx)
}
