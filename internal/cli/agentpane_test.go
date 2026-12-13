package cli

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"testing"
)

// stubHerdr replaces herdrRun with one that records every call (the args
// after bin) and answers each with out and err.
func stubHerdr(t *testing.T, out string, err error) *[][]string {
	t.Helper()
	var got [][]string
	old := herdrRun
	herdrRun = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		got = append(got, append([]string{bin}, args...))
		return []byte(out), err
	}
	t.Cleanup(func() { herdrRun = old })
	return &got
}

func TestHerdrSplit(t *testing.T) {
	got := stubHerdr(t, `{"result":{"pane":{"pane_id":"w1:p4","workspace_id":"w1"}}}`, nil)
	pane, err := herdrSplit(context.Background(), "/x/herdr", "w1:p1", "right", "/w")
	if err != nil || pane != "w1:p4" {
		t.Fatalf("got %q, %v", pane, err)
	}
	want := [][]string{{"/x/herdr", "pane", "split", "w1:p1", "--direction", "right", "--cwd", "/w", "--no-focus"}}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("calls %q, want %q", *got, want)
	}
}

func TestHerdrSplitFailures(t *testing.T) {
	boom := errors.New("exit status 1")
	for _, tt := range []struct {
		name string
		out  string
		err  error
	}{
		{"herdr fails", `{"result":{"pane":{"pane_id":"w1:p4"}}}`, boom},
		{"not json", `noise`, nil},
		{"no pane", `{"result":{}}`, nil},
		{"empty pane id", `{"result":{"pane":{"pane_id":""}}}`, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stubHerdr(t, tt.out, tt.err)
			if pane, err := herdrSplit(context.Background(), "/x/herdr", "w1:p1", "right", "/w"); err == nil {
				t.Fatalf("got pane %q and no error", pane)
			}
		})
	}
}

func TestHerdrStatus(t *testing.T) {
	for _, tt := range []struct {
		name       string
		out        string
		err        error
		wantStatus string
		wantOK     bool
	}{
		{"blocked claude", `{"result":{"agent":{"agent":"claude","agent_status":"blocked"}}}`, nil, "blocked", true},
		{"working claude", `{"result":{"agent":{"agent":"claude","agent_status":"working","extra":1}}}`, nil, "working", true},
		{"another agent", `{"result":{"agent":{"agent":"codex","agent_status":"idle"}}}`, nil, "", false},
		{"no agent in the pane", `{"result":{"agent":{}}}`, nil, "", false},
		{"not json", `noise`, nil, "", false},
		{"herdr fails", `{"result":{"agent":{"agent":"claude","agent_status":"idle"}}}`, errors.New("exit status 1"), "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := stubHerdr(t, tt.out, tt.err)
			status, ok := herdrAgentStatus(context.Background(), "/x/herdr", "w1:p4")
			if status != tt.wantStatus || ok != tt.wantOK {
				t.Fatalf("got %q %v, want %q %v", status, ok, tt.wantStatus, tt.wantOK)
			}
			want := [][]string{{"/x/herdr", "agent", "get", "w1:p4"}}
			if !reflect.DeepEqual(*got, want) {
				t.Fatalf("calls %q, want %q", *got, want)
			}
		})
	}
}

