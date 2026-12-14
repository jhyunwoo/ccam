package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jhyunwoo/ccam/internal/launcher"
)

// stubHc replaces herdrRun with one that records every call (bin first, then
// the args) and answers each with what answer says of its args.
func stubHc(t *testing.T, answer func(args []string) (string, error)) *[][]string {
	t.Helper()
	var got [][]string
	old := herdrRun
	herdrRun = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		got = append(got, append([]string{bin}, args...))
		out, err := answer(args)
		return []byte(out), err
	}
	t.Cleanup(func() { herdrRun = old })
	return &got
}

// stubHcPause makes hcHost.wait's pause instant and records how long it was
// asked to be.
func stubHcPause(t *testing.T) *[]time.Duration {
	t.Helper()
	var got []time.Duration
	old := hcPause
	hcPause = func(_ context.Context, d time.Duration) { got = append(got, d) }
	t.Cleanup(func() { hcPause = old })
	return &got
}

// hcTerm is what `hc get --json` prints of a Claude Code terminal: state is
// "live" or "finished", status the app's state ("" for no status at all).
func hcTerm(state, status string) string {
	if status == "" {
		return `{"address":"t5","name":"c3","state":"` + state + `","status":null}`
	}
	return `{"address":"t5","name":"c3","state":"` + state + `","status":{"app":"claude-code","state":"` + status + `","kind":null,"msg":""}}`
}

func TestHcWorkerName(t *testing.T) {
	long := strings.Repeat("a", 32)
	taken := []string{long}
	for n := 2; n <= 9; n++ {
		taken = append(taken, long[:30]+"-"+string(rune('0'+n)))
	}
	for _, tt := range []struct {
		name    string
		account string
		live    []string
		want    string
	}{
		{"free", "c3", nil, "c3"},
		{"taken", "c3", []string{"c3"}, "c3-2"},
		{"the second is taken too", "c3", []string{"c3", "c3-2"}, "c3-3"},
		{"other names are no hindrance", "c3", []string{"c4", "c3-2", "x"}, "c3"},
		{"32 bytes, free", long, nil, long},
		{"32 bytes, taken: the account is cut, not the suffix", long, []string{long}, long[:30] + "-2"},
		{"a longer suffix cuts the account more", long, taken, long[:29] + "-10"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := hcWorkerName(tt.account, tt.live)
			if got != tt.want || len(got) > 32 {
				t.Fatalf("got %q (%d bytes), want %q", got, len(got), tt.want)
			}
		})
	}
}

