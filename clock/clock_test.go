package clock_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/schemavault/clock"
)

func TestBeijingNowShanghai(t *testing.T) {
	now := clock.Beijing{}.Now()
	if loc := now.Location(); loc.String() != "CST" {
		t.Fatalf("location = %q", loc)
	}
	_, off := now.Zone()
	if off != 8*3600 {
		t.Fatalf("offset = %d", off)
	}
}

func TestFixedClock(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone())
	f := clock.Fixed{T: t0}
	if got := f.Now(); !got.Equal(t0) {
		t.Fatalf("fixed = %v want %v", got, t0)
	}
}

func TestStepAdvances(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone())
	s := clock.NewStep(start, time.Second)
	a := s.Now()
	b := s.Now()
	if !a.Equal(start) {
		t.Fatalf("first = %v want %v", a, start)
	}
	if !b.Equal(start.Add(time.Second)) {
		t.Fatalf("second = %v want %v", b, start.Add(time.Second))
	}
	if s.Peek().Equal(start.Add(2 * time.Second)) {
		// Peek 不应推进状态，下一次 Now 仍是 start+2s。
	}
	c := s.Now()
	if !c.Equal(start.Add(2 * time.Second)) {
		t.Fatalf("third = %v want %v", c, start.Add(2*time.Second))
	}
}

func TestFormatParseRoundTrip(t *testing.T) {
	t0 := time.Date(2026, 8, 19, 5, 54, 52, 0, clock.Zone())
	s := clock.Format(t0)
	if s != "2026-08-19 05:54:52" {
		t.Fatalf("format = %q", s)
	}
	got, err := clock.Parse(s)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !got.Equal(t0) {
		t.Fatalf("parse = %v want %v", got, t0)
	}
	if clock.Format(time.Time{}) != "" {
		t.Fatalf("zero should format empty")
	}
	if v, err := clock.Parse(""); err != nil || !v.IsZero() {
		t.Fatalf("parse empty = %v %v", v, err)
	}
}

func TestAddSecondsAndSince(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone())
	got := clock.AddSeconds(t0, 30)
	if got.Sub(t0) != 30*time.Second {
		t.Fatalf("addseconds = %v", got)
	}
	if d := clock.Since(t0.Add(10*time.Second), t0); d != 10*time.Second {
		t.Fatalf("since = %v", d)
	}
	if d := clock.Since(time.Time{}, t0); d != 0 {
		t.Fatalf("since zero = %v", d)
	}
}

func TestZone(t *testing.T) {
	z := clock.Zone()
	if z.String() != "CST" {
		t.Fatalf("zone name = %q", z)
	}
	if _, off := time.Date(2026, 1, 1, 0, 0, 0, 0, z).Zone(); off != 8*3600 {
		t.Fatalf("zone offset = %d", off)
	}
	if clock.NowBeijing().Location().String() != "CST" {
		t.Fatalf("nowbeijing location wrong")
	}
	if pt := clock.ParseOrNow("not-a-time"); pt.Location().String() != "CST" {
		t.Fatalf("parseOrNow fallback wrong")
	}
}
