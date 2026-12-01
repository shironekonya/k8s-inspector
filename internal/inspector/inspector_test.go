package inspector

import (
	"context"
	"errors"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func int32Ptr(value int32) *int32 {
	return &value
}

func testObjects() (*corev1.Service, *discoveryv1.EndpointSlice, *corev1.Pod, *corev1.Node, *appsv1.Deployment) {
	ready := true
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"},
		Spec: corev1.ServiceSpec{
			Type:      corev1.ServiceTypeClusterIP,
			ClusterIP: "10.96.0.10",
			Selector:  map[string]string{"app": "demo"},
			Ports: []corev1.ServicePort{{
				Name:       "http",
				Port:       80,
				TargetPort: intstr.FromInt(8080),
			}},
		},
	}
	slice := &discoveryv1.EndpointSlice{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "demo-abcde",
			Namespace: "default",
			Labels:    map[string]string{discoveryv1.LabelServiceName: "demo"},
		},
		AddressType: discoveryv1.AddressTypeIPv4,
		Endpoints: []discoveryv1.Endpoint{{
			Addresses:  []string{"10.42.0.10"},
			Conditions: discoveryv1.EndpointConditions{Ready: &ready},
			TargetRef: &corev1.ObjectReference{
				Kind: "Pod", Namespace: "default", Name: "demo-xxx",
			},
		}},
	}
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "demo-xxx", Namespace: "default"},
		Spec:       corev1.PodSpec{NodeName: "node-1"},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			PodIP: "10.42.0.10",
			Conditions: []corev1.PodCondition{{
				Type: corev1.PodReady, Status: corev1.ConditionTrue,
			}},
		},
	}
	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "node-1"},
		Spec:       corev1.NodeSpec{PodCIDR: "10.42.0.0/24"},
		Status: corev1.NodeStatus{
			Addresses: []corev1.NodeAddress{{Type: corev1.NodeInternalIP, Address: "192.168.1.10"}},
			Conditions: []corev1.NodeCondition{{
				Type: corev1.NodeReady, Status: corev1.ConditionTrue,
			}},
		},
	}
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"},
		Spec:       appsv1.DeploymentSpec{Replicas: int32Ptr(2)},
		Status: appsv1.DeploymentStatus{
			ReadyReplicas:     1,
			AvailableReplicas: 1,
			UpdatedReplicas:   1,
		},
	}
	return service, slice, pod, node, deployment
}

func TestListAndGetResources(t *testing.T) {
	ctx := context.Background()
	service, slice, pod, node, deployment := testObjects()
	otherService := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: "other", Namespace: "kube-system"},
	}
	clientset := fake.NewSimpleClientset(service, otherService, slice, pod, node, deployment)
	ins := New(clientset)

	services, err := ins.ListServices(ctx, "default")
	if err != nil {
		t.Fatalf("ListServices() 意外错误: %v", err)
	}
	if len(services) != 1 || services[0].Kind != "Service" || services[0].Status != "ClusterIP" {
		t.Fatalf("ListServices() 结果异常: %+v", services)
	}
	if services[0].Fields["selector"] != "app=demo" || services[0].Fields["ports"] != "http:80->8080" {
		t.Fatalf("Service 关键字段异常: %+v", services[0].Fields)
	}

	allServices, err := ins.ListServices(ctx, "")
	if err != nil {
		t.Fatalf("ListServices(all) 意外错误: %v", err)
	}
	if len(allServices) != 2 {
		t.Fatalf("全部 Namespace 应返回 2 个 Service，得到 %d", len(allServices))
	}

	slices, err := ins.ListEndpointSlices(ctx, "default")
	if err != nil || len(slices) != 1 {
		t.Fatalf("ListEndpointSlices() = %+v, %v", slices, err)
	}
	if slices[0].Fields["service"] != "demo" || slices[0].Fields["endpoints"] != "1" {
		t.Fatalf("EndpointSlice 关键字段异常: %+v", slices[0].Fields)
	}

	pods, err := ins.ListPods(ctx, "default")
	if err != nil || len(pods) != 1 {
		t.Fatalf("ListPods() = %+v, %v", pods, err)
	}
	if pods[0].Status != "Running" || pods[0].Fields["node"] != "node-1" || pods[0].Fields["ready"] != "True" {
		t.Fatalf("Pod 关键字段异常: %+v", pods[0])
	}

	nodes, err := ins.ListNodes(ctx)
	if err != nil || len(nodes) != 1 {
		t.Fatalf("ListNodes() = %+v, %v", nodes, err)
	}
	if nodes[0].Status != "True" || nodes[0].Fields["internalIP"] != "192.168.1.10" {
		t.Fatalf("Node 关键字段异常: %+v", nodes[0])
	}

	deployments, err := ins.ListDeployments(ctx, "default")
	if err != nil || len(deployments) != 1 {
		t.Fatalf("ListDeployments() = %+v, %v", deployments, err)
	}
	if deployments[0].Status != "1/2 ready" {
		t.Fatalf("Deployment 状态 = %q, 期望 1/2 ready", deployments[0].Status)
	}

	getCases := []struct {
		name string
		get  func() (Resource, error)
	}{
		{"Service", func() (Resource, error) { return ins.GetService(ctx, "default", "demo") }},
		{"EndpointSlice", func() (Resource, error) { return ins.GetEndpointSlice(ctx, "default", "demo-abcde") }},
		{"Pod", func() (Resource, error) { return ins.GetPod(ctx, "default", "demo-xxx") }},
		{"Node", func() (Resource, error) { return ins.GetNode(ctx, "node-1") }},
		{"Deployment", func() (Resource, error) { return ins.GetDeployment(ctx, "default", "demo") }},
	}
	for _, tc := range getCases {
		t.Run("Get"+tc.name, func(t *testing.T) {
			resource, err := tc.get()
			if err != nil {
				t.Fatalf("Get 意外错误: %v", err)
			}
			if resource.Kind != tc.name || resource.Name == "" {
				t.Fatalf("Get 结果异常: %+v", resource)
			}
		})
	}
}

