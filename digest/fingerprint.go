// Package digest 提供模式定义的规范化与摘要计算。
//
// 摘要用于在登记时为每个模式生成稳定指纹，便于去重、比对兼容性。
// 不依赖任何外部运行时，仅用标准库。
package digest

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"

	"github.com/Bz-Lxt/schemavault/types"
)

// FingerprintLen 是摘要的十六进制字符长度（SHA-256 -> 64 hex chars）。
const FingerprintLen = 64

// Sum 对一个模式计算指纹。空模式也返回稳定值。
// 计算前先做规范化（字段按名排序、统一大小写处理），保证相同语义的模式指纹一致。
func Sum(s types.Schema) string {
	return hex.EncodeToString(Raw(s))
}

// Raw 返回 SHA-256 的原始字节摘要，便于需要二进制形态的调用方。
func Raw(s types.Schema) []byte {
	h := sha256.New()
	h.Write([]byte(Canonical(s)))
	return h.Sum(nil)
}

// Equal 比较两个模式是否产生相同指纹。
func Equal(a, b types.Schema) bool {
	return Sum(a) == Sum(b)
}

// Short 返回指纹的前 12 个十六进制字符，便于日志展示。
func Short(s types.Schema) string {
	s0 := Sum(s)
	if len(s0) <= 12 {
		return s0
	}
	return s0[:12]
}

// FromFields 对字段切片直接计算指纹，便于在不构造完整 Schema 时复用。
func FromFields(fields []types.Field) string {
	return Sum(types.Schema{Fields: fields})
}

// Verify 校验给定指纹是否与模式计算结果一致，用于重放时的完整性核对。
func Verify(s types.Schema, want string) bool {
	return Sum(s) == want
}

// SortFields 把字段按名称稳定排序后返回新切片，不改原切片。
func SortFields(fields []types.Field) []types.Field {
	out := make([]types.Field, len(fields))
	copy(out, fields)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}
