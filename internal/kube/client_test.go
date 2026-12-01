package kube

import (
	"path/filepath"
	"strings"
	"testing"

	"k8s.io/client-go/rest"
)

func TestNewClient(t *testing.T) {
	client, err := NewClient(&rest.Config{Host: "https://127.0.0.1:6443"})
	if err != nil {
		t.Fatalf("NewClient() 意外错误: %v", err)
	}
	if client == nil {
		t.Fatal("NewClient() 返回了 nil 客户端")
	}
}

func TestNewClientNilConfig(t *testing.T) {
	_, err := NewClient(nil)
	if err == nil || !strings.Contains(err.Error(), "rest.Config 不能为空") {
		t.Fatalf("期望空配置错误，得到 %v", err)
	}
}

func TestNewClientInvalidTLSConfig(t *testing.T) {
	cfg := &rest.Config{
		Host: "https://127.0.0.1:6443",
		TLSClientConfig: rest.TLSClientConfig{
			CAFile: filepath.Join(t.TempDir(), "missing-ca.crt"),
		},
	}
	_, err := NewClient(cfg)
	if err == nil || !strings.Contains(err.Error(), "创建 Kubernetes 客户端失败") {
		t.Fatalf("期望客户端初始化错误，得到 %v", err)
	}
}
