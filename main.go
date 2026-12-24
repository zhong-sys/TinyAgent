package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"example.com/tinyagent/agent"
	"example.com/tinyagent/tool"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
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

func run(model Model, cfg agent.Config, checks []tool.Tool) error {
	var registry tool.Registry
	var descriptions []string
	for _, check := range checks {
		if err := registry.Register(check); err != nil {
			return err
		}
		descriptions = append(descriptions, check.Name()+"："+check.Description())
	}
	prompt := "你是设备诊断程序。每轮只输出一行。依次调用所有工具，顺序自选，每项一次。每次只输出一个工具名，禁止附加说明或标点。可用工具：" +
		strings.Join(descriptions, "；") + "。每次输出后等待结果。收到所有结果后才输出 finish 加空格和一句中文诊断。"
	history := []Message{
		{"system", prompt},
		{"user", "设备 01 离线，找出最可能的原因。"},
	}
	used := map[string]bool{}
	for step := 1; step <= cfg.MaxSteps; step++ {
		action, err := model.Chat(history)
		if err != nil {
			return err
		}
		if answer, ok := strings.CutPrefix(action, "finish "); ok && len(used) == len(checks) && strings.TrimSpace(answer) != "" {
			fmt.Printf("第 %d 步，诊断结果：%s\n", step, answer)
			return nil
		}
		var observation string
		switch {
		case len(used) == len(checks):
			observation = "所有查询已完成，请输出 finish 加空格和一句中文结论。"
		case used[action]:
			observation = "该工具已执行，请选择尚未查询的工具。"
		default:
			result, err := registry.Execute(action, nil)
			if err != nil {
				observation = err.Error() + "。请重新选择有效工具。"
			} else {
				observation = result
				used[action] = true
			}
		}
		fmt.Printf("第 %d 步，%s → %s\n", step, action, observation)
		history = append(history, Message{"assistant", action}, Message{"user", observation})
	}
	return fmt.Errorf("达到 %d 步上限，未得到有效结论", cfg.MaxSteps)
}

func main() {
	cfg := agent.DefaultConfig()
	model := flag.String("model", "", "LM Studio 中的模型标识，留空使用模拟模式")
	flag.Parse()
	if *model != "" {
		cfg.Model = *model
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var m Model

	if *model != "" {
		fmt.Println("本地模型模式，设备数据为模拟数据")
		m = NewLMStudioModel(cfg)
	} else {
		fmt.Println("模拟模式，使用预设决策和模拟设备数据")
		m = MockModel{}
	}
	checks := []tool.Tool{tool.Gateway{}, tool.Battery{}}
	if err := run(m, cfg, checks); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
