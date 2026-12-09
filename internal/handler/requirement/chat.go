package requirement

import (
	"context"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/model"
)

type MessagesReq struct {
	ID int64 `json:"-"`
}

type MessagesRsp struct {
	Messages []*model.Message `json:"messages"`
}

type Messages struct {
	deps *handler.Deps
	req  *MessagesReq
	rsp  *MessagesRsp
}

func NewMessages(req *MessagesReq, rsp *MessagesRsp, deps *handler.Deps) *Messages {
	return &Messages{deps: deps, req: req, rsp: rsp}
}

func (h *Messages) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

func (h *Messages) Do(ctx context.Context) error {
	list, err := h.deps.Store.ListMessages(ctx, h.req.ID, constant.MessageListLimit)
	if err != nil {
		return err
	}
	h.rsp.Messages = list
	return nil
}

func (h *Messages) After(ctx context.Context) error {
	return nil
}

type SendMessageReq struct {
	ID      int64  `json:"-"`
	Content string `json:"content"`
}

type SendMessageRsp struct {
	Message *model.Message `json:"message"`
}

type SendMessage struct {
	deps *handler.Deps
	req  *SendMessageReq
	rsp  *SendMessageRsp
}

func NewSendMessage(req *SendMessageReq, rsp *SendMessageRsp, deps *handler.Deps) *SendMessage {
	return &SendMessage{deps: deps, req: req, rsp: rsp}
}

func (h *SendMessage) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	h.req.Content = strings.TrimSpace(h.req.Content)
	if h.req.Content == "" {
		return errs.New(errs.CodeInvalidParam, "消息不能为空")
	}
	return nil
}

func (h *SendMessage) Do(ctx context.Context) error {
	return h.deps.Engine.SendMessage(ctx, h.req.ID, h.req.Content)
}

func (h *SendMessage) After(ctx context.Context) error {
	return nil
}

type StopChatReq struct {
	ID int64 `json:"-"`
}

type StopChatRsp struct{}

type StopChat struct {
	deps *handler.Deps
	req  *StopChatReq
	rsp  *StopChatRsp
}

func NewStopChat(req *StopChatReq, rsp *StopChatRsp, deps *handler.Deps) *StopChat {
	return &StopChat{deps: deps, req: req, rsp: rsp}
}

func (h *StopChat) Before(ctx context.Context) error {
	if h.req.ID <= 0 {
		return errs.New(errs.CodeInvalidParam, "需求 ID 非法")
	}
	return nil
}

func (h *StopChat) Do(ctx context.Context) error {
	return h.deps.Engine.StopChat(ctx, h.req.ID)
}

func (h *StopChat) After(ctx context.Context) error {
	return nil
}
