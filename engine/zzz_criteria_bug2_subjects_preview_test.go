package engine_test

import (
	"context"
	"testing"
	"time"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/engine"
	"github.com/Bz-Lxt/schemavault/types"
)

const criteriaPreviewSchema = "field id int required\nfield name string optional"

func openCriteriaRegistry(t *testing.T) *engine.Registry {
	t.Helper()
	clk := clock.NewStep(time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone()), time.Second)
	r, err := engine.Open(t.TempDir(), engine.WithClock(clk))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

// callSubjects 在 recover 兜底下调用 Subjects，把 panic转成失败而非让进程整体崩溃。
// 这样 -count=N 的逐次 PASS/FAIL 才能被校准逐次统计。
func callSubjects(t *testing.T, r *engine.Registry, ctx context.Context) []types.SubjectSummary {
	t.Helper()
	var (
		subs []types.SubjectSummary
		err  error
	)
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Fatalf("Subjects panicked: %v", rec)
			}
		}()
		subs, err = r.Subjects(ctx)
	}()
	if err != nil {
		t.Fatalf("subjects: %v", err)
	}
	return subs
}

// TestCriteriaSubjectsPreviewAllDeprecated 断言：某主题的全部版本都被废弃后，
// 列出主题概要仍应安全返回，预览为空串，不得因空指针解引用中断。
func TestCriteriaSubjectsPreviewAllDeprecated(t *testing.T) {
	r := openCriteriaRegistry(t)
	ctx := context.Background()
	if _, err := r.Register(ctx, "preview.subject", criteriaPreviewSchema); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := r.Deprecate(ctx, "preview.subject", 1); err != nil {
		t.Fatalf("deprecate: %v", err)
	}
	subs := callSubjects(t, r, ctx)
	if len(subs) != 1 {
		t.Fatalf("subjects len = %d, want 1", len(subs))
	}
	if subs[0].Subject != "preview.subject" {
		t.Fatalf("subject = %q", subs[0].Subject)
	}
	if subs[0].Preview != "" {
		t.Fatalf("preview = %q, want empty when all versions deprecated", subs[0].Preview)
	}
}
