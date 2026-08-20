package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/digest"
	"github.com/Bz-Lxt/schemavault/schema"
	"github.com/Bz-Lxt/schemavault/types"
	"github.com/Bz-Lxt/schemavault/wal"
)

// newTestRegistry 打开一个临时目录的引擎，注入步进时钟便于断言时间戳。
func newTestRegistry(t *testing.T) *Registry {
	t.Helper()
	clk := clock.NewStep(time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone()), time.Second)
	r, err := Open(t.TempDir(), WithClock(clk))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

const (
	schemaV1 = `field id int required
field name string required
field note string optional`
	schemaV2Compat = `field id long required
field name string required
field note string optional
field email string optional`
	schemaV2Bad = `field id string required
field name string required`
	schemaV2NewReq = `field id int required
field name string required
field extra int required`
)

func TestRegisterAndGetRoundTrip(t *testing.T) {
	r := newTestRegistry(t)
	v, err := r.Register(context.Background(), "order.event", schemaV1)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if v.Version != 1 {
		t.Fatalf("version = %d, want 1", v.Version)
	}
	if v.Body != schemaV1 {
		t.Fatalf("body mismatch")
	}
	got, err := r.Get(context.Background(), "order.event", 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Body != schemaV1 {
		t.Fatalf("get body mismatch")
	}
	if got.Fingerprint == "" {
		t.Fatalf("fingerprint empty")
	}
	if got.Created == "" {
		t.Fatalf("created empty")
	}
}

func TestRegisterRejectsInvalid(t *testing.T) {
	r := newTestRegistry(t)
	if _, err := r.Register(context.Background(), "  ", schemaV1); !errors.Is(err, types.ErrInvalid) {
		t.Fatalf("empty subject err = %v", err)
	}
	if _, err := r.Register(context.Background(), "order.event", "field id notatype required"); !errors.Is(err, types.ErrInvalid) {
		t.Fatalf("bad type err = %v", err)
	}
	if _, err := r.Register(context.Background(), "order.event", "field id int required\nfield id long required"); !errors.Is(err, types.ErrInvalid) {
		t.Fatalf("dup field err = %v", err)
	}
}

func TestRegisterVersionMonotonic(t *testing.T) {
	r := newTestRegistry(t)
	for i := 1; i <= 3; i++ {
		v, err := r.Register(context.Background(), "user.profile", schemaV1)
		if err != nil {
			t.Fatalf("register %d: %v", i, err)
		}
		if v.Version != i {
			t.Fatalf("version = %d, want %d", v.Version, i)
		}
	}
	list, err := r.List(context.Background(), "user.profile")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("list len = %d, want 3", len(list))
	}
	if list[0].Version != 1 || list[2].Version != 3 {
		t.Fatalf("list order = %d,%d,%d", list[0].Version, list[1].Version, list[2].Version)
	}
}

func TestCompatAcceptsAndRejects(t *testing.T) {
	r := newTestRegistry(t)
	if _, err := r.Register(context.Background(), "order.event", schemaV1); err != nil {
		t.Fatalf("register: %v", err)
	}
	ok, err := r.Compat(context.Background(), "order.event", schemaV2Compat)
	if err != nil {
		t.Fatalf("compat v2: %v", err)
	}
	if !ok.OK {
		t.Fatalf("expected compatible, got %q", ok.Reason)
	}
	bad, err := r.Compat(context.Background(), "order.event", schemaV2Bad)
	if err != nil {
		t.Fatalf("compat bad: %v", err)
	}
	if bad.OK {
		t.Fatalf("expected incompatible (type change), got ok")
	}
	if bad.Reason == "" {
		t.Fatalf("expected reason for incompatible")
	}
	newReq, err := r.Compat(context.Background(), "order.event", schemaV2NewReq)
	if err != nil {
		t.Fatalf("compat newreq: %v", err)
	}
	if newReq.OK {
		t.Fatalf("expected incompatible (new required field), got ok")
	}
}

func TestCompatNoHistoryIsCompatible(t *testing.T) {
	r := newTestRegistry(t)
	res, err := r.Compat(context.Background(), "never.registered", schemaV1)
	if err != nil {
		t.Fatalf("compat empty: %v", err)
	}
	if !res.OK {
		t.Fatalf("expected compatible for empty subject")
	}
}

