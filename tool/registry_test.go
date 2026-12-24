package tool

import (
	"errors"
	"testing"
)

type probe struct{ Gateway }

var errOffline = errors.New("设备离线")

func (probe) Execute(args map[string]any) (string, error) {
	if args["device"] == "01" {
		return "在线", nil
	}
	return "", errOffline
}

func TestRegistry(t *testing.T) {
	var r Registry
	if err := r.Register(probe{}); err != nil {
		t.Fatal(err)
	}
	if r.Register(Gateway{}) == nil {
		t.Fatal("应拒绝同名工具")
	}
	if _, err := r.Execute("unknown", nil); err == nil {
		t.Fatal("应拒绝未知工具")
	}
	if _, err := r.Execute("gateway", nil); !errors.Is(err, errOffline) {
		t.Fatalf("未保留原始错误：%v", err)
	}
	result, err := r.Execute("gateway", map[string]any{"device": "01"})
	if err != nil || result != "在线" {
		t.Fatalf("参数传递失败：%q, %v", result, err)
	}
}
