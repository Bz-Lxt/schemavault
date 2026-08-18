// Package schema 负责把模式定义原文解析为结构化字段，
// 并实现向后兼容（BACKWARD）检查。
//
// 模式定义是行导向文本：
//
//	# 注释
//	field <name> <type> [required|optional]
//
// 支持的类型见 typeNames。字段标志缺省时按 optional 处理。
package schema

import (
	"fmt"
	"strings"

	"github.com/Bz-Lxt/schemavault/types"
)

// Parse 把模式定义原文解析为 Schema。返回 (schema, error)。
// 解析失败（非法类型、重复字段名、格式错误）时返回 ErrInvalid 包装错误。
func Parse(subject, body string) (types.Schema, error) {
	s := types.Schema{Subject: subject, Body: body}
	seen := make(map[string]struct{})
	lineNo := 0
	for _, raw := range strings.Split(body, "\n") {
		lineNo++
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f, err := parseField(line, lineNo)
		if err != nil {
			return s, err
		}
		key := strings.ToLower(f.Name)
		if _, dup := seen[key]; dup {
			return s, fmt.Errorf("%w: duplicate field %q at line %d", types.ErrInvalid, f.Name, lineNo)
		}
		seen[key] = struct{}{}
		s.Fields = append(s.Fields, f)
	}
	return s, nil
}

// MustParse 在解析失败时 panic，仅用于测试与初始化期常量。
func MustParse(subject, body string) types.Schema {
	s, err := Parse(subject, body)
	if err != nil {
		panic(err)
	}
	return s
}

func parseField(line string, lineNo int) (types.Field, error) {
	parts := splitFields(line)
	if len(parts) < 3 || parts[0] != "field" {
		return types.Field{}, fmt.Errorf("%w: malformed line %d: %q", types.ErrInvalid, lineNo, line)
	}
	f := types.Field{Name: parts[1]}
	if !isValidName(f.Name) {
		return types.Field{}, fmt.Errorf("%w: invalid field name %q at line %d", types.ErrInvalid, f.Name, lineNo)
	}
	f.Type = strings.ToLower(parts[2])
	if !isKnownType(f.Type) {
		return types.Field{}, fmt.Errorf("%w: unknown type %q at line %d", types.ErrInvalid, parts[2], lineNo)
	}
	// 缺省可选；显式 required 才视为必填。
	for _, p := range parts[3:] {
		switch strings.ToLower(p) {
		case "required":
			f.Required = true
		case "optional":
			f.Required = false
		default:
			return types.Field{}, fmt.Errorf("%w: bad flag %q at line %d", types.ErrInvalid, p, lineNo)
		}
	}
	return f, nil
}

// splitFields 按空白切分字段，等价于 strings.Fields，独立出来便于后续扩展引号语法。
func splitFields(line string) []string {
	return strings.Fields(line)
}

// isValidName 校验字段名：以字母或下划线开头，后续可含字母、数字、下划线、点、连字符。
func isValidName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		switch {
		case i == 0 && !isAlphaUnderscore(r):
			return false
		case !isNameRune(r):
			return false
		}
	}
	return true
}

func isAlphaUnderscore(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isNameRune(r rune) bool {
	return isAlphaUnderscore(r) || (r >= '0' && r <= '9') || r == '.' || r == '-'
}
