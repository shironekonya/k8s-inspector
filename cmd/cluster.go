package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"

	"k8s-inspector/internal/config"
	"k8s-inspector/internal/output"
)

type clusterInfo struct {
	Server    string `json:"server"`
	Version   string `json:"version"`
	GitCommit string `json:"gitCommit"`
	Platform  string `json:"platform"`
}

// 定义runCluster函数，用于获取集群信息。使用context.Context操作上下文。opts包含命令行参数。
// stdout用于输出结果。
func runCluster(ctx context.Context, args []string, opts config.Options, stdout io.Writer) error {
	if len(args) != 1 || args[0] != "info" {
		return errors.New("用法：k8s-inspector cluster info")
	}

	client, cfg, err := newClient(opts)
	if err != nil {
		return err
	}
	info, err := client.Discovery().ServerVersion()
	if err != nil {
		return fmt.Errorf("获取集群版本失败: %w", err)
	}

	data := clusterInfo{
		Server:    cfg.Host,
		Version:   info.GitVersion,
		GitCommit: info.GitCommit,
		Platform:  info.Platform,
	}
	rows := []output.Row{{
		Kind:    "Cluster",
		Name:    cfg.Host,
		Status:  info.GitVersion,
		Details: "platform=" + info.Platform + ", gitCommit=" + info.GitCommit,
	}}
	return output.Render(stdout, opts.Output, data, rows)
}
