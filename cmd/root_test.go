package cmd

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecuteVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := Execute(context.Background(), []string{"version"}, &stdout, &stderr); err != nil {
		t.Fatalf("version 命令意外错误: %v", err)
	}
	if !strings.Contains(stdout.String(), Version) {
		t.Fatalf("version 输出异常: %q", stdout.String())
	}
}

func TestExecuteInvalidArguments(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"missing command", nil, "缺少命令"},
		{"unknown command", []string{"pod", "list"}, "未知命令"},
		{"unknown service subcommand", []string{"service", "status"}, "未知 service 子命令"},
		{"inspect without name", []string{"service", "inspect"}, "service inspect <name>"},
		{"inspect with all namespaces", []string{"--all-namespaces", "service", "inspect", "demo"}, "--all-namespaces"},
		{"invalid output format", []string{"--output", "yaml", "service", "list"}, "不支持的输出格式"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			err := Execute(context.Background(), tc.args, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("期望包含 %q 的错误，得到 %v", tc.want, err)
			}
		})
	}
}

func TestExecuteKubeconfigError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	args := []string{"--kubeconfig", missing, "service", "list"}
	err := Execute(context.Background(), args, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "读取 kubeconfig") {
		t.Fatalf("期望明确的 kubeconfig 错误，得到 %v", err)
	}
}
