package tool

// Gateway 和 Battery 使用模拟数据，供设备离线诊断使用。
type Gateway struct{}

func (Gateway) Name() string        { return "gateway" }
func (Gateway) Description() string { return "查询网关状态" }
func (Gateway) Execute(args map[string]any) (string, error) {
	return "网关正常，其他设备在线", nil
}

type Battery struct{}

func (Battery) Name() string        { return "battery" }
func (Battery) Description() string { return "查询设备电量" }
func (Battery) Execute(args map[string]any) (string, error) {
	return "设备断联前电量为 0%", nil
}
