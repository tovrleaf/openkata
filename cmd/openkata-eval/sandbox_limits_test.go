package main

import (
	"slices"
	"testing"
	"time"
)

// A container must not outlive the run when the process is killed before
// its deferred docker rm: it stops itself and docker removes it.
func TestCreateArgsContainerEndsOnItsOwn(t *testing.T) {
	for _, tt := range []struct {
		timeout int
		sleep   string
	}{{60, "360"}, {0, "600"}} {
		d := &DockerSandbox{Config: SandboxConfig{Image: "img", Timeout: tt.timeout}}
		args := d.createArgs("c", "host")
		if !slices.Contains(args, "--rm") {
			t.Errorf("timeout %d: args %v lack --rm", tt.timeout, args)
		}
		if got := args[len(args)-2:]; got[0] != "sleep" || got[1] != tt.sleep {
			t.Errorf("timeout %d: command = %v, want sleep %s", tt.timeout, got, tt.sleep)
		}
	}
}

func TestRealExecutorStopsAtItsLimit(t *testing.T) {
	start := time.Now()
	_, err := (&realExecutor{limit: 100 * time.Millisecond}).Run("sleep", "5")
	if err == nil {
		t.Fatal("Run() of a command past its limit: want an error")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("Run() returned after %v, want it stopped near the limit", d)
	}
}

func TestNewDockerSandboxLimitsCommands(t *testing.T) {
	d := NewDockerSandbox(SandboxConfig{Timeout: 60})
	if got := d.Executor.(*realExecutor).limit; got != 360*time.Second {
		t.Errorf("limit = %v, want the run timeout plus the margin, 6m0s", got)
	}
}
