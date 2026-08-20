package engine

import (
	"context"
	"errors"
	"testing"

	"github.com/Bz-Lxt/schemavault/types"
)

func TestRecentNoLimitReturnsAll(t *testing.T) {
	r := newTestRegistry(t)
	const body = "field id int required"
	for i := 0; i < 3; i++ {
		if _, err := r.Register(context.Background(), "recent.all", body); err != nil {
			t.Fatalf("register %d: %v", i, err)
		}
	}
	got, err := r.Recent(context.Background(), "recent.all", 0)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("recent no-limit len = %d, want 3", len(got))
	}
	if got[0].Version != 1 || got[len(got)-1].Version != 3 {
		t.Fatalf("recent order = %d..%d, want 1..3", got[0].Version, got[len(got)-1].Version)
	}
}

func TestRecentMissingSubject(t *testing.T) {
	r := newTestRegistry(t)
	if _, err := r.Recent(context.Background(), "absent.subject", 2); !errors.Is(err, types.ErrNotFound) {
		t.Fatalf("missing subject err = %v, want ErrNotFound", err)
	}
}
