package engine

import (
	"context"

	"github.com/Bz-Lxt/schemavault/schema"
	"github.com/Bz-Lxt/schemavault/types"
)

// CompatResult 是 Compat 方法的返回，包含兼容性与原因。
type CompatResult struct {
	// OK 为 true 表示候选模式与已登记版本兼容。
	OK bool
	// Reason 在不兼容时给出可读原因。
	Reason string
}

// Compat 检查候选模式体是否与主题已登记的最新版本向后兼容。
// 无历史版本时返回兼容。该方法只读，不写任何状态。
func (r *Registry) Compat(ctx context.Context, subject, body string) (CompatResult, error) {
	if err := ctx.Err(); err != nil {
		return CompatResult{}, types.ErrCanceled
	}
	res, err := r.compatAgainst(ctx, subject, body, schema.Backward)
	if err != nil {
		return CompatResult{}, err
	}
	return CompatResult{OK: res.OK, Reason: res.Reason}, nil
}

// CompatTransitive 检查候选模式体与主题全部历史版本的传递向后兼容。
func (r *Registry) CompatTransitive(ctx context.Context, subject, body string) (CompatResult, error) {
	if err := ctx.Err(); err != nil {
		return CompatResult{}, types.ErrCanceled
	}
	res, err := r.compatAgainst(ctx, subject, body, schema.BackwardTransitive)
	if err != nil {
		return CompatResult{}, err
	}
	return CompatResult{OK: res.OK, Reason: res.Reason}, nil
}

// compatAgainst 实现统一兼容检查逻辑，按指定级别比对最新版本。
func (r *Registry) compatAgainst(ctx context.Context, subject, body string, level schema.CompatLevel) (schema.Result, error) {
	latest, err := r.latestSchema(ctx, subject)
	if err == types.ErrNotFound {
		// 无历史版本，候选视为兼容。
		_, perr := parseSchema(subject, body)
		if perr != nil {
			return schema.Result{}, perr
		}
		return schema.Result{OK: true, Level: level}, nil
	}
	if err != nil {
		return schema.Result{}, err
	}
	return schema.Compat(latest, body, level)
}
