// Package engine 是模式库领域引擎，编排 store、wal 与 schema 子系统。
//
// 写路径遵循 WAL 先行：先追加 WAL 并 fsync（提交点），再落 SQLite。
// 进程被杀死后重新 Open 会重放 WAL，把已提交但未落库的记录补回 SQLite，
// 使最后一次成功提交重新可见。
//
// 取消语义：上下文已取消时写路径立即返回 ErrCanceled，且不追加任何 WAL 记录，
// 保证不留下半提交记录。
package engine

import (
	"context"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/digest"
	"github.com/Bz-Lxt/schemavault/store"
	"github.com/Bz-Lxt/schemavault/types"
	"github.com/Bz-Lxt/schemavault/wal"
)

// Registry 是模式库引擎的入口结构，持有数据库、日志与时钟。
type Registry struct {
	mu      sync.Mutex
	idxMu   sync.Mutex
	dir     string
	db      *store.DB
	journal *wal.Journal
	clock   clock.Clock
	bodies  map[string]string
	checks  int
}

// Option 配置 Registry 的可选参数。
type Option func(*Registry)

// WithClock 注入自定义时钟，测试用确定性时钟。
func WithClock(c clock.Clock) Option {
	return func(r *Registry) {
		if c != nil {
			r.clock = c
		}
	}
}

// Open 打开或创建 dir 下的 schema.sqlite 与 journal.wal，并重放日志。
// dir 不存在时自动创建。返回的 Registry 用完需调用 Close。
func Open(dir string, opts ...Option) (*Registry, error) {
	r := &Registry{dir: dir, clock: clock.Beijing{}, bodies: make(map[string]string)}
	for _, opt := range opts {
		opt(r)
	}
	dbPath := filepath.Join(dir, "schema.sqlite")
	walPath := filepath.Join(dir, "journal.wal")
	db, err := store.Open(dbPath, r.clock)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(walPath)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	r.db = db
	r.journal = j
	if err := r.replay(context.Background()); err != nil {
		_ = r.Close()
		return nil, err
	}
	return r, nil
}

// Close 关闭数据库与日志。可重复调用。
func (r *Registry) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.journal != nil {
		_ = r.journal.Close()
	}
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}

// DB 暴露底层存储句柄，供需要直接查询的调用方使用。
func (r *Registry) DB() *store.DB { return r.db }

// Journal 暴露底层日志句柄。
func (r *Registry) Journal() *wal.Journal { return r.journal }

// Clock 返回引擎使用的时钟。
func (r *Registry) Clock() clock.Clock { return r.clock }

// Dir 返回数据目录。
func (r *Registry) Dir() string { return r.dir }

// replay 在 Open 时重放 WAL：把已提交但未落库的登记/废弃记录补回 SQLite。
// 幂等——已存在的版本会被跳过。
func (r *Registry) replay(ctx context.Context) error {
	recs, err := wal.ReplayFile(r.journal.Path())
	if err != nil {
		return err
	}
	if len(recs) == 0 {
		return nil
	}
	maxSeq, err := r.db.MaxSeq(ctx)
	if err != nil {
		return err
	}
	for _, rec := range recs {
		if rec.Seq <= maxSeq {
			continue
		}
		if err := r.applyRecord(ctx, rec); err != nil {
			return err
		}
	}
	if err := r.recompute(ctx); err != nil {
		return err
	}
	return r.db.SetMeta(ctx, store.MetaKeySeq, uintToStr(maxAppliedSeq(recs)))
}

// applyRecord 把单条 WAL 记录应用到 SQLite，登记与废弃分别处理。
func (r *Registry) applyRecord(ctx context.Context, rec wal.Record) error {
	switch rec.Op {
	case wal.OpRegister:
		exists, err := r.db.VersionExists(ctx, rec.Subject, rec.Version)
		if err != nil {
			return err
		}
		if exists {
			return nil
		}
		v := types.Version{
			Subject:     rec.Subject,
			Version:     rec.Version,
			Body:        rec.Body,
			Fingerprint: rec.Fingerprint,
			Created:     rec.Stamp,
		}
		_, err = r.db.PutVersion(ctx, v, rec.Seq)
		if err == nil {
			r.bodies[rec.Subject] = rec.Body
		}
		return err
	case wal.OpDeprecate:
		_, err := r.db.MarkDeprecated(ctx, rec.Subject, rec.Version, rec.Stamp)
		return err
	}
	return nil
}

// recompute 重算所有主题的版本计数与最新版本号，保证摘要表与版本表一致。
func (r *Registry) recompute(ctx context.Context) error {
	subs, err := r.db.Subjects(ctx)
	if err != nil {
		return err
	}
	for _, s := range subs {
		if err := r.db.RecomputeSubject(ctx, s.Subject); err != nil {
			return err
		}
	}
	return nil
}

// maxAppliedSeq 返回记录切片中的最大序号，用于写回元信息。
func maxAppliedSeq(recs []wal.Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// fingerprint 计算模式体指纹。解析失败时返回空串与错误由调用方处理。
func fingerprint(subject, body string) (types.Schema, string, error) {
	s, err := parseSchema(subject, body)
	if err != nil {
		return types.Schema{}, "", err
	}
	return s, digest.Sum(s), nil
}
