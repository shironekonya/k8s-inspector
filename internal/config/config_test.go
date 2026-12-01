package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTargetNamespace(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{name: "default", opts: Options{Namespace: "default"}, want: "default"},
		{name: "specified", opts: Options{Namespace: "kube-system"}, want: "kube-system"},
		{name: "all namespaces", opts: Options{AllNamespaces: true}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.opts.TargetNamespace()
			if err != nil {
				t.Fatalf("TargetNamespace() 意外错误: %v", err)
			}
			if got != tt.want {
				t.Fatalf("TargetNamespace() = %q, 期望 %q", got, tt.want)
			}
		})
	}

	if _, err := (Options{}).TargetNamespace(); err == nil {
		t.Fatal("未指定 Namespace 时应当返回错误")
	}
}

func TestKubeconfigPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)

	got, err := (Options{}).KubeconfigPath()
	if err != nil {
		t.Fatalf("KubeconfigPath() 意外错误: %v", err)
	}
	want := filepath.Join(dir, ".kube", "config")
	if got != want {
		t.Fatalf("KubeconfigPath() = %q, 期望 %q", got, want)
	}

	custom := filepath.Join(dir, "custom.yaml")
	got, err = (Options{Kubeconfig: custom}).KubeconfigPath()
	if err != nil {
		t.Fatalf("KubeconfigPath() 意外错误: %v", err)
	}
	if got != custom {
		t.Fatalf("KubeconfigPath() = %q, 期望 %q", got, custom)
	}
}

func TestRESTConfigMissingFile(t *testing.T) {
	opts := Options{Kubeconfig: filepath.Join(t.TempDir(), "missing.yaml")}
	_, err := opts.RESTConfig()
	if err == nil || !strings.Contains(err.Error(), "读取 kubeconfig") {
		t.Fatalf("期望明确的 kubeconfig 读取错误，得到 %v", err)
	}
}

func TestRESTConfigFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := `apiVersion: v1
kind: Config
clusters:
- name: test
  cluster:
    server: https://127.0.0.1:6443
contexts:
- name: test
  context:
    cluster: test
    user: test
current-context: test
users:
- name: test
  user:
    token: dummy
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写入测试 kubeconfig 失败: %v", err)
	}

	cfg, err := (Options{Kubeconfig: path}).RESTConfig()
	if err != nil {
		t.Fatalf("RESTConfig() 意外错误: %v", err)
	}
	if cfg.Host != "https://127.0.0.1:6443" {
		t.Fatalf("cfg.Host = %q, 期望 https://127.0.0.1:6443", cfg.Host)
	}
}
