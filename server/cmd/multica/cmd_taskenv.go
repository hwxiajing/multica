package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/multica-ai/multica/server/internal/daemon/execenv"
)

var taskEnvOnce sync.Once

// ensureTaskEnvFromMarkerDir loads the task environment sidecar the first time a daemon-task marker is discovered.
func ensureTaskEnvFromMarkerDir(markerPath string) {
	taskEnvOnce.Do(func() {
		loadTaskEnvFromMarkerDir(markerPath)
	})
}

// loadTaskEnvFromMarkerDir fills the MULTICA_* variables missing from the process environment from the sidecar beside the task marker. Variables already set keep their value, and a missing or unparseable sidecar changes nothing.
func loadTaskEnvFromMarkerDir(markerPath string) {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(markerPath), filepath.Base(execenv.TaskEnvRelPath)))
	if err != nil {
		return
	}
	var env map[string]string
	if json.Unmarshal(data, &env) != nil {
		return
	}
	for key, value := range env {
		if strings.HasPrefix(key, "MULTICA_") && value != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}
