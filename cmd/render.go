// 用于渲染资源列表
package cmd

import (
	"sort"
	"strings"

	"k8s-inspector/internal/inspector"
	"k8s-inspector/internal/output"
)

func resourceRows(resources []inspector.Resource) []output.Row {
	rows := make([]output.Row, 0, len(resources))
	for _, resource := range resources {
		rows = append(rows, output.Row{
			Namespace: resource.Namespace,
			Name:      resource.Name,
			Kind:      resource.Kind,
			Status:    resource.Status,
			Details:   formatFields(resource.Fields),
		})
	}
	return rows
}

func detailRows(detail inspector.ServiceDetail) []output.Row {
	resources := []inspector.Resource{detail.Service}
	resources = append(resources, detail.EndpointSlices...)
	resources = append(resources, detail.Pods...)
	resources = append(resources, detail.Nodes...)
	return resourceRows(resources)
}

func formatFields(fields map[string]string) string {
	if len(fields) == 0 {
		return ""
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+fields[key])
	}
	return strings.Join(pairs, ", ")
}