func TestResourceReadError(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()
	ins := New(clientset)

	clientset.PrependReactor("list", "services", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("connection refused")
	})
	if _, err := ins.ListServices(ctx, "default"); err == nil ||
		!strings.Contains(err.Error(), `列出 Namespace "default" 的 Service 失败`) ||
		!strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("期望明确列出错误，得到 %v", err)
	}

	clientset.PrependReactor("get", "deployments", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("connection refused")
	})
	if _, err := ins.GetDeployment(ctx, "default", "demo"); err == nil ||
		!strings.Contains(err.Error(), "获取 Deployment default/demo 失败") {
		t.Fatalf("期望明确获取错误，得到 %v", err)
	}

	if _, err := ins.GetService(ctx, "default", "not-found"); err == nil ||
		!strings.Contains(err.Error(), "获取 Service default/not-found 失败") {
		t.Fatalf("期望 NotFound 被包装，得到 %v", err)
	}
}

func TestInspectService(t *testing.T) {
	ctx := context.Background()
	service, slice, pod, node, _ := testObjects()
	ins := New(fake.NewSimpleClientset(service, slice, pod, node))

	detail, err := ins.InspectService(ctx, "default", "demo")
	if err != nil {
		t.Fatalf("InspectService() 意外错误: %v", err)
	}
	if detail.Service.Kind != "Service" || detail.Service.Name != "demo" {
		t.Fatalf("Service 结果异常: %+v", detail.Service)
	}
	if len(detail.EndpointSlices) != 1 || detail.EndpointSlices[0].Name != "demo-abcde" {
		t.Fatalf("EndpointSlice 关系异常: %+v", detail.EndpointSlices)
	}
	if len(detail.Pods) != 1 || detail.Pods[0].Name != "demo-xxx" {
		t.Fatalf("Pod 关系异常: %+v", detail.Pods)
	}
	if len(detail.Nodes) != 1 || detail.Nodes[0].Name != "node-1" {
		t.Fatalf("Node 关系异常: %+v", detail.Nodes)
	}
}

func TestInspectServiceWithMissingTarget(t *testing.T) {
	ctx := context.Background()
	service, slice, _, _, _ := testObjects()

	slice.Endpoints[0].TargetRef = nil
	slice.Endpoints[0].Conditions.Ready = nil
	ins := New(fake.NewSimpleClientset(service, slice))
	detail, err := ins.InspectService(ctx, "default", "demo")
	if err != nil {
		t.Fatalf("无 TargetRef / 空 Conditions 不应报错: %v", err)
	}
	if len(detail.Pods) != 0 || len(detail.Nodes) != 0 {
		t.Fatalf("无 TargetRef 时不应关联 Pod/Node: %+v", detail)
	}

	slice.Endpoints[0].TargetRef = &corev1.ObjectReference{
		Kind: "Pod", Namespace: "default", Name: "missing-pod",
	}
	ins = New(fake.NewSimpleClientset(service, slice))
	if _, err := ins.InspectService(ctx, "default", "demo"); err == nil ||
		!strings.Contains(err.Error(), "获取 Pod default/missing-pod 失败") {
		t.Fatalf("关联 Pod 不存在时应返回明确错误，得到 %v", err)
	}
}

func TestInspectServiceMissingService(t *testing.T) {
	ins := New(fake.NewSimpleClientset())
	_, err := ins.InspectService(context.Background(), "default", "not-found")
	if err == nil || !strings.Contains(err.Error(), "获取 Service default/not-found 失败") {
		t.Fatalf("期望 Service 不存在错误，得到 %v", err)
	}
}
