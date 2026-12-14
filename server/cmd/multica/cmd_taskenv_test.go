package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func writeMarkerTree(t *testing.T, sidecarContent string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".multica"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".multica", "daemon_task_context.json"), []byte(`{"managed_by":"multica-daemon-task"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if sidecarContent != "" {
		if err := os.WriteFile(filepath.Join(dir, ".multica", "task_env.json"), []byte(sidecarContent), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, ".multica", "daemon_task_context.json")
}

func TestLoadTaskEnvFillsOnlyMissingVariables(t *testing.T) {
	t.Setenv("MULTICA_TOKEN", "")
	t.Setenv("MULTICA_AGENT_ID", "from-env")
	markerPath := writeMarkerTree(t, `{"MULTICA_TOKEN":"mat_sidecar","MULTICA_AGENT_ID":"from-file","PATH":"/evil"}`)

	loadTaskEnvFromMarkerDir(markerPath)

	if got := os.Getenv("MULTICA_TOKEN"); got != "mat_sidecar" {
		t.Fatalf("MULTICA_TOKEN = %q, want mat_sidecar", got)
	}
	if got := os.Getenv("MULTICA_AGENT_ID"); got != "from-env" {
		t.Fatalf("MULTICA_AGENT_ID = %q, want the env value to win over the sidecar", got)
	}
	if got := os.Getenv("PATH"); got == "/evil" {
		t.Fatal("PATH was overwritten by a non-MULTICA_ sidecar key")
	}
}

func TestLoadTaskEnvTreatsAbsentAndTornSidecarAsNothing(t *testing.T) {
	t.Setenv("MULTICA_TASK_ENV_TEST_TOKEN", "")

	loadTaskEnvFromMarkerDir(writeMarkerTree(t, ""))
	if got := os.Getenv("MULTICA_TASK_ENV_TEST_TOKEN"); got != "" {
		t.Fatalf("absent sidecar filled env: %q", got)
	}

	loadTaskEnvFromMarkerDir(writeMarkerTree(t, `{"MULTICA_TASK_ENV_TEST_TOKEN":"mat_x"`))
	if got := os.Getenv("MULTICA_TASK_ENV_TEST_TOKEN"); got != "" {
		t.Fatalf("torn sidecar filled env: %q", got)
	}
}

func TestHasDaemonTaskContextMarkerLoadsSidecar(t *testing.T) {
	t.Setenv("MULTICA_TOKEN", "")
	reset := func() { taskEnvOnce = sync.Once{} }
	reset()
	defer reset()

	markerPath := writeMarkerTree(t, `{"MULTICA_TOKEN":"mat_marker"}`)
	t.Chdir(filepath.Dir(filepath.Dir(markerPath)))

	if !hasDaemonTaskContextMarker() {
		t.Fatal("marker not discovered")
	}
	if got := os.Getenv("MULTICA_TOKEN"); got != "mat_marker" {
		t.Fatalf("MULTICA_TOKEN = %q, want mat_marker via the marker-discovery load", got)
	}
}