func TestDeprecateMarksAndLists(t *testing.T) {
	r := newTestRegistry(t)
	if _, err := r.Register(context.Background(), "order.event", schemaV1); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := r.Deprecate(context.Background(), "order.event", 1); err != nil {
		t.Fatalf("deprecate: %v", err)
	}
	got, err := r.Get(context.Background(), "order.event", 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.Deprecated {
		t.Fatalf("expected deprecated")
	}
	if err := r.Deprecate(context.Background(), "order.event", 99); !errors.Is(err, types.ErrNotFound) {
		t.Fatalf("deprecate missing err = %v", err)
	}
}

func TestCanceledContextLeavesNoRecord(t *testing.T) {
	r := newTestRegistry(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := r.Register(ctx, "order.event", schemaV1)
	if !errors.Is(err, types.ErrCanceled) {
		t.Fatalf("err = %v, want ErrCanceled", err)
	}
	list, err := r.List(context.Background(), "order.event")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("expected no records, got %d", len(list))
	}
	// WAL 日志里也不该有该登记的半提交记录。
	recs, err := wal.ReplayFile(r.Journal().Path())
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	for _, rec := range recs {
		if rec.Subject == "order.event" && rec.Op == wal.OpRegister {
			t.Fatalf("found stray register record in wal: %+v", rec)
		}
	}
}

func TestConcurrentRegisterNoRace(t *testing.T) {
	r := newTestRegistry(t)
	const n = 40
	var wg sync.WaitGroup
	errs := make(chan error, n*3)
	wg.Add(n * 3)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			subj := fmt.Sprintf("c.sub%d", i%8)
			if _, err := r.Register(context.Background(), subj, schemaV1); err != nil {
				errs <- err
			}
		}(i)
	}
	// 同时并发读，确保读写在 -race 下安全。
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			_, _ = r.List(context.Background(), fmt.Sprintf("c.sub%d", i%8))
		}(i)
	}
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			_, _ = r.Get(context.Background(), fmt.Sprintf("c.sub%d", i%8), 1)
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent register err: %v", err)
	}
}

func TestRecoveryReplaysWALCommit(t *testing.T) {
	dir := t.TempDir()
	clk := clock.NewStep(time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone()), time.Second)
	r1, err := Open(dir, WithClock(clk))
	if err != nil {
		t.Fatalf("open r1: %v", err)
	}
	if _, err := r1.Register(context.Background(), "order.event", schemaV1); err != nil {
		t.Fatalf("register: %v", err)
	}
	// 直接向 WAL 追加一条尚未落库的登记记录，模拟「WAL 已提交但进程被杀死」。
	parsed, _ := schema.Parse("replay.subject", schemaV1)
	rec, err := r1.Journal().Append(wal.Record{
		Op:          wal.OpRegister,
		Subject:     "replay.subject",
		Version:     1,
		Body:        schemaV1,
		Fingerprint: digest.Sum(parsed),
		Stamp:       clock.Format(clk.Now()),
	})
	if err != nil {
		t.Fatalf("append raw: %v", err)
	}
	_ = rec
	if err := r1.Close(); err != nil {
		t.Fatalf("close r1: %v", err)
	}

	// 重新打开同一目录，重放应使未落库的登记可见。
	r2, err := Open(dir, WithClock(clk))
	if err != nil {
		t.Fatalf("open r2: %v", err)
	}
	defer r2.Close()
	got, err := r2.Get(context.Background(), "replay.subject", 1)
	if err != nil {
		t.Fatalf("get replayed: %v", err)
	}
	if got.Body != schemaV1 {
		t.Fatalf("replayed body mismatch")
	}
	// 原有的登记也仍在。
	old, err := r2.Get(context.Background(), "order.event", 1)
	if err != nil {
		t.Fatalf("get old: %v", err)
	}
	if old.Body != schemaV1 {
		t.Fatalf("old body mismatch")
	}
}

func TestSubjectsPreviewLatest(t *testing.T) {
	r := newTestRegistry(t)
	if _, err := r.Register(context.Background(), "order.event", schemaV1); err != nil {
		t.Fatalf("register: %v", err)
	}
	subs, err := r.Subjects(context.Background())
	if err != nil {
		t.Fatalf("subjects: %v", err)
	}
	if len(subs) != 1 || subs[0].Subject != "order.event" {
		t.Fatalf("subjects = %+v", subs)
	}
	if subs[0].Preview != schemaV1 {
		t.Fatalf("preview = %q, want %q", subs[0].Preview, schemaV1)
	}
}

func TestRecoveryDeprecateReplay(t *testing.T) {
	dir := t.TempDir()
	clk := clock.NewStep(time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone()), time.Second)
	r1, err := Open(dir, WithClock(clk))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := r1.Register(context.Background(), "order.event", schemaV1); err != nil {
		t.Fatalf("register: %v", err)
	}
	// 追加一条未落库的废弃记录，模拟崩溃。
	if _, err := r1.Journal().Append(wal.Record{
		Op:      wal.OpDeprecate,
		Subject: "order.event",
		Version: 1,
		Stamp:   clock.Format(clk.Now()),
	}); err != nil {
		t.Fatalf("append deprecate: %v", err)
	}
	if err := r1.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	r2, err := Open(dir, WithClock(clk))
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer r2.Close()
	got, err := r2.Get(context.Background(), "order.event", 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.Deprecated {
		t.Fatalf("expected replayed deprecate")
	}
}

func TestStatsAfterOperations(t *testing.T) {
	r := newTestRegistry(t)
	if _, err := r.Register(context.Background(), "a", schemaV1); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Register(context.Background(), "a", schemaV1); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Register(context.Background(), "b", schemaV1); err != nil {
		t.Fatal(err)
	}
	s, err := r.Collect(context.Background())
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if s.Subjects != 2 || s.Versions != 3 {
		t.Fatalf("stats = %+v", s)
	}
}
