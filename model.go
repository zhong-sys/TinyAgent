package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"example.com/tinyagent/agent"
)

type Model interface {
	Chat(messages []Message) (string, error)
}

type MockModel struct{}

func (m MockModel) Chat(messages []Message) (string, error) {
	return simulate(messages)
}

var _ Model = MockModel{}

type LMStudioModel struct {
	BaseURL     string
	ModelName   string
	Temperature float64
	MaxTokens   int
	Client      *http.Client
}

func NewLMStudioModel(cfg agent.Config) *LMStudioModel {
	return &LMStudioModel{
		BaseURL:     "http://127.0.0.1:1234/v1",
		ModelName:   cfg.Model,
		Temperature: cfg.Temperature,
		MaxTokens:   cfg.MaxTokens,
		Client: &http.Client{
			Timeout: 90 * time.Second,
		},
	}
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

type ChatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

var _ Model = (*LMStudioModel)(nil)

func (m *LMStudioModel) Chat(messages []Message) (string, error) {
	req := ChatRequest{
		Model:       m.ModelName,
		Messages:    messages,
		Temperature: m.Temperature,
		MaxTokens:   m.MaxTokens,
	}
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("编码模型请求失败：%w", err)
	}

	resp, err := m.Client.Post(m.BaseURL+"/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("请检查 LM Studio 本地服务：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LM Studio 返回 %s，请检查模型标识和服务设置", resp.Status)
	}

	var result ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析模型响应失败：%w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("模型未返回候选回复")
	}
	content := strings.TrimSpace(result.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("模型回复内容为空")
	}
	return content, nil
}
