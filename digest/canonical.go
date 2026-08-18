package digest

import (
	"strings"

	"github.com/Bz-Lxt/schemavault/types"
)

// Canonical 生成模式的规范化字符串表示。
//
// 规则：每个字段写作 "name|type|req"(req 为 1/0)，字段按名排序，
// 各字段以换行连接。该表示与字段声明顺序无关，从而保证
// 仅顺序不同的模式产生相同指纹。
func Canonical(s types.Schema) string {
	fields := SortFields(s.Fields)
	var b strings.Builder
	for i := range fields {
		if i > 0 {
			b.WriteByte('\n')
		}
		f := fields[i]
		req := "0"
		if f.Required {
			req = "1"
		}
		b.WriteString(strings.ToLower(f.Name))
		b.WriteByte('|')
		b.WriteString(strings.ToLower(f.Type))
		b.WriteByte('|')
		b.WriteString(req)
	}
	return b.String()
}

// CanonicalBody 对模式原文做轻量规范化（去除多余空白），用于比对原文。
func CanonicalBody(body string) string {
	body = strings.TrimSpace(body)
	lines := strings.Split(body, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n")
}

// Diff 返回两个字段集合的名称差集（在 a 但不在 b 的名称）。
// 兼容检查用它判断新增字段是否都已登记。
func Diff(a, b []types.Field) []string {
	names := make(map[string]struct{}, len(b))
	for _, f := range b {
		names[strings.ToLower(f.Name)] = struct{}{}
	}
	var out []string
	for _, f := range a {
		if _, ok := names[strings.ToLower(f.Name)]; !ok {
			out = append(out, f.Name)
		}
	}
	return out
}
