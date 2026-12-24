package tool

import (
	"fmt"
	"strings"
)

// Registry 在启动时注册工具，执行任务时按名称查找。
type Registry struct {
	tools map[string]Tool
}

func (r *Registry) Register(t Tool) error {
	if t == nil {
		return fmt.Errorf("工具不能为空")
	}
	name := t.Name()
	if name == "" || strings.ContainsAny(name, " \t\n\r") || name == "finish" {
		return fmt.Errorf("无效的工具名 %q", name)
	}
	if r.tools == nil {
		r.tools = make(map[string]Tool)
	}
	if _, ok := r.tools[name]; ok {
		return fmt.Errorf("工具 %q 已注册", name)
	}
	r.tools[name] = t
	return nil
}

func (r *Registry) Execute(name string, args map[string]any) (string, error) {
	t, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("未知工具 %q", name)
	}
	result, err := t.Execute(args)
	if err != nil {
		return "", fmt.Errorf("工具 %s 执行失败：%w", name, err)
	}
	return result, nil
}
