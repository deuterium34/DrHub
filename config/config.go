package config

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

const (
	HubVersion = "v0.0.0"
)

type Config struct {
	Engine  EngineConfig  `toml:"Engine"`
	Arcanum ArcanumConfig `toml:"Arcanum"`
}

type EngineConfig struct {
	AutoSelect bool `toml:"auto_select"`
	AutoKill   bool `toml:"auto_kill"`
}

type ArcanumConfig struct {
	Addr       string `toml:"addr"`
	ServerName string `toml:"server_name"`
	Secret     string `toml:"secret"`
}

func LoadConfig() (*Config, error) {
	var cfg Config

	if _, err := toml.DecodeFile("config.toml", &cfg); err != nil {
		return nil, fmt.Errorf("toml.DecodeFile: %w", err)
	}

	return &cfg, nil
}
