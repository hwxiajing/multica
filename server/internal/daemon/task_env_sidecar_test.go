//go:build unix

package daemon

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/multica-ai/multica/server/internal/daemon/execenv"
)

func TestWriteTaskEnvSidecarFiltersMulticaKeys(t *testing.T) {
	dir := t.TempDir()
	env := map[string]string{
		"MULTICA_TOKEN":    "mat_test",
		"MULTICA_AGENT_ID": "agent-1",
		"MULTICA_EMPTY":    "",
		"TMPDIR":           "/tmp/other",
		"PATH":             "/bin",
	}
	writeTaskEnvSidecar(filepath.Join(dir, "work"), env, slog.Default())

	path := filepath.Join(dir, "work", execenv.TaskEnvRelPath)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("sidecar not written: %v", err)
	}
	var stored map[string]string
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatalf("sidecar not json: %v", err)
	}
	if len(stored) != 2 || stored["MULTICA_TOKEN"] != "mat_test" || stored["MULTICA_AGENT_ID"] != "agent-1" {
		t.Fatalf("sidecar = %v, want only the two MULTICA_ entries", stored)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("sidecar stat: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("sidecar perms = %v, want 0600", info.Mode().Perm())
	}
}

func TestWriteTaskEnvSidecarSkipsWhenNothingToWrite(t *testing.T) {
	dir := t.TempDir()
	writeTaskEnvSidecar(filepath.Join(dir, "work"), map[string]string{"PATH": "/bin"}, slog.Default())
	if _, err := os.Stat(filepath.Join(dir, "work", execenv.TaskEnvRelPath)); !os.IsNotExist(err) {
		t.Fatalf("sidecar written for a non-MULTICA env: %v", err)
	}
	writeTaskEnvSidecar("", map[string]string{"MULTICA_TOKEN": "mat_x"}, slog.Default())
}

func TestRemoveTaskEnvSidecar(t *testing.T) {
	dir := t.TempDir()
	writeTaskEnvSidecar(dir, map[string]string{"MULTICA_TOKEN": "mat_x"}, slog.Default())
	path := filepath.Join(dir, execenv.TaskEnvRelPath)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("sidecar not written: %v", err)
	}
	removeTaskEnvSidecar(dir, slog.Default())
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("sidecar not removed: %v", err)
	}
	removeTaskEnvSidecar(dir, slog.Default())
	removeTaskEnvSidecar("", slog.Default())
}

