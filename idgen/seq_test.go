package idgen_test

import (
	"errors"
	"testing"

	"github.com/Bz-Lxt/schemavault/idgen"
	"github.com/Bz-Lxt/schemavault/types"
)

func TestValidateSubject(t *testing.T) {
	good := []string{"order.event", "user_profile", "a", "a.b.c", "ns/sub", "_x"}
	for _, s := range good {
		if err := idgen.ValidateSubject(s); err != nil {
			t.Fatalf("good subject %q rejected: %v", s, err)
		}
	}
	bad := []string{"", "1bad", "has space", "-lead", ".lead", "带中文"}
	for _, s := range bad {
		if err := idgen.ValidateSubject(s); err == nil {
			t.Fatalf("bad subject %q accepted", s)
		} else if !errors.Is(err, types.ErrInvalid) {
			t.Fatalf("expected ErrInvalid for %q, got %v", s, err)
		}
	}
}

func TestNextVersion(t *testing.T) {
	cases := []struct{ in, want int }{{0, 1}, {1, 2}, {5, 6}, {-3, 1}}
	for _, c := range cases {
		if got := idgen.NextVersion(c.in); got != c.want {
			t.Fatalf("NextVersion(%d) = %d want %d", c.in, got, c.want)
		}
	}
}

func TestBatchNext(t *testing.T) {
	got := idgen.BatchNext(3, 3)
	if len(got) != 3 || got[0] != 4 || got[2] != 6 {
		t.Fatalf("batch = %v", got)
	}
	if idgen.BatchNext(0, 0) != nil {
		t.Fatalf("batch zero should be nil")
	}
}

func TestNormalize(t *testing.T) {
	if got := idgen.Normalize("  a//b  "); got != "a/b" {
		t.Fatalf("normalize = %q", got)
	}
	if got := idgen.Normalize("order.event"); got != "order.event" {
		t.Fatalf("normalize = %q", got)
	}
}
