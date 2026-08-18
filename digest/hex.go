package digest

import "encoding/hex"

// HexEncode 把字节切片编码为十六进制字符串。
func HexEncode(b []byte) string {
	return hex.EncodeToString(b)
}

// HexDecode 把十六进制字符串解码回字节切片，输入非法时返回 (nil, error)。
func HexDecode(s string) ([]byte, error) {
	return hex.DecodeString(s)
}

// HexShort 返回十六进制字符串的前 n 个字符，n 超过长度时截断到全长。
func HexShort(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// IsValidHex 判断字符串是否为合法的偶数长度十六进制。
func IsValidHex(s string) bool {
	if len(s)%2 != 0 || len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isHexDigit(s[i]) {
			return false
		}
	}
	return true
}

func isHexDigit(c byte) bool {
	switch {
	case c >= '0' && c <= '9':
		return true
	case c >= 'a' && c <= 'f':
		return true
	case c >= 'A' && c <= 'F':
		return true
	}
	return false
}
