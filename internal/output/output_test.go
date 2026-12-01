package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderJSON(t *testing.T) {
	var buf bytes.Buffer
	value := map[string]string{"kind": "Service", "name": "demo"}
	if err := Render(&buf, "json", value, nil); err != nil {
		t.Fatalf("Render(json) 意外错误: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, `"kind": "Service"`) || !strings.Contains(got, `"name": "demo"`) {
		t.Fatalf("JSON 输出异常: %s", got)
	}
}

func TestRenderTable(t *testing.T) {
	var buf bytes.Buffer
	rows := []Row{{
		Namespace: "default", Name: "demo", Kind: "Service",
		Status: "ClusterIP", Details: "clusterIP=10.96.0.10",
	}}
	if err := Render(&buf, "table", nil, rows); err != nil {
		t.Fatalf("Render(table) 意外错误: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "NAMESPACE") || !strings.Contains(got, "default") ||
		!strings.Contains(got, "demo") || !strings.Contains(got, "clusterIP=10.96.0.10") {
		t.Fatalf("Table 输出异常: %s", got)
	}
}

func TestRenderInvalidFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, "yaml", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "不支持的输出格式") {
		t.Fatalf("期望格式错误，得到 %v", err)
	}
}
