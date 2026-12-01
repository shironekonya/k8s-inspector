// Package inspector 提供 Kubernetes 资源的 List / Get 读取能力。
// 读取api层的资源。不是informer层。后续会考虑informer层。
// Package inspector 提供 Kubernetes 资源的 List / Get 读取能力。
package inspector

import (
	"context"
	"fmt"
	"sort"

	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// Inspector 通过 Kubernetes 客户端读取资源。
type Inspector struct {
	client kubernetes.Interface
}

// New 创建 Inspector。
func New(client kubernetes.Interface) *Inspector {
	return &Inspector{client: client}
}

// ListServices 列出指定 Namespace 的 Service，空 namespace 表示全部 Namespace。
func (i *Inspector) ListServices(ctx context.Context, namespace string) ([]Resource, error) {
	list, err := i.client.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("列出 Namespace %q 的 Service 失败: %w", namespace, err)
	}
	resources := make([]Resource, 0, len(list.Items))
	for idx := range list.Items {
		resources = append(resources, serviceResource(&list.Items[idx]))
	}
	return resources, nil
}

// GetService 获取单个 Service。
func (i *Inspector) GetService(ctx context.Context, namespace, name string) (Resource, error) {
	svc, err := i.getService(ctx, namespace, name)
	if err != nil {
		return Resource{}, err
	}
	return serviceResource(svc), nil
}

func (i *Inspector) getService(ctx context.Context, namespace, name string) (*corev1.Service, error) {
	svc, err := i.client.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("获取 Service %s/%s 失败: %w", namespace, name, err)
	}
	return svc, nil
}

// ListEndpointSlices 列出指定 Namespace 的 EndpointSlice，空 namespace 表示全部 Namespace。
func (i *Inspector) ListEndpointSlices(ctx context.Context, namespace string) ([]Resource, error) {
	list, err := i.client.DiscoveryV1().EndpointSlices(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("列出 Namespace %q 的 EndpointSlice 失败: %w", namespace, err)
	}
	resources := make([]Resource, 0, len(list.Items))
	for idx := range list.Items {
		resources = append(resources, endpointSliceResource(&list.Items[idx]))
	}
	return resources, nil
}

// GetEndpointSlice 获取单个 EndpointSlice。
func (i *Inspector) GetEndpointSlice(ctx context.Context, namespace, name string) (Resource, error) {
	slice, err := i.client.DiscoveryV1().EndpointSlices(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return Resource{}, fmt.Errorf("获取 EndpointSlice %s/%s 失败: %w", namespace, name, err)
	}
	return endpointSliceResource(slice), nil
}

// ListPods 列出指定 Namespace 的 Pod，空 namespace 表示全部 Namespace。
func (i *Inspector) ListPods(ctx context.Context, namespace string) ([]Resource, error) {
	list, err := i.client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("列出 Namespace %q 的 Pod 失败: %w", namespace, err)
	}
	resources := make([]Resource, 0, len(list.Items))
	for idx := range list.Items {
		resources = append(resources, podResource(&list.Items[idx]))
	}
	return resources, nil
}

// GetPod 获取单个 Pod。
func (i *Inspector) GetPod(ctx context.Context, namespace, name string) (Resource, error) {
	pod, err := i.getPod(ctx, namespace, name)
	if err != nil {
		return Resource{}, err
	}
	return podResource(pod), nil
}

func (i *Inspector) getPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	pod, err := i.client.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("获取 Pod %s/%s 失败: %w", namespace, name, err)
	}
	return pod, nil
}

// ListNodes 列出全部 Node。
func (i *Inspector) ListNodes(ctx context.Context) ([]Resource, error) {
	list, err := i.client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("列出 Node 失败: %w", err)
	}
	resources := make([]Resource, 0, len(list.Items))
	for idx := range list.Items {
		resources = append(resources, nodeResource(&list.Items[idx]))
	}
	return resources, nil
}

// GetNode 获取单个 Node。
func (i *Inspector) GetNode(ctx context.Context, name string) (Resource, error) {
	node, err := i.getNode(ctx, name)
	if err != nil {
		return Resource{}, err
	}
	return nodeResource(node), nil
}

func (i *Inspector) getNode(ctx context.Context, name string) (*corev1.Node, error) {
	node, err := i.client.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("获取 Node %q 失败: %w", name, err)
	}
	return node, nil
}

// ListDeployments 列出指定 Namespace 的 Deployment，空 namespace 表示全部 Namespace。
func (i *Inspector) ListDeployments(ctx context.Context, namespace string) ([]Resource, error) {
	list, err := i.client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("列出 Namespace %q 的 Deployment 失败: %w", namespace, err)
	}
	resources := make([]Resource, 0, len(list.Items))
	for idx := range list.Items {
		resources = append(resources, deploymentResource(&list.Items[idx]))
	}
	return resources, nil
}

// GetDeployment 获取单个 Deployment。
func (i *Inspector) GetDeployment(ctx context.Context, namespace, name string) (Resource, error) {
	deployment, err := i.client.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return Resource{}, fmt.Errorf("获取 Deployment %s/%s 失败: %w", namespace, name, err)
	}
	return deploymentResource(deployment), nil
}

// InspectService 读取 Service 及其通过 EndpointSlice 关联的 Pod 和 Node。
func (i *Inspector) InspectService(ctx context.Context, namespace, name string) (ServiceDetail, error) {
	var detail ServiceDetail

	svc, err := i.getService(ctx, namespace, name)
	if err != nil {
		return detail, err
	}
	detail.Service = serviceResource(svc)

	list, err := i.client.DiscoveryV1().EndpointSlices(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: discoveryv1.LabelServiceName + "=" + name,
	})
	if err != nil {
		return detail, fmt.Errorf("列出 Service %s/%s 的 EndpointSlice 失败: %w", namespace, name, err)
	}

	podNames := map[string]struct{}{}
	nodeNames := map[string]struct{}{}
	detail.EndpointSlices = make([]Resource, 0, len(list.Items))
	for idx := range list.Items {
		slice := &list.Items[idx]
		detail.EndpointSlices = append(detail.EndpointSlices, endpointSliceResource(slice))
		for _, endpoint := range slice.Endpoints {
			if endpoint.TargetRef == nil || endpoint.TargetRef.Kind != "Pod" {
				continue
			}
			podNames[endpoint.TargetRef.Name] = struct{}{}
		}
	}

	sortedPods := sortedKeys(podNames)
	detail.Pods = make([]Resource, 0, len(sortedPods))
	for _, podName := range sortedPods {
		pod, err := i.getPod(ctx, namespace, podName)
		if err != nil {
			return detail, err
		}
		detail.Pods = append(detail.Pods, podResource(pod))
		if pod.Spec.NodeName != "" {
			nodeNames[pod.Spec.NodeName] = struct{}{}
		}
	}

	sortedNodes := sortedKeys(nodeNames)
	detail.Nodes = make([]Resource, 0, len(sortedNodes))
	for _, nodeName := range sortedNodes {
		node, err := i.getNode(ctx, nodeName)
		if err != nil {
			return detail, err
		}
		detail.Nodes = append(detail.Nodes, nodeResource(node))
	}

	return detail, nil
}

func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
