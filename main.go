package main

import (
	"fmt"
	"xdx-drhub/config"
	"xdx-drhub/hub"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Errorf("config.LoadConfig: %w", err))
	}

	hub, err := hub.NewHub(*cfg)
	if err != nil {
		panic(err)
	}

	hub.Start()
	hub.Idle()
}
