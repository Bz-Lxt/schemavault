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
// 每条概要附带该主题最新未废弃版本的正文预览（Preview），
// 便于列表入口在不额外请求版本的前提下展示当前可用形态。
func (r *Registry) Subjects(ctx context.Context) ([]types.SubjectSummary, error) {
	subs, err := r.db.Subjects(ctx)
	if err != nil {
		return nil, err
	}
	for i := range subs {
		latest := r.latestActive(ctx, subs[i].Subject)
		if latest != nil {
			subs[i].Preview = latest.Body
		}
	}
	return subs, nil
}

// latestActive 返回某主题最新未废弃版本的指针；无未废弃版本时返回 nil。
func (r *Registry) latestActive(ctx context.Context, subject string) *types.Version {
	vers, err := r.db.ListVersions(ctx, subject)
	if err != nil || len(vers) == 0 {
		return nil
	}
	for i := len(vers) - 1; i >= 0; i-- {
		if !vers[i].Deprecated {
			return &vers[i]
		}
	}
	return nil
}

// GetLatest 读取某主题最新版本，无版本时 version=0、ErrNotFound。
// 与 Latest 同义，保留为更可读的别名。
func (r *Registry) GetLatest(ctx context.Context, subject string) (types.Version, error) {
	return r.db.LatestVersion(ctx, subject)
}
