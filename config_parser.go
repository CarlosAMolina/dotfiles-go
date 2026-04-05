package main

import (
	"encoding/json"
	"os"
)

type ProgramConfig struct {
	Program     string `json:"program"`
	Description string `json:"description"`
	Run         bool   `json:"run"`
}

func LoadConfig(path string) ([]ProgramConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var configs []ProgramConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		return nil, err
	}
	return configs, nil
}