func TestHerdrWait(t *testing.T) {
	const idle = `{"result":{"agent":{"agent":"claude","agent_status":"idle"}}}`
	t.Run("default states", func(t *testing.T) {
		got := stubHerdr(t, idle, nil)
		status, err := herdrAgentWait(context.Background(), "/x/herdr", "w1:p4")
		if err != nil || status != "idle" {
			t.Fatalf("got %q, %v", status, err)
		}
		want := [][]string{{"/x/herdr", "agent", "wait", "w1:p4"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("each wanted state is its own --until", func(t *testing.T) {
		got := stubHerdr(t, idle, nil)
		if _, err := herdrAgentWait(context.Background(), "/x/herdr", "w1:p4", "idle", "done"); err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"/x/herdr", "agent", "wait", "w1:p4", "--until", "idle", "--until", "done"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("failures", func(t *testing.T) {
		for _, tt := range []struct {
			name string
			out  string
			err  error
		}{
			{"herdr fails", idle, errors.New("exit status 1")},
			{"not json", `noise`, nil},
			{"another agent", `{"result":{"agent":{"agent":"codex","agent_status":"idle"}}}`, nil},
			{"no status", `{"result":{"agent":{"agent":"claude"}}}`, nil},
		} {
			stubHerdr(t, tt.out, tt.err)
			if status, err := herdrAgentWait(context.Background(), "/x/herdr", "w1:p4"); err == nil {
				t.Errorf("%s: got status %q and no error", tt.name, status)
			}
		}
	})
}

func TestHerdrPaneCalls(t *testing.T) {
	ctx := context.Background()
	t.Run("run", func(t *testing.T) {
		got := stubHerdr(t, "", nil)
		if err := herdrPaneRun(ctx, "/x/herdr", "w1:p4", "ccam agent --in-pane s1"); err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"/x/herdr", "pane", "run", "w1:p4", "ccam agent --in-pane s1"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("run fails", func(t *testing.T) {
		stubHerdr(t, "", errors.New("exit status 1"))
		if err := herdrPaneRun(ctx, "/x/herdr", "w1:p4", "ccam"); err == nil {
			t.Fatal("no error")
		}
	})
	t.Run("close", func(t *testing.T) {
		got := stubHerdr(t, "", nil)
		if err := herdrPaneClose(ctx, "/x/herdr", "w1:p4"); err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"/x/herdr", "pane", "close", "w1:p4"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("close fails", func(t *testing.T) {
		stubHerdr(t, "", errors.New("exit status 1"))
		if err := herdrPaneClose(ctx, "/x/herdr", "w1:p4"); err == nil {
			t.Fatal("no error")
		}
	})
	t.Run("exists", func(t *testing.T) {
		got := stubHerdr(t, "", nil)
		if !herdrPaneExists(ctx, "/x/herdr", "w1:p4") {
			t.Fatal("an answering herdr says the pane is gone")
		}
		want := [][]string{{"/x/herdr", "pane", "process-info", "--pane", "w1:p4"}}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("calls %q, want %q", *got, want)
		}
	})
	t.Run("gone", func(t *testing.T) {
		stubHerdr(t, "", errors.New("exit status 1"))
		if herdrPaneExists(ctx, "/x/herdr", "w1:p4") {
			t.Fatal("a failing process-info says the pane is there")
		}
	})
}

func TestHerdrNotify(t *testing.T) {
	got := stubHerdr(t, "", errors.New("exit status 1")) // a failure is not reported
	herdrNotify(context.Background(), "/x/herdr", "ccam: agent on work needs you", "pane w1:p4")
	want := [][]string{{"/x/herdr", "notification", "show", "ccam: agent on work needs you", "--body", "pane w1:p4", "--sound", "request"}}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("calls %q, want %q", *got, want)
	}
}

func TestHerdrLabel(t *testing.T) {
	got := stubHerdr(t, "", errors.New("exit status 1")) // a failure is not reported
	herdrLabel(context.Background(), "/x/herdr", "w1:p4", "claude · work · agent")
	if len(*got) != 1 {
		t.Fatalf("calls %q", *got)
	}
	call := (*got)[0]
	if len(call) != 12 {
		t.Fatalf("call %q", call)
	}
	if want := []string{"/x/herdr", "pane", "report-metadata", "w1:p4", "--source", "ccam-agent", "--agent", "claude",
		"--display-agent", "claude · work · agent", "--seq"}; !reflect.DeepEqual(call[:11], want) {
		t.Fatalf("call %q, want it to begin %q", call, want)
	}
	if seq, err := strconv.ParseInt(call[11], 10, 64); err != nil || seq <= 0 {
		t.Fatalf("seq %q is not a positive time", call[11])
	}
}

func TestPaneSplitTarget(t *testing.T) {
	for _, tt := range []struct {
		name          string
		open          []string
		wantTarget    string
		wantDirection string
	}{
		{"no worker panes open", nil, "w1:p1", "right"},
		{"empty list", []string{}, "w1:p1", "right"},
		{"one open", []string{"w1:p4"}, "w1:p4", "down"},
		{"the newest of several", []string{"w1:p4", "w1:p6"}, "w1:p6", "down"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			target, direction := paneSplitTarget("w1:p1", tt.open)
			if target != tt.wantTarget || direction != tt.wantDirection {
				t.Fatalf("got %q %q, want %q %q", target, direction, tt.wantTarget, tt.wantDirection)
			}
		})
	}
}
