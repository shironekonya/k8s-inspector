// Package output 负责将结果渲染为 Table 或 JSON。
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Row 是 Table 输出的一行。
type Row struct {
	Namespace string
	Name      string
	Kind      string
	Status    string
	Details   string
}

// ValidateFormat 检查输出格式是否受支持。
func ValidateFormat(format string) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json", "table":
		return nil
	default:
		return fmt.Errorf("不支持的输出格式 %q（仅支持 table 或 json）", format)
	}
}

// Render 按 format 渲染输出。JSON 使用 value，Table 使用 rows。
func Render(w io.Writer, format string, value any, rows []Row) error {
	if err := ValidateFormat(format); err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		return WriteJSON(w, value)
	default:
		return WriteTable(w, rows)
	}
}

// WriteJSON 输出缩进的 JSON。
func WriteJSON(w io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("生成 JSON 输出失败: %w", err)
	}
	if _, err := fmt.Fprintln(w, string(data)); err != nil {
		return fmt.Errorf("写入 JSON 输出失败: %w", err)
	}
	return nil
}

// WriteTable 输出对齐的表格。
func WriteTable(w io.Writer, rows []Row) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "NAMESPACE\tNAME\tKIND\tSTATUS\tDETAILS"); err != nil {
		return fmt.Errorf("写入表头失败: %w", err)
	}
	for _, row := range rows {
		line := fmt.Sprintf("%s\t%s\t%s\t%s\t%s\n",
			cell(row.Namespace), cell(row.Name), cell(row.Kind), cell(row.Status), cell(row.Details))
		if _, err := io.WriteString(tw, line); err != nil {
			return fmt.Errorf("写入表格行失败: %w", err)
		}
	}
	if err := tw.Flush(); err != nil {
		return fmt.Errorf("刷新表格输出失败: %w", err)
	}
	return nil
}

// cell 避免资源字段中的制表符或换行破坏表格对齐。
func cell(s string) string {
	return strings.NewReplacer("\t", " ", "\r", " ", "\n", " ").Replace(s)
}