func TestHcEnvArgs(t *testing.T) {
	for _, tt := range []struct {
		name    string
		environ []string
		want    []string
	}{
		{"unset ones first, then the set ones, in order; nothing else",
			[]string{"CCAM_HOME=/h", "XDG_DATA_HOME=/d", "PATH=/x", "SECRET=s"},
			[]string{"-u", "XDG_CONFIG_HOME", "-u", "XDG_STATE_HOME", "-u", "XDG_CACHE_HOME", "CCAM_HOME=/h", "XDG_DATA_HOME=/d"}},
		{"none set",
			[]string{"PATH=/x"},
			[]string{"-u", "CCAM_HOME", "-u", "XDG_CONFIG_HOME", "-u", "XDG_DATA_HOME", "-u", "XDG_STATE_HOME", "-u", "XDG_CACHE_HOME"}},
		{"all set, listed in another order",
			[]string{"XDG_CACHE_HOME=/e", "XDG_STATE_HOME=/s", "XDG_DATA_HOME=/d", "XDG_CONFIG_HOME=/c", "CCAM_HOME=/h"},
			[]string{"CCAM_HOME=/h", "XDG_CONFIG_HOME=/c", "XDG_DATA_HOME=/d", "XDG_STATE_HOME=/s", "XDG_CACHE_HOME=/e"}},
		{"a value keeps its =",
			[]string{"CCAM_HOME=/a=b"},
			[]string{"-u", "XDG_CONFIG_HOME", "-u", "XDG_DATA_HOME", "-u", "XDG_STATE_HOME", "-u", "XDG_CACHE_HOME", "CCAM_HOME=/a=b"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := hcEnvArgs(tt.environ); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// The worker has the caller's environment, except for what belongs to the
// terminal it runs in (its own values) and what marks a Claude Code session
// or an agent (neither's).
func TestWorkerEnviron(t *testing.T) {
	caller := []string{
		"PATH=/c", "ANTHROPIC_BASE_URL=u", "HCX=1", "HC_TERMINAL_ID=t1", "OSC7577_TOKEN=a", "TERM=x",
		"TERM_PROGRAM=iTerm", "TERM_PROGRAM_VERSION=3", "COLORTERM=truecolor",
		"CLAUDE_PID=9", "CCAM_AGENT=1", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=s", "CLAUDE_CODE_ENTRYPOINT=cli",
		"CCAM_PROFILE=work", "CCAM_RELAY=2:5",
	}
	own := []string{
		"PATH=/o", "HOME=/home/o", "HC_TERMINAL_ID=t2", "HC_SCOPE=s", "OSC7577_TOKEN=b", "TERM=y", "TERM_PROGRAM=ghostty",
		"CLAUDECODE=1", "CCAM_PROFILE=other",
	}
	want := []string{"PATH=/c", "ANTHROPIC_BASE_URL=u", "HCX=1", "HC_TERMINAL_ID=t2", "HC_SCOPE=s", "OSC7577_TOKEN=b", "TERM=y", "TERM_PROGRAM=ghostty"}
	got := workerEnviron(caller, own)
	slices.Sort(got)
	slices.Sort(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestHcGetAndLive(t *testing.T) {
	ctx := context.Background()
	t.Run("get", func(t *testing.T) {
		calls := stubHc(t, func([]string) (string, error) {
			return `{"address":"t5","name":"c3","state":"live","extra":[1],"status":{"app":"claude-code","state":"blocked","kind":"permission","msg":"ok?"}}`, nil
		})
		got, err := hcGet(ctx, "/x/hc", "t5")
		if err != nil {
			t.Fatal(err)
		}
		if got.Address != "t5" || got.Name != "c3" || got.State != "live" ||
			got.Status == nil || got.Status.App != "claude-code" || got.Status.State != "blocked" || got.Status.Kind != "permission" {
			t.Fatalf("got %+v", got)
		}
		if want := [][]string{{"/x/hc", "get", "--json", "t5"}}; !reflect.DeepEqual(*calls, want) {
			t.Fatalf("calls %q, want %q", *calls, want)
		}
	})
	t.Run("get without a status", func(t *testing.T) {
		stubHc(t, func([]string) (string, error) { return hcTerm("live", ""), nil })
		if got, err := hcGet(ctx, "/x/hc", "t5"); err != nil || got.Status != nil {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
	t.Run("get fails", func(t *testing.T) {
		for name, tt := range map[string]struct {
			out string
			err error
		}{
			"hc fails":     {hcTerm("live", "idle"), errors.New("exit status 1")},
			"not json":     {"noise", nil},
			"empty answer": {"", nil},
		} {
			stubHc(t, func([]string) (string, error) { return tt.out, tt.err })
			if got, err := hcGet(ctx, "/x/hc", "t5"); err == nil {
				t.Errorf("%s: got %+v and no error", name, got)
			}
		}
	})
	t.Run("live", func(t *testing.T) {
		calls := stubHc(t, func([]string) (string, error) {
			return `{"terminals":[{"address":"t1","name":"c3","state":"live"},{"address":"t2","name":"work","state":"live"}],"hidden_finished":4,"machines":[]}`, nil
		})
		got, err := hcLive(ctx, "/x/hc")
		if err != nil || !reflect.DeepEqual(got, []string{"c3", "work"}) {
			t.Fatalf("got %q, %v", got, err)
		}
		if want := [][]string{{"/x/hc", "ls", "--json"}}; !reflect.DeepEqual(*calls, want) {
			t.Fatalf("calls %q, want %q", *calls, want)
		}
	})
	t.Run("live, none", func(t *testing.T) {
		stubHc(t, func([]string) (string, error) { return `{"terminals":[],"hidden_finished":0,"machines":[]}`, nil })
		if got, err := hcLive(ctx, "/x/hc"); err != nil || len(got) != 0 {
			t.Fatalf("got %q, %v", got, err)
		}
	})
	t.Run("live fails", func(t *testing.T) {
		for name, tt := range map[string]struct {
			out string
			err error
		}{
			"hc fails": {`{"terminals":[]}`, errors.New("exit status 1")},
			"not json": {"noise", nil},
		} {
			stubHc(t, func([]string) (string, error) { return tt.out, tt.err })
			if got, err := hcLive(ctx, "/x/hc"); err == nil {
				t.Errorf("%s: got %q and no error", name, got)
			}
		}
	})
}

func TestHcStatus(t *testing.T) {
	for _, tt := range []struct {
		name       string
		out        string
		err        error
		wantStatus string
		wantOK     bool
	}{
		{"blocked claude", `{"address":"t5","state":"live","status":{"app":"claude-code","state":"blocked","kind":"permission"}}`, nil, "blocked", true},
		{"working claude", hcTerm("live", "working"), nil, "working", true},
		{"no status", hcTerm("live", ""), nil, "", false},
		{"another app", `{"address":"t5","state":"live","status":{"app":"codex","state":"idle","kind":null}}`, nil, "", false},
		{"no state in the status", `{"address":"t5","state":"live","status":{"app":"claude-code"}}`, nil, "", false},
		{"claude's error counts as idle", hcTerm("live", "error"), nil, "idle", true},
		{"not json", "noise", nil, "", false},
		{"hc fails", hcTerm("live", "idle"), errors.New("exit status 1"), "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := stubHc(t, func([]string) (string, error) { return tt.out, tt.err })
			status, ok := hcHost{bin: "/x/hc"}.status(context.Background(), "t5")
			if status != tt.wantStatus || ok != tt.wantOK {
				t.Fatalf("got %q %v, want %q %v", status, ok, tt.wantStatus, tt.wantOK)
			}
			if want := [][]string{{"/x/hc", "get", "--json", "t5"}}; !reflect.DeepEqual(*calls, want) {
				t.Fatalf("calls %q, want %q", *calls, want)
			}
		})
	}
}

// answers plays get's answers in order (the last one repeats) and answers
// every wait with hc's own, whatever it says.
func hcScript(gets ...string) func(args []string) (string, error) {
	next := 0
	return func(args []string) (string, error) {
		if args[0] == "wait" {
			return `{"terminal":"t5","ended":false,"reason":"timeout","status":null}`, errors.New("exit status 1")
		}
		out := gets[min(next, len(gets)-1)]
		next++
		return out, nil
	}
}

func TestHcWaitReturnsFinished(t *testing.T) {
	stubHcPause(t)
	calls := stubHc(t, hcScript(hcTerm("finished", "idle")))
	status, err := hcHost{bin: "/x/hc"}.wait(context.Background(), "t5")
	if err == nil {
		t.Fatalf("got status %q and no error", status)
	}
	if want := [][]string{{"/x/hc", "get", "--json", "t5"}}; !reflect.DeepEqual(*calls, want) {
		t.Fatalf("calls %q, want %q", *calls, want)
	}
}

func TestHcWaitLoops(t *testing.T) {
	pauses := stubHcPause(t)
	calls := stubHc(t, hcScript(hcTerm("live", "working"), hcTerm("live", "idle")))
	status, err := hcHost{bin: "/x/hc"}.wait(context.Background(), "t5")
	if err != nil || status != "idle" {
		t.Fatalf("got %q, %v", status, err)
	}
	want := [][]string{
		{"/x/hc", "get", "--json", "t5"},
		{"/x/hc", "wait", "t5", "--timeout", "10", "--json"},
		{"/x/hc", "get", "--json", "t5"},
	}
	if !reflect.DeepEqual(*calls, want) {
		t.Fatalf("calls %q, want %q", *calls, want)
	}
	// hc's wait came back at once, so the loop does not spin on it.
	if !reflect.DeepEqual(*pauses, []time.Duration{500 * time.Millisecond}) {
		t.Fatalf("paused %v", *pauses)
	}
}

func TestHcWaitUntil(t *testing.T) {
	for _, tt := range []struct {
		name  string
		gets  []string
		until []string
		want  string
		waits int // calls of hc wait before the status came
	}{
		{"idle", []string{hcTerm("live", "idle")}, nil, "idle", 0},
		{"done", []string{hcTerm("live", "done")}, nil, "done", 0},
		{"blocked", []string{hcTerm("live", "blocked")}, nil, "blocked", 0},
		{"claude's error is idle", []string{hcTerm("live", "error")}, nil, "idle", 0},
		{"another app's status is no status", []string{`{"address":"t5","state":"live","status":{"app":"codex","state":"idle"}}`, hcTerm("live", "idle")}, nil, "idle", 1},
		{"no status yet", []string{hcTerm("live", ""), hcTerm("live", "idle")}, nil, "idle", 1},
		{"only what was asked for", []string{hcTerm("live", "blocked"), hcTerm("live", "working")}, []string{"working"}, "working", 1},
		{"idle is not asked for", []string{hcTerm("live", "idle"), hcTerm("live", "idle"), hcTerm("live", "blocked")}, []string{"blocked", "working"}, "blocked", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stubHcPause(t)
			calls := stubHc(t, hcScript(tt.gets...))
			status, err := hcHost{bin: "/x/hc"}.wait(context.Background(), "t5", tt.until...)
			if err != nil || status != tt.want {
				t.Fatalf("got %q, %v, want %q", status, err, tt.want)
			}
			waits := 0
			for _, c := range *calls {
				if c[1] == "wait" {
					waits++
				}
			}
			if waits != tt.waits {
				t.Fatalf("%d calls of wait, want %d: %q", waits, tt.waits, *calls)
			}
		})
	}
}

// A get that fails is the wait's error (waitTurn asks again); a context that
// ends is the context's.
func TestHcWaitErrors(t *testing.T) {
	stubHcPause(t)
	t.Run("hc get fails", func(t *testing.T) {
		stubHc(t, func([]string) (string, error) { return "", errors.New("exit status 1") })
		if status, err := (hcHost{bin: "/x/hc"}).wait(context.Background(), "t5"); err == nil {
			t.Fatalf("got status %q and no error", status)
		}
	})
	t.Run("the context ends", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		n := 0
		stubHc(t, func(args []string) (string, error) {
			if n++; n > 20 {
				t.Fatal("wait goes on after its context ended")
			}
			if args[0] == "wait" {
				cancel()
				return "", errors.New("signal: killed")
			}
			return hcTerm("live", "working"), nil
		})
		if status, err := (hcHost{bin: "/x/hc"}).wait(ctx, "t5"); !errors.Is(err, context.Canceled) {
			t.Fatalf("got %q, %v", status, err)
		}
	})
	t.Run("the context has ended before it begins", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		stubHc(t, func([]string) (string, error) { return hcTerm("live", "idle"), nil })
		if _, err := (hcHost{bin: "/x/hc"}).wait(ctx, "t5"); !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestHcPauseEndsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() { hcPause(ctx, time.Hour); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the pause does not end with its context")
	}
}

// snapshotEnviron restores the process environment when the test ends: the
// entry replaces it.
func snapshotEnviron(t *testing.T) {
	t.Helper()
	saved := os.Environ()
	t.Cleanup(func() {
		os.Clearenv()
		for _, kv := range saved {
			if k, v, ok := strings.Cut(kv, "="); ok && k != "" {
				os.Setenv(k, v)
			}
		}
	})
}

// writeLaunch replaces the launch file of the worker with one that has env.
func (w *paneWorker) writeLaunch(t *testing.T, env []string) {
	t.Helper()
	data, err := json.Marshal(agentLaunch{Args: w.args, Env: env})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agentLaunchPath(w.e, w.id), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// The worker of a Herdr terminal runs in the environment of the caller (its
// PATH finds claude, its ANTHROPIC_BASE_URL reaches it), with the values of
// its own terminal, and records that terminal as its pane.
func TestInPaneTakesCallerEnv(t *testing.T) {
	snapshotEnviron(t)
	w := newPaneWorker(t)
	w.holdLock(t)
	rec := w.record(t)
	rec.Pane = "" // the dispatcher does not know the terminal: the entry says it
	w.save(t, rec)
	callerBin := t.TempDir()
	claude := writeStubClaude(callerBin)
	w.writeLaunch(t, []string{
		"PATH=" + callerBin, "ANTHROPIC_BASE_URL=u", "HC_TERMINAL_ID=t1", "OSC7577_TOKEN=caller", "CCAM_PROFILE=other", "CLAUDECODE=1",
		"CCAM_HOME=" + os.Getenv("CCAM_HOME"), "HOME=" + os.Getenv("HOME"),
	})
	t.Setenv("HC_TERMINAL_ID", "t9")
	t.Setenv("OSC7577_TOKEN", "own")
	var plan *launcher.Plan
	var running agentRecord
	stubPaneLaunch(t, func(pl *launcher.Plan) (int, error) {
		plan, running = pl, w.record(t)
		pl.OnStart(4242)
		return 0, nil
	})
	if err := runInPane(w.e, w.id); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ANTHROPIC_BASE_URL=u", "HC_TERMINAL_ID=t9", "OSC7577_TOKEN=own", agentEnv + "=1", "CCAM_PROFILE=work"} {
		if !slices.Contains(plan.Env, want) {
			t.Errorf("claude's environment lacks %s", want)
		}
	}
	for _, kv := range plan.Env {
		if kv == "HC_TERMINAL_ID=t1" || kv == "OSC7577_TOKEN=caller" || kv == "CCAM_PROFILE=other" || kv == "CLAUDECODE=1" {
			t.Errorf("claude's environment has %s", kv)
		}
	}
	if plan.Bin != claude {
		t.Errorf("claude is %q, want the one on the caller's PATH, %q", plan.Bin, claude)
	}
	if running.State != agentRunning || running.Pane != "t9" {
		t.Errorf("record at launch: %+v", running)
	}
	if got := w.record(t); got.Pane != "t9" {
		t.Errorf("record's pane is %q", got.Pane)
	}
}

// A launch file without env (herdr's) leaves the environment as it is, and a
// pane the dispatcher already knows stays.
func TestInPaneWithoutEnvKeepsProcessEnv(t *testing.T) {
	snapshotEnviron(t)
	w := newPaneWorker(t)
	w.holdLock(t)
	t.Setenv("HC_TERMINAL_ID", "t9")
	t.Setenv("CCAM_TEST_MARKER", "x")
	before := os.Environ()
	slices.Sort(before)
	var plan *launcher.Plan
	stubPaneLaunch(t, func(pl *launcher.Plan) (int, error) { plan = pl; return 0, nil })
	if err := runInPane(w.e, w.id); err != nil {
		t.Fatal(err)
	}
	after := os.Environ()
	slices.Sort(after)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("the environment changed:\n before %q\n after  %q", before, after)
	}
	for _, want := range []string{"CCAM_TEST_MARKER=x", "HC_TERMINAL_ID=t9", agentEnv + "=1"} {
		if !slices.Contains(plan.Env, want) {
			t.Errorf("claude's environment lacks %s", want)
		}
	}
	if got := w.record(t); got.Pane != "w1:p4" {
		t.Fatalf("the pane the dispatcher recorded became %q", got.Pane)
	}
}

// No terminal of the Herdr app is no pane to record.
func TestInPaneLeavesAnEmptyPaneEmptyOutsideTheApp(t *testing.T) {
	w := newPaneWorker(t)
	w.holdLock(t)
	rec := w.record(t)
	rec.Pane = ""
	w.save(t, rec)
	t.Setenv("HC_TERMINAL_ID", "")
	stubPaneLaunch(t, func(*launcher.Plan) (int, error) { return 0, nil })
	if err := runInPane(w.e, w.id); err != nil {
		t.Fatal(err)
	}
	if got := w.record(t); got.Pane != "" {
		t.Fatalf("pane %q", got.Pane)
	}
}
