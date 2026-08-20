package engine_test

import (
	"context"
	"testing"
	"time"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/engine"
	"github.com/Bz-Lxt/schemavault/types"
)

func newRecentRegistry(t *testing.T) *engine.Registry {
	t.Helper()
	clk := clock.NewStep(time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone()), time.Second)
	r, err := engine.Open(t.TempDir(), engine.WithClock(clk))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

const recentHiddenBody = "field id int required"

// TestRecentHiddenWindowIncludesNewest 登记同一主题 3 个版本后请求最近 2 个，
// 结果必须恰好 2 条且末尾为最新版本（version=3）。
func TestRecentHiddenWindowIncludesNewest(t *testing.T) {
	r := newRecentRegistry(t)
	for i := 0; i < 3; i++ {
		if _, err := r.Register(context.Background(), "recent.window", recentHiddenBody); err != nil {
			t.Fatalf("register %d: %v", i, err)
		}
	}
	got, err := r.Recent(context.Background(), "recent.window", 2)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("recent window len = %d, want 2", len(got))
	}
	if got[len(got)-1].Version != 3 {
		t.Fatalf("newest in window = %d, want 3", got[len(got)-1].Version)
	}
}

// TestRecentHiddenLimitOneReturnsNewest 请求最近 1 个版本时，结果必须只有最新版本。
func TestRecentHiddenLimitOneReturnsNewest(t *testing.T) {
	r := newRecentRegistry(t)
	for i := 0; i < 2; i++ {
		if _, err := r.Register(context.Background(), "recent.one", recentHiddenBody); err != nil {
			t.Fatalf("register %d: %v", i, err)
		}
	}
	got, err := r.Recent(context.Background(), "recent.one", 1)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("recent limit=1 len = %d, want 1", len(got))
	}
	if got[0].Version != 2 {
		t.Fatalf("recent limit=1 version = %d, want 2", got[0].Version)
	}
}

// TestRecentHiddenFullWindowPreservesNewest 当 limit 等于版本数时返回全部，
// 末尾仍须为最新版本，确保边界与截断区间区分。
func TestRecentHiddenFullWindowPreservesNewest(t *testing.T) {
	r := newRecentRegistry(t)
	for i := 0; i < 3; i++ {
		if _, err := r.Register(context.Background(), "recent.full", recentHiddenBody); err != nil {
			t.Fatalf("register %d: %v", i, err)
		}
	}
	got, err := r.Recent(context.Background(), "recent.full", 3)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("full window len = %d, want 3", len(got))
	}
	if got[len(got)-1].Version != 3 {
		t.Fatalf("newest in full window = %d, want 3", got[len(got)-1].Version)
	}
}

// TestRecentHiddenMissingSubject 无版本主题应返回 ErrNotFound。
func TestRecentHiddenMissingSubject(t *testing.T) {
	r := newRecentRegistry(t)
	if _, err := r.Recent(context.Background(), "absent.subject", 2); err != types.ErrNotFound {
		t.Fatalf("missing subject err = %v, want ErrNotFound", err)
	}
}
