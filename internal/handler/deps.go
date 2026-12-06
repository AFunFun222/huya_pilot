package handler

import (
	"take_it_easy/internal/config"
	"take_it_easy/internal/events"
	"take_it_easy/internal/flow"
	"take_it_easy/internal/store"
	"take_it_easy/internal/suggest"
)

type Deps struct {
	Store     *store.Store
	Engine    *flow.Engine
	Config    *config.Config
	Hub       *events.Hub
	Suggester *suggest.Suggester
}
