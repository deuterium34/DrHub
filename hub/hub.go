package hub

import (
	"fmt"

	"xdx-drhub/config"
	"xdx-drhub/engine"
	"xdx-drhub/hubIO"
)

type Hub struct {
	eng *engine.Engine
}

func NewHub(cfg config.Config) (*Hub, error) {
	io := hubIO.NewConsoleIO()

	engine, err := engine.NewEngine(io, cfg)
	if err != nil {
		return nil, fmt.Errorf("engine.NewEngine: %w", err)
	}

	hub := &Hub{
		eng: engine,
	}

	return hub, nil
}

func (h *Hub) Start() error {
	return h.eng.Start()
}

func (h *Hub) Idle() {
	h.eng.Idle()
}
