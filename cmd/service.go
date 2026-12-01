// service.go用于处理 Service 相关的命令。
package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"

	"k8s-inspector/internal/config"
	"k8s-inspector/internal/inspector"
	"k8s-inspector/internal/output"
)

func runService(ctx context.Context, args []string, opts config.Options, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("用法：k8s-inspector service list | service inspect <name>")
	}

	switch args[0] {
	case "list":
		if len(args) != 1 {
			return errors.New("用法：k8s-inspector service list")
		}
		namespace, err := opts.TargetNamespace()
		if err != nil {
			return err
		}
		client, _, err := newClient(opts)
		if err != nil {
			return err
		}
		resources, err := inspector.New(client).ListServices(ctx, namespace)
		if err != nil {
			return err
		}
		return output.Render(stdout, opts.Output, resources, resourceRows(resources))

	case "inspect":
		if len(args) != 2 || args[1] == "" {
			return errors.New("用法：k8s-inspector service inspect <name>")
		}
		if opts.AllNamespaces {
			return errors.New("service inspect 不支持 --all-namespaces，请使用 --namespace 指定 Namespace")
		}
		namespace, err := opts.TargetNamespace()
		if err != nil {
			return err
		}
		client, _, err := newClient(opts)
		if err != nil {
			return err
		}
		detail, err := inspector.New(client).InspectService(ctx, namespace, args[1])
		if err != nil {
			return err
		}
		return output.Render(stdout, opts.Output, detail, detailRows(detail))

	default:
		return fmt.Errorf("未知 service 子命令 %q", args[0])
	}
}
