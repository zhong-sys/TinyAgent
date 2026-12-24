package tool

// Tool 描述模型可调用的一个工具。
type Tool interface {
	Name() string
	Description() string
	Execute(args map[string]any) (string, error)
}
