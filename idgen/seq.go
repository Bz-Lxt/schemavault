// Package idgen 提供主题级版本号分配与名称校验。
package idgen

import (
	"fmt"
	"strings"

	"github.com/Bz-Lxt/schemavault/types"
)

// ValidateSubject 校验主题名：非空，以字母或下划线开头，
// 后续可含字母、数字、下划线、点、连字符、斜杠分组。
// 不合法返回 ErrInvalid 包装错误。
func ValidateSubject(subject string) error {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return fmt.Errorf("%w: empty subject", types.ErrInvalid)
	}
	for i, r := range subject {
		switch {
		case i == 0 && !isLead(r):
			return fmt.Errorf("%w: bad subject lead %q", types.ErrInvalid, subject)
		case !isPart(r):
			return fmt.Errorf("%w: bad subject char %q", types.ErrInvalid, subject)
		}
	}
	return nil
}

func isLead(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isPart(r rune) bool {
	return isLead(r) || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '/'
}

// NextVersion 返回某主题的下一个版本号。已登记的最大版本号 max，
// 无历史版本时 max=0，返回 1。
func NextVersion(max int) int {
	if max < 0 {
		max = 0
	}
	return max + 1
}

// BatchNext 批量分配版本号，从 base+1 开始，分配 n 个连续号。
// n<=0 时返回空切片。
func BatchNext(base, n int) []int {
	if n <= 0 {
		return nil
	}
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[i] = base + 1 + i
	}
	return out
}

// Normalize 把主题名做轻量规范化：去除首尾空白、把连续斜杠压成单个。
func Normalize(subject string) string {
	subject = strings.TrimSpace(subject)
	for strings.Contains(subject, "//") {
		subject = strings.ReplaceAll(subject, "//", "/")
	}
	return subject
}
