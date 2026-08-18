package engine

import (
	"context"

	"github.com/Bz-Lxt/schemavault/types"
)

// Get 读取指定主题与版本号的版本记录。不存在返回 ErrNotFound。
func (r *Registry) Get(ctx context.Context, subject string, version int) (types.Version, error) {
	return r.db.GetVersion(ctx, subject, version)
}

// List 按版本号升序列出某主题下的全部版本。
func (r *Registry) List(ctx context.Context, subject string) ([]types.Version, error) {
	return r.db.ListVersions(ctx, subject)
}

// Latest 读取某主题最新版本。无版本返回 ErrNotFound。
func (r *Registry) Latest(ctx context.Context, subject string) (types.Version, error) {
	return r.db.LatestVersion(ctx, subject)
}

// Subjects 列出所有主题概要，按名称升序。
func (r *Registry) Subjects(ctx context.Context) ([]types.SubjectSummary, error) {
	return r.db.Subjects(ctx)
}

// GetLatest 读取某主题最新版本，无版本时 version=0、ErrNotFound。
// 与 Latest 同义，保留为更可读的别名。
func (r *Registry) GetLatest(ctx context.Context, subject string) (types.Version, error) {
	return r.db.LatestVersion(ctx, subject)
}
