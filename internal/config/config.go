package config

import (
	"fmt"
	"os"
	"path/filepath"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Options 全局命令行选项,是需要运行中指定的参数
type Options struct {
	Kubeconfig    string
	Namespace     string
	AllNamespaces bool
	Output        string
}

// TargetNamespace 返回命令实际使用的 Namespace。
// metav1.NamespaceAll 为空字符串，表示全部 Namespace。
func (o Options) TargetNamespace() (string, error) {
	if o.AllNamespaces {
		return metav1.NamespaceAll, nil
	}
	if o.Namespace == "" {
		return "", fmt.Errorf("未指定 Namespace，请使用 --namespace 或 --all-namespaces")
	}
	return o.Namespace, nil
}

// KubeconfigPath 返回实际使用的 kubeconfig 路径。
func (o Options) KubeconfigPath() (string, error) {
	if o.Kubeconfig != "" {
		return o.Kubeconfig, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户目录失败: %w", err)
	}
	return filepath.Join(home, ".kube", "config"), nil
}

// RESTConfig 从 kubeconfig 文件构造 rest.Config。
func (o Options) RESTConfig() (*rest.Config, error) {
	path, err := o.KubeconfigPath()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("读取 kubeconfig %q 失败: %w", path, err)
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", path) // 从 kubeconfig 文件构建 rest.Config
	if err != nil {
		return nil, fmt.Errorf("构建 rest.Config 失败: %w", err)
	}
	return cfg, nil
}
