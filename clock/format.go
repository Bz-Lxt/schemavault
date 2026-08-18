package clock

import "time"

// 时间戳统一使用「2006-01-02 15:04:05」字符串格式落盘，避免跨时区歧义。
const stampLayout = "2006-01-02 15:04:05"

// Format 把时间格式化为北京时间字符串。零值返回空串。
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format(stampLayout)
}

// Parse 把北京时间字符串解析回时间。空串返回零值。
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation(stampLayout, s, Zone())
}

// Since 返回 now 相对 t 的过去时长。任一为零值则返回 0。
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds 返回 t 加 sec 秒后的时间。sec 为 0 时原样返回。
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// Before 在 a、b 均非零且 a 早于 b 时返回 true。
func Before(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	return a.Before(b)
}
