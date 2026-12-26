package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Strategy    string         `json:"strategy"`
	IntervalMs  int            `json:"interval_ms"`
	InitialWord string         `json:"initial_word"`
	InitialPeer int            `json:"initial_peer"`
	Peers       map[int]string `json:"peers"`
	Edges       [][2]int       `json:"edges"`
}

func ParseConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var config Config

	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	return &config, nil
}
