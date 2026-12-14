//go:build !windows

package agent

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func startFakeJiuwenSwarmWithScript(t *testing.T, script, recordPath string) *Session {
	t.Helper()

	fakePath := filepath.Join(t.TempDir(), jiuwenSwarmBinary)
	writeTestExecutable(t, fakePath, []byte(script))

	backend, err := New("jiuwenswarm", Config{ExecutablePath: fakePath, Logger: slog.Default()})
	if err != nil {
		t.Fatalf("new jiuwenswarm backend: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	session, err := backend.Execute(ctx, "prompt-ignored", ExecOptions{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	go func() {
		for range session.Messages {
		}
	}()
	return session
}

func startFakeJiuwenSwarm(t *testing.T) (*Session, string) {
	t.Helper()

	recordPath := filepath.Join(t.TempDir(), "frames.jsonl")
	return startFakeJiuwenSwarmWithScript(t, fakeACPRecordingScript(recordPath, "ses_new", `{}`), recordPath), recordPath
}

// TestJiuwenSwarmInitializeDoesNotClaimTerminal checks that initialize does not offer a client terminal, so commands run with the gateway's own bash tool.
func TestJiuwenSwarmInitializeDoesNotClaimTerminal(t *testing.T) {
	t.Parallel()

	session, recordPath := startFakeJiuwenSwarm(t)
	select {
	case <-session.Result:
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for result")
	}

	initFrame := findRecordedFrame(t, recordPath, "initialize")
	initParams := initFrame["params"].(map[string]any)
	capabilities := initParams["clientCapabilities"].(map[string]any)
	if capabilities["terminal"] == true {
		t.Fatalf("initialize.clientCapabilities.terminal = %#v, want a value other than true", capabilities["terminal"])
	}
}

// TestJiuwenSwarmCompletedRunPublishesTerminalBoundary checks that a completed run is already decided when its result reaches the daemon.
func TestJiuwenSwarmCompletedRunPublishesTerminalBoundary(t *testing.T) {
	t.Parallel()

	session, _ := startFakeJiuwenSwarm(t)
	select {
	case result := <-session.Result:
		if result.Status != "completed" || session.TerminalObserved == nil || !session.TerminalObserved() {
			t.Fatalf("result = %+v, terminal boundary offered = %v", result, session.TerminalObserved != nil)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for result")
	}
}

// TestJiuwenSwarmWaitsForGatewayReset checks that a session is created only after the gateway has had time to replace the previous connection's agent.
func TestJiuwenSwarmWaitsForGatewayReset(t *testing.T) {
	t.Parallel()

	recordPath := filepath.Join(t.TempDir(), "frames.jsonl")
	script := strings.NewReplacer(
		`      printf '{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":1,"agentCapabilities":{}}}\n' "$id"`,
		`      (sleep 0.6; touch "$RECORD_PATH.ready") &
      printf '{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":1,"agentCapabilities":{}}}\n' "$id"`,
		`      printf '{"jsonrpc":"2.0","id":%s,"result":{"sessionId":"ses_new"}}\n' "$id"`,
		`      if [ -f "$RECORD_PATH.ready" ]; then printf '{"jsonrpc":"2.0","id":%s,"result":{"sessionId":"ses_new"}}\n' "$id"; else printf '{"jsonrpc":"2.0","id":%s,"error":{"code":-32603,"message":"session assembler is closing"}}\n' "$id"; fi`,
	).Replace(fakeACPRecordingScript(recordPath, "ses_new", `{}`))

	session := startFakeJiuwenSwarmWithScript(t, script, recordPath)
	select {
	case result := <-session.Result:
		if result.Status != "completed" {
			t.Fatalf("result = %+v", result)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for result")
	}
}

// TestJiuwenSwarmRejectedPromptCancelsTheSession checks that a prompt the gateway refuses during its reset ends the run with that error after the session is cancelled.
func TestJiuwenSwarmRejectedPromptCancelsTheSession(t *testing.T) {
	t.Parallel()

	const answer = `      printf '{"jsonrpc":"2.0","id":%s,"result":{"stopReason":"end_turn"}}\n' "$id"
      exit 0`
	const refused = `      printf '{"jsonrpc":"2.0","id":%s,"error":{"code":-32603,"message":"session assembler is closing"}}\n' "$id"`
	recordPath := filepath.Join(t.TempDir(), "frames.jsonl")
	script := strings.Replace(fakeACPRecordingScript(recordPath, "ses_new", `{}`), answer, refused, 1)

	session := startFakeJiuwenSwarmWithScript(t, script, recordPath)
	select {
	case result := <-session.Result:
		if result.Status != "failed" || !strings.Contains(result.Error, "session assembler is closing") {
			t.Fatalf("result = %+v", result)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for result")
	}
	data, err := os.ReadFile(recordPath)
	if err != nil || !strings.Contains(string(data), `"session/cancel"`) {
		t.Fatalf("the session was not cancelled before the run ended: %q err=%v", data, err)
	}
}
