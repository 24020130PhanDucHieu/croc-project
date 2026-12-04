package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestMain doubles as the child process: when BENCH_CPU_CHILD is set the test
// binary burns about 300 ms of CPU and exits.
func TestMain(m *testing.M) {
	if os.Getenv("BENCH_CPU_CHILD") == "1" {
		deadline := time.Now().Add(300 * time.Millisecond)
		x := 0
		for time.Now().Before(deadline) {
			x++
		}
		_ = x
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestCPUSecondsOfBusyChild(t *testing.T) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "BENCH_CPU_CHILD=1")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	got := cpuSeconds(cmd.ProcessState)
	if got < 0.1 || got > 2 {
		t.Fatalf("cpuSeconds = %.3f, want about 0.3 (between 0.1 and 2)", got)
	}
}

func TestCPUSecondsNilIsZero(t *testing.T) {
	if got := cpuSeconds(nil); got != 0 {
		t.Fatalf("cpuSeconds(nil) = %v, want 0", got)
	}
}
