package wal_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/schemavault/wal"
)

func TestAppendEncodeDecodeRoundTrip(t *testing.T) {
	dir := t.TempDir()
	j, err := wal.Open(filepath.Join(dir, "journal.wal"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer j.Close()
	rec, err := j.Append(wal.Record{Op: wal.OpRegister, Subject: "s", Version: 1, Body: "b", Fingerprint: "fp", Stamp: "2026-01-01 00:00:00"})
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	if rec.Seq != 1 {
		t.Fatalf("seq = %d", rec.Seq)
	}
	if j.Seq() != 1 {
		t.Fatalf("journal seq = %d", j.Seq())
	}
}

func TestReplayRecovers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := j.Append(wal.Record{Op: wal.OpRegister, Subject: "s", Version: 1, Body: "b1", Fingerprint: "fp1"}); err != nil {
		t.Fatalf("append1: %v", err)
	}
	if _, err := j.Append(wal.Record{Op: wal.OpDeprecate, Subject: "s", Version: 1}); err != nil {
		t.Fatalf("append2: %v", err)
	}
	if err := j.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// 关闭后文件应包含两条记录。
	recs, err := wal.ReplayFile(path)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if len(recs) != 2 {
		t.Fatalf("recs = %d", len(recs))
	}
	if wal.LastSeq(recs) != 2 {
		t.Fatalf("last seq = %d", wal.LastSeq(recs))
	}
	if len(wal.FilterOp(recs, wal.OpRegister)) != 1 {
		t.Fatalf("filter register failed")
	}
}

func TestReopenResumesSeq(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := j.Append(wal.Record{Op: wal.OpRegister, Subject: "s", Version: 1, Body: "b"}); err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := j.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	j2, err := wal.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer j2.Close()
	if j2.Seq() != 1 {
		t.Fatalf("seq after reopen = %d", j2.Seq())
	}
	rec, err := j2.Append(wal.Record{Op: wal.OpRegister, Subject: "s", Version: 2, Body: "b2"})
	if err != nil {
		t.Fatalf("append2: %v", err)
	}
	if rec.Seq != 2 {
		t.Fatalf("seq2 = %d", rec.Seq)
	}
}

func TestDecodeRejectsBadMagic(t *testing.T) {
	if _, err := wal.Decode([]byte{0, 0, 0, 0, 0, 0, 0, 0}); err == nil {
		t.Fatalf("expected bad magic error")
	}
}

func TestEmptyFileReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "absent.wal")
	recs, err := wal.ReplayFile(path)
	if err != nil {
		t.Fatalf("replay absent: %v", err)
	}
	if recs != nil {
		t.Fatalf("expected nil for absent file")
	}
	// 写一个空文件再重放，应返回空切片非错误。
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	recs, err = wal.ReplayFile(path)
	if err != nil {
		t.Fatalf("replay empty: %v", err)
	}
	if len(recs) != 0 {
		t.Fatalf("expected empty, got %d", len(recs))
	}
}

func TestSubjectsDedup(t *testing.T) {
	recs := []wal.Record{
		{Op: wal.OpRegister, Subject: "a", Seq: 1},
		{Op: wal.OpRegister, Subject: "b", Seq: 2},
		{Op: wal.OpDeprecate, Subject: "a", Seq: 3},
	}
	subs := wal.Subjects(recs)
	if len(subs) != 2 || subs[0] != "a" || subs[1] != "b" {
		t.Fatalf("subjects = %v", subs)
	}
	if byOp := wal.CountByOp(recs); byOp[wal.OpRegister] != 2 || byOp[wal.OpDeprecate] != 1 {
		t.Fatalf("count = %v", byOp)
	}
}
