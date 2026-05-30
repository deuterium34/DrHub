package hub

import (
	"fmt"

	"xdx-drhub/config"
	"xdx-drhub/engine"
	"xdx-drhub/hubIO"

	arcanum "github.com/deuterium34/XdX-Arcanum"
)

type Hub struct {
	eng *engine.Engine
}

func NewHub(cfg config.Config) (*Hub, error) {
	listener, err := arcanum.NewArcanumListener(
		cfg.Arcanum.Addr,
		cfg.Arcanum.ServerName,
		arcanum.GenerateKey(cfg.Arcanum.Secret),
	)
	if err != nil {
		return nil, fmt.Errorf("arcanum.NewArcanumListener: %w", err)
	}

	io := hubIO.NewConsoleIO()

	engine := engine.NewEngine(listener, io, cfg)
	hub := &Hub{
		eng: engine,
	}

	return hub, nil
}

func (h *Hub) Start() {
	h.eng.Start()
}

func (h *Hub) Idle() {
	h.eng.Idle()
}
