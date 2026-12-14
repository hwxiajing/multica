package daemon

import (
	"context"
	"encoding/json"
	"time"

	"github.com/multica-ai/multica/server/pkg/agent"
	"github.com/multica-ai/multica/server/pkg/protocol"
)

const jiuwenSwarmProbeInterval = 10 * time.Second

type jiuwenSwarmProbeState struct {
	failures int
	health   *protocol.DaemonGatewayHealth
}

func (state *jiuwenSwarmProbeState) observe(now time.Time, unreachable bool, err error) {
	if err == nil {
		state.failures = 0
		state.health = &protocol.DaemonGatewayHealth{ObservedAt: now}
		return
	}
	state.failures++
	if unreachable || state.failures >= 2 {
		state.health = &protocol.DaemonGatewayHealth{Unavailable: true, ObservedAt: now}
	}
}

func (d *Daemon) jiuwenSwarmHealthLoop(ctx context.Context) {
	probes := make(map[string]jiuwenSwarmProbeState)
	ticker := time.NewTicker(jiuwenSwarmProbeInterval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		probes = d.probeJiuwenSwarmRuntimes(ctx, probes)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (d *Daemon) probeJiuwenSwarmRuntimes(ctx context.Context, previous map[string]jiuwenSwarmProbeState) map[string]jiuwenSwarmProbeState {
	d.mu.Lock()
	var runtimes []Runtime
	for _, runtime := range d.runtimeIndex {
		if runtime.Provider == "jiuwenswarm" {
			runtimes = append(runtimes, runtime)
		}
	}
	d.mu.Unlock()

	probes := make(map[string]jiuwenSwarmProbeState)
	health := make(map[string]*protocol.DaemonGatewayHealth)
	for _, runtime := range runtimes {
		var path string
		var prefix []string
		if runtime.ProfileID != "" {
			spec, ok := d.customProfileLaunchForRuntime(runtime.ID)
			if !ok {
				continue
			}
			path = spec.path
			prefix = agent.FilterLaunchPrefix(runtime.Provider, spec.fixedArgs, d.logger)
		} else if entry, ok := d.agents()[runtime.Provider]; ok {
			path = entry.Path
		}
		if path == "" {
			continue
		}
		// The same command can back runtime rows in multiple workspaces.
		argv, _ := json.Marshal(append([]string{path}, prefix...))
		key := string(argv)
		state, seen := probes[key]
		if !seen {
			state = previous[key]
			unreachable, err := agent.ProbeJiuwenSwarm(ctx, agent.NewCommand(path, prefix))
			if ctx.Err() != nil {
				return previous
			}
			state.observe(time.Now(), unreachable, err)
			probes[key] = state
		}
		health[runtime.ID] = state.health
	}

	d.mu.Lock()
	d.jiuwenSwarmGatewayHealth = health
	d.mu.Unlock()
	return probes
}

func (d *Daemon) heartbeatRequest(runtimeID string) protocol.DaemonHeartbeatRequestPayload {
	d.mu.Lock()
	health := d.jiuwenSwarmGatewayHealth[runtimeID]
	d.mu.Unlock()
	return protocol.DaemonHeartbeatRequestPayload{
		RuntimeID: runtimeID, SupportsBatchImport: true, SupportsQueuedUpdate: true, GatewayHealth: health,
	}
}
