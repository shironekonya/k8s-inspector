package inspector

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
)

// Resource 是资源读取后的统一表示。
// Status 只记录 Kubernetes API 中的事实状态，不代表业务健康结论。
type Resource struct {
	Namespace string            `json:"namespace"`
	Name      string            `json:"name"`
	Kind      string            `json:"kind"`
	Status    string            `json:"status"`
	Fields    map[string]string `json:"fields,omitempty"` // 资源的字段，键为字段名，值为字段值
}

// ServiceDetail 是 service inspect 的关系视图。
// service inspect是 service 的关系视图，包含 service 的所有相关资源。
// serviceDetail 是 service inspect 的关系视图，包含 service 的所有相关资源。
// 因为service是抽象资源，所以serviceDetail中包含的资源是service的所有相关资源，而不是service本身。
type ServiceDetail struct {
	Service        Resource   `json:"service"`
	EndpointSlices []Resource `json:"endpointSlices"`
	Pods           []Resource `json:"pods"`
	Nodes          []Resource `json:"nodes"`
}

func serviceResource(svc *corev1.Service) Resource {
	fields := map[string]string{
		"type":                     string(svc.Spec.Type),
		"clusterIP":                svc.Spec.ClusterIP,
		"publishNotReadyAddresses": strconv.FormatBool(svc.Spec.PublishNotReadyAddresses),
	}
	if len(svc.Spec.Selector) > 0 {
		fields["selector"] = joinMap(svc.Spec.Selector)
	}
	if len(svc.Spec.Ports) > 0 {
		ports := make([]string, 0, len(svc.Spec.Ports))
		for _, p := range svc.Spec.Ports {
			if p.Name == "" {
				ports = append(ports, fmt.Sprintf("%d->%s", p.Port, p.TargetPort.String()))
				continue
			}
			ports = append(ports, p.Name)
		}
		fields["ports"] = strings.Join(ports, ",")
	}
	return Resource{
		Kind:      "Service",
		Name:      svc.Name,
		Namespace: svc.Namespace,
		Status:    string(svc.Spec.Type),
		Fields:    fields,
	}
}

func endpointSliceResource(slice *discoveryv1.EndpointSlice) Resource {
	fields := map[string]string{
		"addressType": string(slice.AddressType),
		"endpoints":   strconv.Itoa(len(slice.Endpoints)),
	}
	if serviceName := slice.Labels["service.kubernetes.io/name"]; serviceName != "" {
		fields["serviceName"] = serviceName
	} //向EndpointSlice添加serviceName字段，用于关联Service
	return Resource{
		Kind:      "EndpointSlice",
		Name:      slice.Name,
		Namespace: slice.Namespace,
		Status:    strconv.Itoa(len(slice.Endpoints)) + " endpoints", //EndpointSlice的status是EndpointSlice中包含的Endpoint数量
		Fields:    fields,
	}
}

func nodeResource(node *corev1.Node) Resource {
	fields := map[string]string{}
	if node.Spec.PodCIDR != "" {
		fields["podCIDR"] = node.Spec.PodCIDR
	}
	for _, addr := range node.Status.Addresses {
		if addr.Type == corev1.NodeInternalIP {
			fields["internalIP"] = addr.Address
			break
		}
	}
	status := "Unknown"
	for _, cond := range node.Status.Conditions {
		if cond.Type == corev1.NodeReady && cond.Status == corev1.ConditionTrue {
			status = "Ready"
			break
		}
	}
	return Resource{
		Kind:   "Node",
		Name:   node.Name,
		Status: status,
		Fields: node.GetLabels(),
	}
}

func deploymentResource(deployment *appsv1.Deployment) Resource {
	var desired int32
	if deployment.Spec.Replicas != nil {
		desired = *deployment.Spec.Replicas
	}
	fields := map[string]string{
		"available": strconv.Itoa(int(desired)),
		"updated":   strconv.Itoa(int(deployment.Status.UpdatedReplicas)),
	}
	return Resource{
		Kind:      "Deployment",
		Name:      deployment.Name,
		Namespace: deployment.Namespace,
		Status:    fmt.Sprintf("%d/%d ready", deployment.Status.ReadyReplicas, desired),
		Fields:    fields,
	}
}

func joinMap(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+values[key])
	}
	return strings.Join(pairs, ",")
}
