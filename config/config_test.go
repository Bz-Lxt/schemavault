package config_test

import (
	"testing"

	"github.com/Bz-Lxt/schemavault/config"
)

func TestNormalizeDefaults(t *testing.T) {
	c, err := config.Normalize(config.Config{})
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if c.Dir != "data" || c.Addr != ":8080" {
		t.Fatalf("defaults = %+v", c)
	}
}

func TestNormalizeBadAddr(t *testing.T) {
	for _, addr := range []string{"8080", "noport", "host:port"} {
		if _, err := config.Normalize(config.Config{Addr: addr}); err == nil {
			t.Fatalf("expected error for %q", addr)
		}
	}
}

func TestValidateAddrGood(t *testing.T) {
	for _, a := range []string{":8080", "0.0.0.0:8080", "127.0.0.1:9000", "localhost:1234"} {
		if err := config.ValidateAddr(a); err != nil {
			t.Fatalf("good addr %q rejected: %v", a, err)
		}
	}
}

func TestSplitAddrPort(t *testing.T) {
	if p := config.SplitAddrPort(":8080"); p != "8080" {
		t.Fatalf("port = %q", p)
	}
	if p := config.SplitAddrPort("bad"); p != "" {
		t.Fatalf("bad port = %q", p)
	}
}

func TestPaths(t *testing.T) {
	if d := config.DBPath("/data"); d != "/data/schema.sqlite" {
		t.Fatalf("dbpath = %q", d)
	}
	if w := config.WALPath("/data"); w != "/data/journal.wal" {
		t.Fatalf("walpath = %q", w)
	}
	if d := config.CleanDir(" /data// "); d != "/data" {
		t.Fatalf("cleandir = %q", d)
	}
}

func TestFromEnvOverrides(t *testing.T) {
	t.Setenv("SCHEMAVAULT_DIR", "/envdata")
	t.Setenv("SCHEMAVAULT_ADDR", ":9999")
	t.Setenv("SCHEMAVAULT_PORT", "18112")
	c := config.FromEnv(config.Config{Dir: "d", Addr: ":1", Port: "1"})
	if c.Dir != "/envdata" || c.Addr != ":9999" || c.Port != "18112" {
		t.Fatalf("env override = %+v", c)
	}
}
