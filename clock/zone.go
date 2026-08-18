package clock

import "time"

// Zone 返回北京时间的固定时区（CST，UTC+8）。
// 使用 FixedZone 而非 LoadLocation，避免依赖系统时区数据库。
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// NowBeijing 返回当前北京时间（截断到秒），供不便注入 Clock 的边界代码使用。
func NowBeijing() time.Time {
	return Beijing{}.Now()
}

// ParseOrNow 解析时间串，失败或空串时回退到当前北京时间。
func ParseOrNow(s string) time.Time {
	t, err := Parse(s)
	if err != nil || t.IsZero() {
		return NowBeijing()
	}
	return t
}

// IsExpired 判断 t 相对 now 是否已过期。t 为零值视为永不过期。
func IsExpired(now, t time.Time, ttl time.Duration) bool {
	if t.IsZero() || ttl <= 0 {
		return false
	}
	return now.Sub(t) >= ttl
}
