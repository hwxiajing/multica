package daemon

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestRunBatchPollerRunsOneJiuwenSwarmTaskAtATime pins the single-lane rule for the built-in JiuwenSwarm runtimes.
func TestRunBatchPollerRunsOneJiuwenSwarmTaskAtATime(t *testing.T) {
	t.Parallel()

	first := Task{ID: "jw-1", RuntimeID: "jw-a", ChatSessionID: "chat-1", AgentID: "agent-1", Agent: &AgentData{Name: "bot"}}
	second := Task{ID: "jw-2", RuntimeID: "jw-b", ChatSessionID: "chat-2", AgentID: "agent-2", Agent: &AgentData{Name: "bot-2"}}
	other := Task{ID: "other-1", RuntimeID: "other", IssueID: "issue-1", AgentID: "agent-3", Agent: &AgentData{Name: "codex"}}

	var mu sync.Mutex
	var order []string
	var violations []string
	var servedFirst, servedSecond, servedOther bool
	var claims, raced, busyLaneClaims, idleLaneClaims int
	laneAtStart := map[string]int64{}
	finishFirst := make(chan struct{})
	changed := make(chan struct{}, 1)
	signal := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	hasEntry := func(entry string) bool {
		mu.Lock()
		defer mu.Unlock()
		return containsEntry(order, entry)
	}
	var d *Daemon
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.HasSuffix(r.URL.Path, "/api/daemon/tasks/claim") {
			_, _ = w.Write([]byte(`{}`))
			return
		}
		var req struct {
			RuntimeIDs []string `json:"runtime_ids"`
			MaxTasks   int      `json:"max_tasks"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode claim body: %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		claims++
		named := map[string]bool{}
		for _, id := range req.RuntimeIDs {
			named[id] = true
		}
		namesLane := named["jw-a"] || named["jw-b"]
		busy := d.jiuwenSwarmTasks.Load() > 0
		if busy {
			busyLaneClaims++
			if namesLane {
				violations = append(violations, "a claim named a JiuwenSwarm runtime while one of its tasks was running")
			}
			if req.MaxTasks < 2 {
				violations = append(violations, "a claim that cannot take JiuwenSwarm work was throttled")
			}
		} else {
			idleLaneClaims++
			if namesLane {
				if req.MaxTasks != 1 {
					violations = append(violations, "a claim naming a JiuwenSwarm runtime asked for more than one task")
				}
				if !named["jw-b"] || !named["other"] {
					violations = append(violations, "a claim naming a JiuwenSwarm runtime left another runtime out")
				}
			} else {
				raced++
			}
		}
		var tasks []Task
		switch {
		case !busy && named["jw-a"] && !servedFirst:
			servedFirst = true
			tasks = []Task{first}
		case busy && named["other"] && !servedOther && containsEntry(order, "start "+first.ID):
			servedOther = true
			tasks = []Task{other}
		case !busy && named["jw-b"] && !servedSecond:
			servedSecond = true
			tasks = []Task{second}
		}
		signal()
		_ = json.NewEncoder(w).Encode(map[string]any{"tasks": tasks})
	}))
	t.Cleanup(srv.Close)

	d = New(Config{ServerBaseURL: srv.URL, DaemonID: "daemon", WorkspacesRoot: t.TempDir(), PollInterval: 5 * time.Millisecond, MaxConcurrentTasks: 4},
		slog.New(slog.NewTextHandler(noopWriter{}, nil)))
	d.workspaces["ws"] = &workspaceState{workspaceID: "ws", runtimeIDs: []string{"jw-a", "jw-b", "other"}}
	d.runtimeIndex["jw-a"] = Runtime{ID: "jw-a", Provider: "jiuwenswarm"}
	d.runtimeIndex["jw-b"] = Runtime{ID: "jw-b", Provider: "jiuwenswarm"}
	d.runtimeIndex["other"] = Runtime{ID: "other", Provider: "codex"}
	d.cancelPollInterval = time.Hour

	d.runner = taskRunnerFunc(func(ctx context.Context, task Task, _ string, _ int, _ *slog.Logger) (TaskResult, error) {
		mu.Lock()
		order = append(order, "start "+task.ID)
		laneAtStart[task.ID] = d.jiuwenSwarmTasks.Load()
		mu.Unlock()
		if task.ID == first.ID {
			signal()
			select {
			case <-finishFirst:
			case <-ctx.Done():
				return TaskResult{Status: "cancelled"}, ctx.Err()
			}
		}
		mu.Lock()
		order = append(order, "end "+task.ID)
		mu.Unlock()
		signal()
		return TaskResult{Status: "completed"}, nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	var taskWG sync.WaitGroup
	sem := newTaskSlotSemaphore(4)
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		d.runBatchPoller(ctx, ctx, sem, make(chan struct{}, 1), &taskWG)
	}()
	t.Cleanup(func() {
		cancel()
		taskWG.Wait()
		<-pollDone
	})

	waitForLaneState(t, changed, "the first JiuwenSwarm task", func() bool { return hasEntry("start " + first.ID) })
	waitForLaneState(t, changed, "the other runtime's task during the first JiuwenSwarm task", func() bool {
		return hasEntry("end " + other.ID)
	})
	waitForLaneState(t, changed, "claim cycles against the busy lane", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return busyLaneClaims >= 3
	})

	close(finishFirst)
	waitForLaneState(t, changed, "the second JiuwenSwarm task", func() bool { return hasEntry("end " + second.ID) })
	cancel()
	taskWG.Wait()
	<-pollDone

	mu.Lock()
	defer mu.Unlock()
	want := []string{
		"start " + first.ID, "start " + other.ID, "end " + other.ID, "end " + first.ID,
		"start " + second.ID, "end " + second.ID,
	}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
	for _, id := range []string{first.ID, other.ID, second.ID} {
		if got := laneAtStart[id]; got != 1 {
			t.Fatalf("JiuwenSwarm tasks counted when %s started = %d, want 1", id, got)
		}
	}
	if len(violations) > 0 {
		t.Fatalf("claim violations: %v", violations)
	}
	if idleLaneClaims < 2 {
		t.Fatalf("claims issued while the lane was idle = %d, want at least 2 (before each JiuwenSwarm task)", idleLaneClaims)
	}
	if raced > 2 {
		t.Fatalf("claims that left the JiuwenSwarm runtimes out while the lane was idle = %d, want at most 2", raced)
	}
	if got := d.jiuwenSwarmTasks.Load(); got != 0 {
		t.Fatalf("JiuwenSwarm tasks counted after everything finished = %d, want 0", got)
	}
	if claims < 3 {
		t.Fatalf("claims = %d, want at least 3", claims)
	}
}

// TestRunBatchPollerClaimsNothingWhileJiuwenSwarmTaskRuns covers a daemon whose only runtime is a JiuwenSwarm one.
func TestRunBatchPollerClaimsNothingWhileJiuwenSwarmTaskRuns(t *testing.T) {
	t.Parallel()

	first := Task{ID: "jw-1", RuntimeID: "jw", ChatSessionID: "chat-1", AgentID: "agent-1", Agent: &AgentData{Name: "bot"}}
	second := Task{ID: "jw-2", RuntimeID: "jw", ChatSessionID: "chat-2", AgentID: "agent-1", Agent: &AgentData{Name: "bot"}}

	var mu sync.Mutex
	var order []string
	var servedFirst, servedSecond bool
	var claims, claimsAtSecond int
	finishFirst := make(chan struct{})
	changed := make(chan struct{}, 1)
	signal := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.HasSuffix(r.URL.Path, "/api/daemon/tasks/claim") {
			_, _ = w.Write([]byte(`{}`))
			return
		}
		mu.Lock()
		defer mu.Unlock()
		claims++
		var tasks []Task
		switch {
		case !servedFirst:
			servedFirst = true
			tasks = []Task{first}
		case !servedSecond:
			servedSecond = true
			claimsAtSecond = claims
			tasks = []Task{second}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tasks": tasks})
	}))
	t.Cleanup(srv.Close)

	d := New(Config{ServerBaseURL: srv.URL, DaemonID: "daemon", WorkspacesRoot: t.TempDir(), PollInterval: time.Hour, MaxConcurrentTasks: 4},
		slog.New(slog.NewTextHandler(noopWriter{}, nil)))
	d.workspaces["ws"] = &workspaceState{workspaceID: "ws", runtimeIDs: []string{"jw"}}
	d.runtimeIndex["jw"] = Runtime{ID: "jw", Provider: "jiuwenswarm"}
	d.cancelPollInterval = time.Hour

	d.runner = taskRunnerFunc(func(ctx context.Context, task Task, _ string, _ int, _ *slog.Logger) (TaskResult, error) {
		mu.Lock()
		order = append(order, "start "+task.ID)
		mu.Unlock()
		if task.ID == first.ID {
			signal()
			select {
			case <-finishFirst:
			case <-ctx.Done():
				return TaskResult{Status: "cancelled"}, ctx.Err()
			}
		}
		mu.Lock()
		order = append(order, "end "+task.ID)
		mu.Unlock()
		signal()
		return TaskResult{Status: "completed"}, nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	var taskWG sync.WaitGroup
	sem := newTaskSlotSemaphore(4)
	wakeup := make(chan struct{}, 1)
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		d.runBatchPoller(ctx, ctx, sem, wakeup, &taskWG)
	}()
	t.Cleanup(func() {
		cancel()
		taskWG.Wait()
		<-pollDone
	})

	hasEntry := func(entry string) bool {
		mu.Lock()
		defer mu.Unlock()
		return containsEntry(order, entry)
	}
	waitForLaneState(t, changed, "the first JiuwenSwarm task", func() bool { return hasEntry("start " + first.ID) })
	for range 3 {
		signalPollerWakeup(wakeup)
		waitForLaneWakeupTaken(t, wakeup)
	}

	close(finishFirst)
	waitForLaneState(t, changed, "the second JiuwenSwarm task", func() bool { return hasEntry("end " + second.ID) })
	cancel()
	taskWG.Wait()
	<-pollDone

	mu.Lock()
	defer mu.Unlock()
	want := []string{"start " + first.ID, "end " + first.ID, "start " + second.ID, "end " + second.ID}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
	if claimsAtSecond != 2 {
		t.Fatalf("claims received when the second task was handed out = %d, want 2 (the first claim took the first task, none followed while it ran)", claimsAtSecond)
	}
	if got := d.jiuwenSwarmTasks.Load(); got != 0 {
		t.Fatalf("JiuwenSwarm tasks counted after everything finished = %d, want 0", got)
	}
}

// TestJiuwenSwarmRuntimeIDsCoversBuiltInRuntimesOnly covers which runtimes share the JiuwenSwarm lane.
func TestJiuwenSwarmRuntimeIDsCoversBuiltInRuntimesOnly(t *testing.T) {
	t.Parallel()

	d := New(Config{}, slog.New(slog.NewTextHandler(noopWriter{}, nil)))
	d.runtimeIndex["jw-a"] = Runtime{ID: "jw-a", Provider: "jiuwenswarm"}
	d.runtimeIndex["jw-b"] = Runtime{ID: "jw-b", Provider: "jiuwenswarm"}
	d.runtimeIndex["custom"] = Runtime{ID: "custom", Provider: "jiuwenswarm", ProfileID: "profile-jw"}
	d.runtimeIndex["codex"] = Runtime{ID: "codex", Provider: "codex"}

	ids := d.jiuwenSwarmRuntimeIDs()
	if len(ids) != 2 {
		t.Fatalf("JiuwenSwarm runtimes = %v, want the two built-in ones", ids)
	}
	for _, id := range []string{"jw-a", "jw-b"} {
		if _, ok := ids[id]; !ok {
			t.Fatalf("JiuwenSwarm runtimes %v lack %s", ids, id)
		}
	}
}

// TestWithoutRuntimes covers dropping runtime IDs from a claim's runtime list.
func TestWithoutRuntimes(t *testing.T) {
	t.Parallel()

	got := withoutRuntimes([]string{"a", "b", "c"}, map[string]struct{}{"b": {}})
	if len(got) != 2 || got[0] != "a" || got[1] != "c" {
		t.Fatalf("withoutRuntimes = %v, want [a c]", got)
	}
	if got := withoutRuntimes([]string{"b"}, map[string]struct{}{"b": {}}); got == nil || len(got) != 0 {
		t.Fatalf("withoutRuntimes = %v, want an empty non-nil slice", got)
	}
}

// containsEntry reports whether entries holds entry.
func containsEntry(entries []string, entry string) bool {
	for _, e := range entries {
		if e == entry {
			return true
		}
	}
	return false
}

// waitForLaneState returns once done holds, failing the test if no state change announces it in time.
func waitForLaneState(t *testing.T, changed <-chan struct{}, what string, done func() bool) {
	t.Helper()
	for !done() {
		select {
		case <-changed:
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// waitForLaneWakeupTaken returns once the poller has received the pending wakeup, so that it has passed a claim decision.
func waitForLaneWakeupTaken(t *testing.T, wakeup chan struct{}) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for len(wakeup) > 0 {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the poller to take a wakeup")
		}
		runtime.Gosched()
	}
}
