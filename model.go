package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Model interface {
	Chat(messages []Message) (string, error)
}

func localModel(model string) Decide {
	client := &http.Client{Timeout: 90 * time.Second}
	return func(history []Message) (string, error) {
		body, err := json.Marshal(map[string]any{
			"model": model, "messages": history, "temperature": 0, "max_tokens": 96,
		})
		if err != nil {
			return "", err
		}
		resp, err := client.Post("http://127.0.0.1:1234/v1/chat/completions", "application/json", bytes.NewReader(body))
		if err != nil {
			return "", fmt.Errorf("请检查 LM Studio 本地服务：%w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("LM Studio 返回 %s，请检查模型标识和服务设置", resp.Status)
		}
		var result struct {
			Choices []struct{ Message Message }
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return "", err
		}
		if len(result.Choices) == 0 {
			return "", fmt.Errorf("模型未返回候选回复")
		}
		return strings.TrimSpace(result.Choices[0].Message.Content), nil
	}
}

type MockModel struct{}

func (m MockModel) Chat(messages []Message) (string, error) {
	return simulate(messages)
}

var _ Model = MockModel{}
