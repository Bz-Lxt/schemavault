package engine

import (
	"context"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/types"
	"github.com/Bz-Lxt/schemavault/wal"
)

// Deprecate 把指定主题与版本标记为废弃。
//
// 语义：
//   - 上下文已取消立即返回 ErrCanceled，不追加 WAL；
//   - 版本不存在返回 ErrNotFound；
//   - 先追加 WAL，再更新 SQLite，重放时幂等。
func (r *Registry) Deprecate(ctx context.Context, subject string, version int) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	exists, err := r.db.VersionExists(ctx, subject, version)
	if err != nil {
		return err
	}
	if !exists {
		return types.ErrNotFound
	}
	stamp := clock.Format(r.clock.Now())
	rec := wal.Record{
		Op:      wal.OpDeprecate,
		Subject: subject,
		Version: version,
		Stamp:   stamp,
	}
	if _, err := r.journal.Append(rec); err != nil {
		return err
	}
	if _, err := r.db.MarkDeprecated(ctx, subject, version, stamp); err != nil {
		return err
	}
	return r.db.RecomputeSubject(ctx, subject)
}