func TestRunTaskTaskEnvSidecarLivesAndEndsWithTheRun(t *testing.T) {
	const report = `pwd > "$SIDECAR_SEEN"
if [ -f .multica/task_env.json ]; then grep -o '"MULTICA_[A-Z_]*"' .multica/task_env.json | sort | tr '\n' ' ' >> "$SIDECAR_SEEN"; fi
`
	const acp = `while IFS= read -r req; do
  id=$(printf '%s' "$req" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
  case "$req" in
    *'"method":"initialize"'*)
      INIT
      ;;
    *'"method":"session/new"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{"sessionId":"sidecar-session"}}\n' "$id" ;;
    *'"method":"session/prompt"'*)
      prompt_id=$id
      PROMPT
      ;;
    *'"method":"session/cancel"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{"stopReason":"cancelled"}}\n' "$prompt_id"; exit 0 ;;
  esac
done
`
	const initialized = `printf '{"jsonrpc":"2.0","id":%s,"result":{"agentCapabilities":{}}}\n' "$id"`
	acpScript := func(init, prompt string) string {
		return "#!/bin/sh\n" + report + strings.NewReplacer("INIT", init, "PROMPT", prompt).Replace(acp)
	}
	const pendingTool = `printf '%s\n' '{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"sidecar-session","update":{"sessionUpdate":"tool_call","toolCallId":"call-1","kind":"execute","title":"Running a command","rawInput":{"command":"sleep 30"},"status":"pending"}}}'`
	for _, tc := range []struct {
		name, provider, script, wantStatus, wantReason string
		wantToken, watchdog                            bool
		timeout                                        time.Duration
	}{
		{name: "completed run", provider: "jiuwenswarm", wantToken: true, wantStatus: "completed",
			script: acpScript(initialized, `printf '{"jsonrpc":"2.0","id":%s,"result":{"stopReason":"end_turn"}}\n' "$id"; exit 0`)},
		{name: "failed run", provider: "jiuwenswarm", wantToken: true, wantStatus: "blocked", wantReason: "agent_error.process_failure",
			script: acpScript(`echo "gateway unreachable" >&2; exit 1`, "")},
		{name: "stopped run", provider: "jiuwenswarm", wantToken: true, watchdog: true, wantStatus: "blocked", wantReason: "idle_watchdog",
			script: acpScript(initialized, pendingTool)},
		{name: "timed-out run", provider: "jiuwenswarm", wantToken: true, timeout: 1500 * time.Millisecond, wantStatus: "blocked", wantReason: "timeout",
			script: acpScript(initialized, "")},
		{name: "other provider", provider: "droid", wantStatus: "completed",
			script: "#!/bin/sh\n" + report + `cat >/dev/null
printf '%s\n' '{"type":"system","subtype":"init","session_id":"fresh-session"}' '{"type":"completion","finalText":"done"}'
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			redirectTestHome(t, t.TempDir())
			t.Setenv("MULTICA_TASK_CONFIG_ROOT", "")
			dir := t.TempDir()
			seen := filepath.Join(dir, "seen")
			fakeBin := filepath.Join(dir, "agent")
			writeTestExecutable(t, fakeBin, []byte(tc.script))
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
			defer srv.Close()
			logger := slog.New(slog.NewTextHandler(&strings.Builder{}, nil))
			d := &Daemon{
				client: NewClient(srv.URL), logger: logger,
				workspaces: make(map[string]*workspaceState), activeEnvRoots: make(map[string]int),
				runtimeIndex: map[string]Runtime{"rt": {ID: "rt", Provider: tc.provider}},
				cfg: Config{WorkspacesRoot: t.TempDir(), AgentTimeout: 10 * time.Second, ServerBaseURL: srv.URL,
					Agents: map[string]AgentEntry{tc.provider: {Path: fakeBin}}},
			}
			if tc.timeout > 0 {
				d.cfg.AgentTimeout = tc.timeout
			}
			if tc.watchdog {
				d.cfg.AgentIdleWatchdog, d.cfg.AgentToolWatchdog = 3*time.Second, 100*time.Millisecond
			}
			task := Task{
				ID: "task-sidecar", WorkspaceID: "ws", RuntimeID: "rt", IssueID: "issue-sidecar",
				AgentID: "agent", AuthToken: "mat_fixture",
				Agent: &AgentData{ID: "agent", Name: "agent", CustomEnv: map[string]string{"SIDECAR_SEEN": seen}},
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			result, _ := d.runTask(ctx, task, tc.provider, 0, logger)
			cancel()
			if result.Status != tc.wantStatus || result.FailureReason != tc.wantReason {
				t.Fatalf("run ended as %s/%s, want %s/%s", result.Status, result.FailureReason, tc.wantStatus, tc.wantReason)
			}

			during, err := os.ReadFile(seen)
			if err != nil {
				t.Fatalf("the agent did not run: %v", err)
			}
			lines := strings.Split(strings.TrimSpace(string(during)), "\n")
			if got := strings.Contains(string(during), "MULTICA_TOKEN"); got != tc.wantToken {
				t.Fatalf("agent saw the task token in the sidecar = %v, want %v: %q", got, tc.wantToken, during)
			}
			if _, err := os.Stat(filepath.Join(lines[0], execenv.TaskEnvRelPath)); !os.IsNotExist(err) {
				t.Fatalf("sidecar still present after the run: %v", err)
			}
		})
	}
}
