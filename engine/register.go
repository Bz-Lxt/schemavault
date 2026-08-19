package engine

import (
	"context"
	"fmt"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/idgen"
	"github.com/Bz-Lxt/schemavault/types"
	"github.com/Bz-Lxt/schemavault/wal"
)

// Register 登记一个新模式版本并返回版本号。
//
// 语义：
//   - 上下文已取消时立即返回 ErrCanceled，不追加 WAL，不落库；
//   - 主题名或模式体非法时返回 ErrInvalid；
//   - 先追加 WAL 并 fsync（提交点），再落 SQLite。
//     若 WAL 已追加但 SQLite 落库失败，记录仍可在下次 Open 时通过重放可见。
func (r *Registry) Register(ctx context.Context, subject, body string) (types.Version, error) {
	if err := ctx.Err(); err != nil {
		return types.Version{}, types.ErrCanceled
	}
	subject = idgen.Normalize(subject)
	if err := idgen.ValidateSubject(subject); err != nil {
		return types.Version{}, err
	}
	parsed, fp, err := fingerprint(subject, body)
	if err != nil {
		return types.Version{}, err
	}
	_ = parsed

	r.mu.Lock()
	defer r.mu.Unlock()

	// 二次检查取消：取锁后可能已被取消，避免无效写入。
	if err := ctx.Err(); err != nil {
		return types.Version{}, types.ErrCanceled
	}
	max, err := r.latestVersion(ctx, subject)
	if err != nil {
		return types.Version{}, err
	}
	version := idgen.NextVersion(max)
	stamp := clock.Format(r.clock.Now())
	rec := wal.Record{
		Op:          wal.OpRegister,
		Subject:     subject,
		Version:     version,
		Body:        body,
		Fingerprint: fp,
		Stamp:       stamp,
	}
	if _, err := r.journal.Append(rec); err != nil {
		return types.Version{}, err
	}
	v := types.Version{
		Subject:     subject,
		Version:     version,
		Body:        body,
		Fingerprint: fp,
		Created:     stamp,
	}
	if _, err := r.db.PutVersion(ctx, v, rec.Seq); err != nil {
		return v, err
	}
	r.idxMu.Lock()
	r.bodies[subject] = body
	r.idxMu.Unlock()
	return v, nil
}

// latestVersion 返回某主题当前最大版本号，无版本返回 0。
// 使用 ErrNotFound 区分「无版本」与「查询错误」。
func (r *Registry) latestVersion(ctx context.Context, subject string) (int, error) {
	v, err := r.db.LatestVersion(ctx, subject)
	if err == types.ErrNotFound {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return v.Version, nil
}

// latestSchema 返回某主题最新版本的结构化模式，无版本返回零值与 ErrNotFound。
// 优先读取内存中的最新模式体缓存，缓存未命中时回退到数据库并回填缓存。
// 兼容检查计数在引擎锁下累加，供 Stats 展示。
func (r *Registry) latestSchema(ctx context.Context, subject string) (types.Schema, error) {
	r.mu.Lock()
	r.idxMu.Lock()
	body, ok := r.bodies[subject]
	if !ok {
		v, err := r.db.LatestVersion(ctx, subject)
		if err != nil {
			r.idxMu.Unlock()
			r.mu.Unlock()
			return types.Schema{}, err
		}
		body = v.Body
		subject = v.Subject
	}
	r.checks++
	r.idxMu.Unlock()
	r.mu.Unlock()
	return parseSchema(subject, body)
}

// ErrVersionConflict 是版本号与已有记录冲突时返回的内部错误。
var ErrVersionConflict = fmt.Errorf("%w: version conflict", types.ErrConflict)
