package main

import (
	"example.com/tinyagent/agent"
	"flag"
	"fmt"
	"os"
	"strings"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Decide func([]Message) (string, error)

func (d Decide) Chat(messages []Message) (string, error) {
	return d(messages)
}

// 模拟模型只用于验证执行流程。
func simulate(history []Message) (string, error) {
	switch history[len(history)-1].Content {
	case "设备 01 离线，找出最可能的原因。":
		return "gateway", nil
	case "网关正常，其他设备在线":
		return "battery", nil
	default:
		return "finish 电池电量耗尽", nil
	}
}

func run(model Model, cfg agent.Config) error {
	history := []Message{
		{"system", "每轮只回复一个动作。gateway 查询网关，battery 查询电池。查完两项后回复 finish 加空格和一句中文结论。不要解释过程。"},
		{"user", "设备 01 离线，找出最可能的原因。"},
	}
	tools := map[string]func() string{
		"gateway": func() string { return "网关正常，其他设备在线" },
		"battery": func() string { return "设备断联前电量为 0%" },
	}
	used := map[string]bool{}
	for step := 1; step <= cfg.MaxSteps; step++ {
		action, err := model.Chat(history)
		if err != nil {
			return err
		}
		if answer, ok := strings.CutPrefix(action, "finish "); ok && len(used) == len(tools) && strings.TrimSpace(answer) != "" {
			fmt.Printf("第 %d 步，诊断结果：%s\n", step, answer)
			return nil
		}
		observation := "动作无效，请选择尚未查询的 gateway 或 battery。两项都查完后用 finish 加空格和结论。"
		if tool, ok := tools[action]; ok && !used[action] {
			observation = tool()
			used[action] = true
		}
		fmt.Printf("第 %d 步，%s → %s\n", step, action, observation)
		history = append(history, Message{"assistant", action}, Message{"user", observation})
	}
	return fmt.Errorf("达到 %d 步上限，未得到有效结论", cfg.MaxSteps)
}

func main() {
	cfg := agent.DefaultConfig()
	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	model := flag.String("model", "", "LM Studio 中的模型标识，留空使用模拟模式")
	flag.Parse()
	var m Model

	if *model != "" {
		fmt.Println("本地模型模式，设备数据为模拟数据")
		m = localModel(*model)
	} else {
		fmt.Println("模拟模式，使用预设决策和模拟设备数据")
		m = MockModel{}
	}
	if err := run(m, cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
