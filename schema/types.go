package schema

import "strings"

// 受限类型集合。新增类型需同时更新 typeNames 与 promotion 表。
var typeNames = map[string]struct{}{
	"int":    {},
	"long":   {},
	"string": {},
	"bytes":  {},
	"bool":   {},
	"float":  {},
	"double": {},
}

// KnownTypes 返回所有受支持类型的排序列表，供文档与校验复用。
func KnownTypes() []string {
	out := make([]string, 0, len(typeNames))
	for t := range typeNames {
		out = append(out, t)
	}
	// 简单插入排序，类型集合小，无需引入 sort 依赖。
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1] > out[j]; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}

func isKnownType(t string) bool {
	_, ok := typeNames[t]
	return ok
}

// IsValidType 暴露类型校验给外部包，便于在解析前预检。
func IsValidType(t string) bool {
	return isKnownType(strings.ToLower(t))
}
