// Package cmd 实现命令行入口，不包含 Kubernetes 业务逻辑。
package cmd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"k8s-inspector/internal/config"
	"k8s-inspector/internal/kube"
	"k8s-inspector/internal/output"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// Version 是当前工具版本。
const Version = "0.1.0"

// Execute 解析参数并执行命令。
func Execute(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("k8s-inspector", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var opts config.Options
	fs.StringVar(&opts.Kubeconfig, "kubeconfig", "", "kubeconfig 文件路径（默认 ~/.kube/config）")
	fs.StringVar(&opts.Namespace, "namespace", "default", "目标 Namespace")
	fs.StringVar(&opts.Namespace, "n", "default", "目标 Namespace（简写）")
	fs.BoolVar(&opts.AllNamespaces, "all-namespaces", false, "查询全部 Namespace")
	fs.BoolVar(&opts.AllNamespaces, "A", false, "查询全部 Namespace（简写）")
	fs.StringVar(&opts.Output, "output", "table", "输出格式：table 或 json")
	fs.Usage = func() { printUsage(stderr, fs) }

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if err := output.ValidateFormat(opts.Output); err != nil {
		return err
	}

	subcommands := fs.Args()
	if len(subcommands) == 0 {
		fs.Usage()
		return errors.New("缺少命令")
	}

	switch subcommands[0] {
	case "version":
		return runVersion(subcommands[1:], stdout)
	case "cluster":
		return runCluster(ctx, subcommands[1:], opts, stdout)
	case "service":
		return runService(ctx, subcommands[1:], opts, stdout)
	default:
		return fmt.Errorf("未知命令 %q", subcommands[0])
	}
}

func printUsage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintln(w, "用法：k8s-inspector [全局参数] <命令> [参数]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "命令：")
	fmt.Fprintln(w, "  version                 显示版本")
	fmt.Fprintln(w, "  cluster info            显示集群版本信息")
	fmt.Fprintln(w, "  service list            列出 Service")
	fmt.Fprintln(w, "  service inspect <name>  查看一个 Service 的资源关系")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "全局参数（需放在命令之前）：")
	fs.PrintDefaults()
}

func newClient(opts config.Options) (kubernetes.Interface, *rest.Config, error) {
	cfg, err := opts.RESTConfig()
	if err != nil {
		return nil, nil, err
	}
	client, err := kube.NewClient(cfg)
	if err != nil {
		return nil, nil, err
	}
	return client, cfg, nil
}
