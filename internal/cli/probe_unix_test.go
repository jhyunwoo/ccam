//go:build !windows

package cli

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// A probe given up (its time over, Ctrl+C in --watch) asks Claude Code to
// end: on SIGTERM it finishes saving a token renewal it has started, which a
// SIGKILL would cut off.
func TestProbeLetsClaudeCodeFinish(t *testing.T) {
	c := newTestCLI(t, nil)
	dir := t.TempDir()
	saved, ready := filepath.Join(dir, "saved"), filepath.Join(dir, "ready")
	fake := filepath.Join(dir, "claude")
	script := "#!/bin/sh\ntrap 'sleep 1; echo renewed > \"" + saved + "\"; exit 143' TERM\n: > \"" + ready + "\"\nwhile :; do sleep 0.1; done\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	// The probe is given up once the fake has set its trap: on a busy
	// machine a fixed time could end before the shell got that far.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	gaveUp := make(chan time.Time, 1)
	go func() {
		for !fileThere(ready) && ctx.Err() == nil {
			time.Sleep(10 * time.Millisecond)
		}
		gaveUp <- time.Now()
		cancel()
	}()
	claudeProbe(&env{paths: c.p}, &config.Config{ClaudeBin: fake})(ctx, usage.Account{Name: "work", Dir: c.p.ProfileDir("work")})
	start := <-gaveUp
	if !fileThere(saved) {
		t.Fatalf("Claude Code was stopped before it could finish (after %v)", time.Since(start))
	}
	if took := time.Since(start); took > probeExitWait+2*time.Second {
		t.Fatalf("took %v", took)
	}
}

// The terminal sends Ctrl+C to every process of ccam's group. The probe has a
// group of its own, so only ccam ends it, after the time a renewal gets.
func TestProbeIsOutOfReachOfCtrlC(t *testing.T) {
	c := newTestCLI(t, nil)
	fake := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexec ps -o pgid= -p $$\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := claudeProbe(&env{paths: c.p}, &config.Config{ClaudeBin: fake})(context.Background(), usage.Account{Name: "work", Dir: c.p.ProfileDir("work")})
	pgid, perr := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || perr != nil || pgid == syscall.Getpgrp() {
		t.Fatalf("the probe's group is %q, ccam's %d (%v)", out, syscall.Getpgrp(), err)
	}
}
