package events

import (
	"sync"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/model"
)

type Hub struct {
	mu   sync.RWMutex
	subs map[int64]map[int64]chan model.StepEvent
	next int64
}

func New() *Hub {
	return &Hub{subs: make(map[int64]map[int64]chan model.StepEvent)}
}

// Subscribe registers a listener for one requirement and returns its id and channel.
func (h *Hub) Subscribe(reqID int64) (int64, <-chan model.StepEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.next++
	subID := h.next
	ch := make(chan model.StepEvent, constant.HubBufferSize)
	if _, ok := h.subs[reqID]; !ok {
		h.subs[reqID] = make(map[int64]chan model.StepEvent)
	}
	h.subs[reqID][subID] = ch
	return subID, ch
}

func (h *Hub) Unsubscribe(reqID, subID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if m, ok := h.subs[reqID]; ok {
		if ch, exists := m[subID]; exists {
			delete(m, subID)
			close(ch)
		}
		if len(m) == 0 {
			delete(h.subs, reqID)
		}
	}
}

// Publish fans an event out without blocking; slow clients replay from the DB.
func (h *Hub) Publish(ev model.StepEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.subs[ev.RequirementID] {
		select {
		case ch <- ev:
		default:
		}
	}
}
