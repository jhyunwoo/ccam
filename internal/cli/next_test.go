package cli

import (
	"strings"
	"testing"

	"github.com/jhyunwoo/ccam/internal/config"
)

// --dsp stands for claude's --dangerously-skip-permissions, which then
// appears once, also when it is given after -- as well.
func TestNextDSPSkipsPermissions(t *testing.T) {
	c := newTestCLI(t, map[string]int{"personal": 10, "work": 20})
	cfg, _ := config.Load(c.p.ConfigFile())
	cfg.ClaudeBin = stubClaude
	cfg.Save(c.p.ConfigFile())
	for _, args := range [][]string{
		{"--dry-run", "next", "--auto", "--dsp"},
		{"--dry-run", "next", "--dsp"},
		{"--dry-run", "next", "--auto", "--dsp", "--", "--dangerously-skip-permissions"},
	} {
		out, errOut, code := c.run("", args...)
		if code != 0 || strings.Count(out, "--dangerously-skip-permissions") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if out, _, _ := c.run("", "--dry-run", "next", "--auto"); strings.Contains(out, "--dangerously-skip-permissions") {
		t.Errorf("without --dsp: %q", out)
	}
}
