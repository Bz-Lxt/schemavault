package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/store"
	"github.com/Bz-Lxt/schemavault/types"
)

func newDB(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "schema.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestPutGetVersion(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	v := types.Version{Subject: "s", Version: 1, Body: "b", Fingerprint: "fp", Created: "2026-01-01 00:00:00"}
	if _, err := db.PutVersion(ctx, v, 1); err != nil {
		t.Fatalf("put: %v", err)
	}
	got, err := db.GetVersion(ctx, "s", 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Body != "b" || got.Fingerprint != "fp" {
		t.Fatalf("got = %+v", got)
	}
	if _, err := db.GetVersion(ctx, "s", 2); err != types.ErrNotFound {
		t.Fatalf("missing err = %v", err)
	}
}

func TestListAndLatest(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	for i := 1; i <= 3; i++ {
		v := types.Version{Subject: "s", Version: i, Body: "b", Fingerprint: "fp", Created: "2026-01-01 00:00:00"}
		if _, err := db.PutVersion(ctx, v, uint64(i)); err != nil {
			t.Fatalf("put %d: %v", i, err)
		}
	}
	list, err := db.ListVersions(ctx, "s")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("len = %d", len(list))
	}
	latest, err := db.LatestVersion(ctx, "s")
	if err != nil {
		t.Fatalf("latest: %v", err)
	}
	if latest.Version != 3 {
		t.Fatalf("latest = %d", latest.Version)
	}
	if _, err := db.LatestVersion(ctx, "none"); err != types.ErrNotFound {
		t.Fatalf("latest missing err = %v", err)
	}
}

func TestMarkDeprecatedAndRecompute(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	v := types.Version{Subject: "s", Version: 1, Body: "b", Fingerprint: "fp", Created: "2026-01-01 00:00:00"}
	if _, err := db.PutVersion(ctx, v, 1); err != nil {
		t.Fatalf("put: %v", err)
	}
	changed, err := db.MarkDeprecated(ctx, "s", 1, "2026-01-02 00:00:00")
	if err != nil {
		t.Fatalf("deprecate: %v", err)
	}
	if !changed {
		t.Fatalf("expected changed")
	}
	if err := db.RecomputeSubject(ctx, "s"); err != nil {
		t.Fatalf("recompute: %v", err)
	}
	got, err := db.GetVersion(ctx, "s", 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.Deprecated {
		t.Fatalf("expected deprecated")
	}
	subs, err := db.Subjects(ctx)
	if err != nil {
		t.Fatalf("subjects: %v", err)
	}
	if len(subs) != 1 || subs[0].Deprecated != 1 {
		t.Fatalf("subjects = %+v", subs)
	}
}

func TestMetaRoundTrip(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	if err := db.SetMeta(ctx, "k", "v1"); err != nil {
		t.Fatalf("set: %v", err)
	}
	if v, _ := db.Meta(ctx, "k"); v != "v1" {
		t.Fatalf("meta = %q", v)
	}
	if err := db.SetMeta(ctx, "k", "v2"); err != nil {
		t.Fatalf("set2: %v", err)
	}
	if v, _ := db.Meta(ctx, "k"); v != "v2" {
		t.Fatalf("meta2 = %q", v)
	}
	if v, _ := db.Meta(ctx, "absent"); v != "" {
		t.Fatalf("absent meta = %q", v)
	}
}

func TestMaxSeq(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	if seq, _ := db.MaxSeq(ctx); seq != 0 {
		t.Fatalf("maxseq empty = %d", seq)
	}
	v := types.Version{Subject: "s", Version: 1, Body: "b", Fingerprint: "fp", Created: "2026-01-01 00:00:00"}
	if _, err := db.PutVersion(ctx, v, 7); err != nil {
		t.Fatalf("put: %v", err)
	}
	if seq, _ := db.MaxSeq(ctx); seq != 7 {
		t.Fatalf("maxseq = %d", seq)
	}
}

func TestFindByFingerprint(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	v := types.Version{Subject: "s", Version: 1, Body: "b", Fingerprint: "abc", Created: "2026-01-01 00:00:00"}
	if _, err := db.PutVersion(ctx, v, 1); err != nil {
		t.Fatalf("put: %v", err)
	}
	got, err := db.FindByFingerprint(ctx, "s", "abc")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.Version != 1 {
		t.Fatalf("version = %d", got.Version)
	}
	if _, err := db.FindByFingerprint(ctx, "s", "none"); err != types.ErrNotFound {
		t.Fatalf("find missing = %v", err)
	}
}
