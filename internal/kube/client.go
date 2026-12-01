// Package kube 集中管理 Kubernetes 客户端的创建。
package kube

import (
	"errors"
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// NewClient 根据 rest.Config 创建 Kubernetes 客户端。
func NewClient(cfg *rest.Config) (*kubernetes.Clientset, error) {
	if cfg == nil {
		return nil, errors.New("rest.Config is nil")
	}
	client, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("创建 Kubernetes 客户端失败: %w", err)
	}
	return client, nil
}
