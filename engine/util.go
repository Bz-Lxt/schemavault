package engine

import (
	"strings"

	"github.com/Bz-Lxt/schemavault/schema"
	"github.com/Bz-Lxt/schemavault/types"
)

// parseSchema 解析模式体并在校验前先规范化主题名。
func parseSchema(subject, body string) (types.Schema, error) {
	subject = strings.TrimSpace(subject)
	return schema.Parse(subject, body)
}

// uintToStr 把 uint64 转成十进制字符串，避免在每个调用处引入 strconv。
func uintToStr(n uint64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
