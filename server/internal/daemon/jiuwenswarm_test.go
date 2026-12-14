package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestJiuwenSwarmDetectedWithExecutableOverride(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX executable")
	}
	bin := filepath.Join(t.TempDir(), "swarm")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '0.2.9b5\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	redirectTestHome(t, t.TempDir())
	t.Setenv("MULTICA_DAEMON_ID", "11111111-1111-1111-1111-111111111111")
	t.Setenv("MULTICA_JIUWENSWARM_PATH", bin)
	cfg, err := LoadConfig(Overrides{ServerURL: "http://localhost:0", WorkspacesRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Agents["jiuwenswarm"].Path; canonicalExecutablePath(got) != canonicalExecutablePath(bin) {
		t.Fatalf("detected executable = %q, want %q", got, bin)
	}
}

func TestJiuwenSwarmProbeConfirmationAndRecovery(t *testing.T) {
	now := time.Now()
	var state jiuwenSwarmProbeState
	state.observe(now, false, nil)
	state.observe(now.Add(time.Second), false, context.DeadlineExceeded)
	if state.health.Unavailable || !state.health.ObservedAt.Equal(now) {
		t.Fatalf("one timeout changed healthy observation: %+v", state.health)
	}
	state.observe(now.Add(2*time.Second), false, context.DeadlineExceeded)
	if !state.health.Unavailable {
		t.Fatal("two timeouts did not mark Gateway unavailable")
	}
	state.observe(now.Add(3*time.Second), false, nil)
	if state.health.Unavailable || state.failures != 0 {
		t.Fatalf("success did not clear failure: %+v", state)
	}
	state.observe(now.Add(4*time.Second), true, errors.New("gateway unreachable"))
	if !state.health.Unavailable {
		t.Fatal("explicit connection failure did not mark Gateway unavailable")
	}
}
