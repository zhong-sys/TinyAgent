package agent

import (
	"fmt"
	"strings"
)

type Config struct {
	Name         string
	Model        string
	MaxSteps     int
	Temperature  float64
	MaxTokens    int
	SystemPrompt string
}

func DefaultConfig() Config {
	return Config{
		Name:         "TinyAgent",
		Model:        "Qwen3-4B",
		MaxSteps:     5,
		Temperature:  0.7,
		MaxTokens:    2048,
		SystemPrompt: "你是一个智能助手",
	}
}

func (c Config) Validate() error {
	if c.MaxSteps <= 0 {
		return fmt.Errorf("MaxSteps 必须大于 0")
	}

	if c.MaxTokens <= 0 {
		return fmt.Errorf("MaxTokens 必须大于 0")
	}

	if c.Temperature < 0 || c.Temperature > 2 {
		return fmt.Errorf("Temperature 必须在 0 到 2 之间")
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("Agent 名称不能为空")
	}
	if strings.TrimSpace(c.Model) == "" {
		return fmt.Errorf("模型名称不能为空")
	}

	return nil
}
