//go:build linux || darwin

package daemon

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/multica-ai/multica/server/pkg/agent"
)

const jiuwenSwarmCancelScript = `#!/bin/sh
while IFS= read -r req; do
  printf '%s\n' "$req" >> "$SWARM_REQUESTS"
  id=$(printf '%s\n' "$req" | sed -n 's/.*"id":\([0-9][0-9]*\).*/\1/p')
  case "$req" in
    *'"initialize"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{"agentCapabilities":{"loadSession":true}}}\n' "$id" ;;
    *'"session/new"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{"sessionId":"swarm-test","configOptions":[]}}\n' "$id" ;;
    *'"session/prompt"'*)
      prompt_id=$id
      printf '%s\n' '{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"swarm-test","update":{"sessionUpdate":"tool_call","toolCallId":"call-1","kind":"execute","title":"Running a command","rawInput":{"command":"sleep 120"},"status":"pending"}}}'
      ;;
    *'"session/cancel"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{"stopReason":"cancelled"}}\n' "$prompt_id" ;;
  esac
done
`

// TestJiuwenSwarmCancelledRunIsReportedAsCancelled checks that a stopped JiuwenSwarm run is reported as cancelled instead of an unconfirmed process cleanup, and that the gateway receives the cancel.
func TestJiuwenSwarmCancelledRunIsReportedAsCancelled(t *testing.T) {
	for _, trigger := range []string{"manual", "watchdog"} {
		t.Run(trigger, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			requests := filepath.Join(dir, "requests")
			binary := filepath.Join(dir, "jiuwenswarm-acp")
			if err := os.WriteFile(binary, []byte(jiuwenSwarmCancelScript), 0o700); err != nil {
				t.Fatal(err)
			}
			backend, err := agent.ResolveBackend("jiuwenswarm", agent.Config{
				ExecutablePath: binary, Logger: slog.Default(), Env: map[string]string{"SWARM_REQUESTS": requests},
			})
			if err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			var onTool context.CancelFunc
			want := "idle_watchdog"
			if trigger == "manual" {
				onTool, want = cancel, "cancelled"
			}
			d := newTestDaemon(t)
			d.cfg.AgentIdleWatchdog, d.cfg.AgentToolWatchdog = 3*time.Second, 100*time.Millisecond
			result, _, err := d.executeAndDrain(ctx, cancelPiAtTool{Backend: backend, cancel: onTool}, "test", agent.ExecOptions{
				Cwd: dir, Timeout: 10 * time.Second,
			}, slog.Default(), "jiuwenswarm-cancel", "", new(atomic.Int32))
			if err != nil || result.Status != want {
				t.Fatalf("result=%+v err=%v, want %s", result, err, want)
			}
			data, err := os.ReadFile(requests)
			if err != nil || !strings.Contains(string(data), `"session/cancel"`) {
				t.Fatalf("the gateway did not receive the cancel: %q err=%v", data, err)
			}
		})
	}
}
