package engine

import (
	"context"
)

// Stats 是引擎的运行概要，供运维页与 /health 展示。
type Stats struct {
	// Subjects 是主题总数。
	Subjects int
	// Versions 是版本总数。
	Versions int
	// Deprecated 是已废弃版本数。
	Deprecated int
	// Seq 是 WAL 当前最大序号。
	Seq uint64
	// Checks 是累计兼容检查次数。
	Checks int
}

// Collect 返回当前引擎概要统计。
func (r *Registry) Collect(ctx context.Context) (Stats, error) {
	subs, err := r.db.SubjectCount(ctx)
	if err != nil {
		return Stats{}, err
	}
	vers, err := r.db.VersionCount(ctx)
	if err != nil {
		return Stats{}, err
	}
	dep := 0
	summaries, err := r.db.Subjects(ctx)
	if err != nil {
		return Stats{}, err
	}
	for _, s := range summaries {
		dep += s.Deprecated
	}
	r.mu.Lock()
	checks := r.checks
	r.mu.Unlock()
	return Stats{
		Subjects:   subs,
		Versions:   vers,
		Deprecated: dep,
		Seq:        r.journal.Seq(),
		Checks:     checks,
	}, nil
}

// Health 返回健康状态字符串，供 /health 使用。
func (r *Registry) Health(ctx context.Context) map[string]string {
	s, err := r.Collect(ctx)
	if err != nil {
		return map[string]string{"status": "degraded", "error": err.Error()}
	}
	return map[string]string{
		"status":   "ok",
		"subjects": intToStr(s.Subjects),
		"versions": intToStr(s.Versions),
	}
}

// intToStr 把 int 转成十进制字符串。
func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
