package main

import (
	"flag"
	"strings"
	"testing"
)

// The recall server serves unauthenticated full-vault search. It must bind
// loopback by default so the index is not reachable from the LAN or tailnet
// (WRI-1513). Exposing all interfaces must be an explicit opt-in.

func TestListenAddrComposesHostPort(t *testing.T) {
	cases := []struct {
		host string
		port int
		want string
	}{
		{"127.0.0.1", 8875, "127.0.0.1:8875"},
		{"0.0.0.0", 8875, "0.0.0.0:8875"},
		{"::1", 8875, "[::1]:8875"},
	}
	for _, c := range cases {
		if got := listenAddr(c.host, c.port); got != c.want {
			t.Errorf("listenAddr(%q, %d) = %q, want %q", c.host, c.port, got, c.want)
		}
	}
}

func TestBindDefaultsToLoopback(t *testing.T) {
	f := flag.Lookup("bind")
	if f == nil {
		t.Fatal("expected a --bind flag to exist")
	}
	if f.DefValue != "127.0.0.1" {
		t.Errorf("--bind default = %q, want 127.0.0.1 (loopback)", f.DefValue)
	}
}

// Regression against the wildcard bind that leaked the vault: the default
// listen address must not expose all interfaces.
func TestDefaultAddrIsNotWildcard(t *testing.T) {
	f := flag.Lookup("bind")
	if f == nil {
		t.Fatal("expected a --bind flag to exist")
	}
	addr := listenAddr(f.DefValue, 8875)
	if strings.HasPrefix(addr, ":") || strings.HasPrefix(addr, "0.0.0.0:") || strings.HasPrefix(addr, "[::]:") {
		t.Errorf("default listen addr %q is wildcard-bound; must be loopback", addr)
	}
}
