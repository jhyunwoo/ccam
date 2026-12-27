package e2e

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// ccam config changes config.toml. An account with auto off gets no turn
// from ccam next, but runs when it is named.
func TestConfigAndAutoOff(t *testing.T) {
	h := newHarness(t)
	h.addAccounts()
	h.ok("ccam", "personal")
	h.called()
	if out := h.ok("ccam", "config", "set", "work.auto", "false"); out != "✓ work.auto = false\n" {
		t.Fatalf("config set: %q", out)
	}
	raw, _ := os.ReadFile(filepath.Join(h.home, "config", "config.toml"))
	if !strings.Contains(string(raw), "skip_auto = true") {
		t.Fatalf("config.toml:\n%s", raw)
	}
	if out := h.ok("ccam", "config", "get", "work.auto"); out != "false\n" {
		t.Fatalf("config get: %q", out)
	}
	if out := h.ok("ccam", "list"); !strings.Contains(out, "Auto") || !strings.Contains(out, "off") {
		t.Fatalf("list:\n%s", out)
	}
	r := h.run("", nil, "ccam", "next", "--", "-p", "hi")
	if r.code == 0 || !strings.Contains(r.stderr, "work is left out of automatic choice (`ccam config set work.auto true` puts work back)") {
		t.Fatalf("next with the only other account left out: %+v", r)
	}
	if _, err := os.Stat(h.log); err == nil {
		t.Fatal("claude ran")
	}
	h.ok("ccam", "work", "-p", "hi")
	if dir, args := h.called(); dir != h.profileDir("work") || !reflect.DeepEqual(args, []string{"-p", "hi"}) {
		t.Fatalf("naming the account: %s %q", dir, args)
	}
	h.ok("ccam", "config", "unset", "work.auto")
	time.Sleep(1100 * time.Millisecond) // last-used has 1 s resolution
	h.ok("ccam", "personal")
	h.called()
	h.ok("ccam", "next", "--", "-p", "hi")
	if dir, _ := h.called(); dir != h.profileDir("work") {
		t.Fatalf("next with auto on again: %s", dir)
	}
	// A value that cannot work changes nothing.
	r = h.run("", nil, "ccam", "config", "set", "auto_max_usage", "500")
	if r.code == 0 || !strings.Contains(r.stderr, "1 to 100") {
		t.Fatalf("auto_max_usage 500: %+v", r)
	}
	if out := h.ok("ccam", "config", "path"); strings.TrimSpace(out) != filepath.Join(h.home, "config", "config.toml") {
		t.Fatalf("config path: %q", out)
	}
}
