package schema

import (
	"fmt"
	"strings"

	"github.com/Bz-Lxt/schemavault/types"
)

// CompatLevel 是兼容性检查的级别。当前实现 BACKWARD：候选模式能否读取旧版本数据。
type CompatLevel int

const (
	// Backward 表示候选模式必须能读取已登记版本的数据（默认级别）。
	Backward CompatLevel = iota
	// BackwardTransitive 表示候选模式须与所有历史版本向后兼容。
	BackwardTransitive
)

// Result 描述一次兼容性检查的结论。
type Result struct {
	// OK 为 true 表示候选模式兼容已登记版本。
	OK bool
	// Reason 在不兼容时给出可读原因，兼容时为空。
	Reason string
	// Level 是本次检查使用的级别。
	Level CompatLevel
}

// Compat 检查候选模式 body 是否兼容已登记的 latest 模式。
// 当 latest 为零值（无历史版本）时返回兼容结果。
// 解析失败返回 ErrInvalid；检查本身不写任何状态。
func Compat(latest types.Schema, candidateBody string, level CompatLevel) (Result, error) {
	cand, err := Parse(latest.Subject, candidateBody)
	if err != nil {
		return Result{Level: level}, err
	}
	if latest.IsEmpty() {
		return Result{OK: true, Level: level}, nil
	}
	if reason := backward(latest, cand); reason != "" {
		return Result{OK: false, Reason: reason, Level: level}, nil
	}
	if level == BackwardTransitive {
		// 对传递级别，额外要求候选不得删除任何旧字段，
		// 因为下游读者可能依赖该字段仍存在。
		if reason := noDrop(latest, cand); reason != "" {
			return Result{OK: false, Reason: reason, Level: level}, nil
		}
	}
	return Result{OK: true, Level: level}, nil
}

// backward 实现单步 BACKWARD 检查：候选能否读取旧版本数据。
// 返回非空字符串表示不兼容原因。
func backward(old, cand types.Schema) string {
	// 1) 候选新增字段必须是可选的：旧数据里没有这些字段，
	//    若候选要求必填则无法读取旧数据。
	for _, cf := range cand.Fields {
		if old.Lookup(cf.Name) == nil && cf.Required {
			return fmt.Sprintf("new required field %q without default", cf.Name)
		}
	}
	// 2) 同名字段类型须可拓宽：旧数据按旧类型写入，候选读者类型须能容纳。
	for _, cf := range cand.Fields {
		of := old.Lookup(cf.Name)
		if of == nil {
			continue
		}
		if !typeWidens(of.Type, cf.Type) {
			return fmt.Sprintf("incompatible type for %q: %s -> %s", cf.Name, of.Type, cf.Type)
		}
		// 3) 旧字段可选、候选改为必填：旧数据可能缺失该字段，不能收紧。
		if !of.Required && cf.Required {
			return fmt.Sprintf("field %q tightened from optional to required", cf.Name)
		}
	}
	return ""
}

// noDrop 要求候选不得删除旧版本的任意字段（传递级别用）。
func noDrop(old, cand types.Schema) string {
	for _, of := range old.Fields {
		if cand.Lookup(of.Name) == nil {
			return fmt.Sprintf("field %q dropped under transitive level", of.Name)
		}
	}
	return ""
}

// typeWidens 判断 from 类型的数据能否被 to 类型读取。
// 允许同类型与数值拓宽（int->long/float/double，long->float/double，float->double）。
// string 与 bytes 互不兼容。
func typeWidens(from, to string) bool {
	from = strings.ToLower(from)
	to = strings.ToLower(to)
	if from == to {
		return true
	}
	switch from {
	case "int":
		return to == "long" || to == "float" || to == "double"
	case "long":
		return to == "float" || to == "double"
	case "float":
		return to == "double"
	}
	return false
}
