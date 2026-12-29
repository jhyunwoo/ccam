package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/doctor"
	"github.com/jhyunwoo/ccam/internal/group"
	"github.com/jhyunwoo/ccam/internal/homesync"
	"github.com/jhyunwoo/ccam/internal/paths"
	"github.com/jhyunwoo/ccam/internal/signin"
	"github.com/jhyunwoo/ccam/internal/tokens"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// fake is a Backend over a config in memory; group changes are planned
// with the real engine in a scratch home.
type fake struct {
	p       paths.Paths
	cfg     *config.Config
	usage   map[string]usage.Report
	desktop string                  // the account with a Claude Desktop folder
	fresh   map[string]usage.Report // what a lookup with fresh answers, when set
	mu      sync.Mutex              // guards asked: lookups run at once
	asked   []string                // every Usage lookup
	slow    time.Duration
	running map[string]bool
	calls   []string
	newer   string // what NewerRelease answers
	updErr  error
	same    map[string]string // what SameLogin answers
	agents  AgentList         // what Agents answers
	hours   []tokens.Hour     // what TokenHours answers
	hourErr error
	stopErr error // what StopSession answers

	found    map[string]SignInFound // what SignInCheck answers; no servers when missing
	events   chan signin.Event      // what SignInEvents returns
	wants    [][]signin.Key         // every SignInWant
	pasteErr error                  // what SignInPaste answers
	openErr  error                  // what OpenURL answers
	remote   bool                   // what Remote answers

	home    HomeOffer       // what HomeChanges answers
	homeErr error           // what HomeChanges fails with
	homeRes homesync.Result // what ApplyHome answers
}

func (f *fake) HomeChanges() (HomeOffer, error) { return f.home, f.homeErr }
func (f *fake) ApplyHome(HomeOffer) (homesync.Result, error) {
	f.calls = append(f.calls, "home apply")
	return f.homeRes, nil
}
func (f *fake) SkipHome(HomeOffer) error {
	f.calls = append(f.calls, "home skip")
	return nil
}

type fakeOffer struct {
	lines    []homesync.Line
	accounts []string
	first    bool
}

func (o fakeOffer) Lines() []homesync.Line { return o.lines }
func (o fakeOffer) Accounts() []string     { return o.accounts }
func (o fakeOffer) First() bool            { return o.first }

func newFake(t *testing.T) *fake {
	t.Setenv("CCAM_HOME", t.TempDir())
	cfg := &config.Config{Default: "personal", Profiles: []config.Profile{
		{Name: "personal", Slot: 1, Email: "me@example.com"},
		{Name: "work", Slot: 2, Email: "dev@company.com"},
		{Name: "side", Slot: 3},
	}}
	must(t, cfg.AddGroup("default", config.DefaultItems, []string{"personal", "work"}))
	must(t, cfg.AddGroup("team", []string{"history"}, []string{"work"}))
	return &fake{p: paths.FromEnv(), cfg: cfg, usage: map[string]usage.Report{}, running: map[string]bool{}}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (f *fake) Usage(ctx context.Context, name string, fresh bool) usage.Report {
	time.Sleep(f.slow)
	f.mu.Lock()
	f.asked = append(f.asked, fmt.Sprint(name, " ", fresh))
	f.mu.Unlock()
	if r, ok := f.fresh[name]; ok && fresh {
		return r
	}
	if r, ok := f.usage[name]; ok {
		return r
	}
	return usage.Report{Name: name, Status: usage.StatusLoggedOut}
}
func (f *fake) Running(name string) bool { return f.running[name] }
func (f *fake) Sessions(name string) int {
	if f.running[name] {
		return 1
	}
	return 0
}
func (f *fake) Takeover(from string) []string {
	var out []string
	for _, p := range f.cfg.Profiles {
		if p.Name != from {
			out = append(out, p.Name)
		}
	}
	return out
}
func (f *fake) LastUsed(string) time.Time           { return time.Time{} }
func (f *fake) SuggestShortcut(name string) string  { return "cc" + name }
func (f *fake) CheckShortcut(name, sc string) error { return nil }
func (f *fake) Extensions() (ExtView, error)        { return ExtView{}, nil }
func (f *fake) Agents() AgentList {
	f.calls = append(f.calls, "agents")
	return f.agents
}
func (f *fake) TokenHours() ([]tokens.Hour, error) {
	f.calls = append(f.calls, "tokens")
	return f.hours, f.hourErr
}
func (f *fake) StopSession(account, id string) error {
	f.calls = append(f.calls, "stop "+account+" "+id)
	return f.stopErr
}
func (f *fake) Doctor(fix bool, only string) ([]doctor.Finding, error) {
	f.calls = append(f.calls, fmt.Sprint("doctor ", fix, " ", only))
	return []doctor.Finding{{Level: doctor.OK, Msg: "fine"}}, nil
}

func (f *fake) SignInCheck(account string) SignInFound {
	f.calls = append(f.calls, "check "+account)
	if r, ok := f.found[account]; ok {
		r.Account = account
		return r
	}
	return SignInFound{Account: account}
}
func (f *fake) SignInWant(keys []signin.Key) { f.wants = append(f.wants, slices.Clone(keys)) }
func (f *fake) SignInSkip(k signin.Key) {
	f.calls = append(f.calls, "skip "+k.Account+" "+k.Server)
}
func (f *fake) SignInPaste(k signin.Key, line string) error {
	f.calls = append(f.calls, "paste "+k.Account+" "+k.Server+" "+line)
	return f.pasteErr
}
func (f *fake) SignInEvents() <-chan signin.Event { return f.events }
func (f *fake) OpenURL(url string) error {
	f.calls = append(f.calls, "open "+url)
	return f.openErr
}
func (f *fake) Remote() bool { return f.remote }

func (f *fake) NewerRelease(context.Context) string { return f.newer }
func (f *fake) Update(context.Context) error {
	f.calls = append(f.calls, "update")
	return f.updErr
}

func (f *fake) change(call string, edit func(*config.Config) error) (*config.Config, error) {
	f.calls = append(f.calls, call)
	next := f.cfg.Clone()
	if err := edit(next); err != nil {
		return nil, err
	}
	f.cfg = next
	return next, nil
}

func (f *fake) SetDefault(name string) (*config.Config, error) {
	return f.change("default "+name, func(c *config.Config) error { c.Default = name; return nil })
}
func (f *fake) SetFolder(dir, account string) (*config.Config, error) {
	return f.change("folder "+account, func(c *config.Config) error { c.SetFolder(dir, account); return nil })
}
func (f *fake) UnsetFolder(dir string) (*config.Config, error) {
	return f.change("unfolder", func(c *config.Config) error { c.UnsetFolder(dir); return nil })
}
func (f *fake) Rename(o, n string) (*config.Config, error) {
	return f.change("rename "+o+" "+n, func(c *config.Config) error { p, _ := c.Find(o); p.Name = n; return c.Resolve() })
}
func (f *fake) SetShortcut(a, s string) (*config.Config, error) {
	return f.change("shortcut "+a+" "+s, func(c *config.Config) error { p, _ := c.Find(a); p.Shortcut = s; return nil })
}
func (f *fake) SetPriority(a string, n int) (*config.Config, error) {
	return f.change(fmt.Sprint("priority ", a, " ", n), func(c *config.Config) error { p, _ := c.Find(a); p.Priority = n; return nil })
}
func (f *fake) SetAuto(a string, on bool) (*config.Config, error) {
	return f.change(fmt.Sprint("auto ", a, " ", on), func(c *config.Config) error { p, _ := c.Find(a); p.SkipAuto = !on; return nil })
}
func (f *fake) SetUsePriority(on bool) (*config.Config, error) {
	return f.change(fmt.Sprint("use priority ", on), func(c *config.Config) error { c.UsePriority = on; return nil })
}
func (f *fake) SetAutoSwitch(on bool) (*config.Config, error) {
	return f.change(fmt.Sprint("auto switch ", on), func(c *config.Config) error { c.AutoSwitch = on; return nil })
}
func (f *fake) SetStrategy(s string) (*config.Config, error) {
	return f.change("strategy "+s, func(c *config.Config) error {
		c.AutoStrategy = strings.TrimPrefix(s, usage.Headroom) // headroom is the default, ""
		return nil
	})
}
func (f *fake) SameLogin(name string) string { return f.same[name] }
func (f *fake) HasDesktop(name string) bool  { return name == f.desktop }

func (f *fake) Remove(name string) (*config.Config, string, error) {
	cfg, err := f.change("remove "+name, func(c *config.Config) error { c.Remove(name); return nil })
	return cfg, name + " removed", err
}
func (f *fake) PlanGroups(edit func(*config.Config) error) (*group.Change, error) {
	next := f.cfg.Clone()
	if err := edit(next); err != nil {
		return nil, err
	}
	return group.Build(f.p, f.cfg, next, group.Options{})
}
func (f *fake) ApplyGroups(edit func(*config.Config) error, ch *group.Change) (*config.Config, error) {
	return f.change("groups", edit)
}
func (f *fake) RemoveGroup(name string, ch *group.Change) (*config.Config, string, error) {
	cfg, err := f.change("remove group "+name, func(c *config.Config) error { return c.RemoveGroup(name) })
	return cfg, "group " + name + " removed", err
}

func dash(f *fake) *Dashboard {
	d := NewDashboard(f, f.cfg, "/home/me/code", "v0.9.0")
	d.tickEvery = 0
	return d
}

func key(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	}
	r, _ := utf8.DecodeRuneInString(s)
	return tea.KeyPressMsg{Code: r, Text: s}
}

// press sends keys and runs the commands they return, as the program
// would, except that it stops at Quit.
func press(t *testing.T, m tea.Model, keys ...string) tea.Model {
	t.Helper()
	for _, k := range keys {
		var cmd tea.Cmd
		m, cmd = m.Update(key(k))
		m = drain(m, cmd)
	}
	return m
}

func drain(m tea.Model, cmd tea.Cmd) tea.Model {
	if cmd == nil {
		return m
	}
	switch msg := cmd().(type) {
	case nil, tea.QuitMsg:
	case tea.BatchMsg:
		for _, c := range msg {
			m = drain(m, c)
		}
	default:
		var next tea.Cmd
		m, next = m.Update(msg)
		m = drain(m, next)
	}
	return m
}

func typeText(t *testing.T, m tea.Model, s string) tea.Model {
	t.Helper()
	for _, r := range s {
		m = press(t, m, string(r))
	}
	return m
}

func screen(m tea.Model) string { return ansi.Strip(m.(*Dashboard).render()) }

func TestStartsOnDefaultAndLaunches(t *testing.T) {
	f := newFake(t)
	m := press(t, dash(f), "down", "enter")
	if r := m.(*Dashboard).Result(); r.Action != Launch || r.Profile != "work" {
		t.Fatalf("%+v", r)
	}
	f.cfg.Folders = []config.Folder{{Path: "/home/me", Account: "side"}}
	m = press(t, dash(f), "enter")
	if r := m.(*Dashboard).Result(); r.Profile != "side" {
		t.Fatalf("the folder's account first: %+v", r)
	}
}

// Digits move the cursor; only Enter launches. Two digits make one number.
func TestDigitsMoveTheCursor(t *testing.T) {
	f := newFake(t)
	for i := 4; i <= 12; i++ {
		f.cfg.Profiles = append(f.cfg.Profiles, config.Profile{Name: fmt.Sprintf("a%d", i), Slot: i})
	}
	d := dash(f)
	m := press(t, d, "3")
	if d.Result().Action != None || d.current().Name != "side" {
		t.Fatalf("on %s, %+v", d.current().Name, d.Result())
	}
	press(t, m, "1", "2")
	if d.current().Name != "a12" {
		t.Fatalf("1 then 2: on %s", d.current().Name)
	}
	press(t, m, "9", "9") // no 99: the second 9 starts again
	if d.current().Name != "a9" {
		t.Fatalf("on %s", d.current().Name)
	}
	press(t, m, "0")
	if !strings.Contains(screen(m), "no account with number 0") {
		t.Fatal(screen(m))
	}
	press(t, m, "enter")
	if r := d.Result(); r.Action != Launch {
		t.Fatalf("%+v", r)
	}
}

func TestDefaultLoginAndQuit(t *testing.T) {
	f := newFake(t)
	m := press(t, dash(f), "down", "down", "d")
	if f.cfg.Default != "side" || !strings.Contains(screen(m), "side is the default account") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	m = press(t, dash(f), "l")
	if r := m.(*Dashboard).Result(); r.Action != Login || r.Profile != "side" {
		t.Fatalf("%+v", r)
	}
	f.cfg.Profiles[0].API = &config.API{KeyFrom: "env:K"}
	m = press(t, dash(f), "up", "up", "l")
	if r := m.(*Dashboard).Result(); r.Action != None || !strings.Contains(screen(m), "API key account") {
		t.Fatalf("%+v", r)
	}
	f.cfg.Profiles[0].API = &config.API{KeyFrom: "env:T", Auth: config.SetupToken}
	m = press(t, dash(f), "up", "up", "l")
	if r := m.(*Dashboard).Result(); r.Action != None || !strings.Contains(screen(m), "setup-token account") {
		t.Fatalf("%+v\n%s", r, screen(m))
	}
	m = press(t, dash(f), "q")
	if r := m.(*Dashboard).Result(); r.Action != None {
		t.Fatalf("%+v", r)
	}
}

func TestMostRoomAndLaunchOptions(t *testing.T) {
	f := newFake(t)
	w := func(p float64) usage.Window { return usage.Window{Percent: p, Known: true} }
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(70), Weekly: w(10)}}
	f.usage["work"] = usage.Report{Name: "work", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(20), Weekly: w(100)}}
	f.usage["side"] = usage.Report{Name: "side", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(40), Weekly: w(30)}}
	d := dash(f)
	m := drain(d, d.Init())
	press(t, m, "n")
	if r := d.Result(); r.Action != Launch || r.Profile != "side" {
		t.Fatalf("work's week is full, so side: %+v", r)
	}
	d = dash(f)
	press(t, d, "o", "2")
	if r := d.Result(); r.Profile != "personal" || !slices.Equal(r.Args, []string{"--continue"}) {
		t.Fatalf("%+v", r)
	}
	d = dash(f)
	m = press(t, d, "o", "4")
	typeText(t, m, "-p hi")
	press(t, m, "enter")
	if r := d.Result(); !slices.Equal(r.Args, []string{"-p", "hi"}) {
		t.Fatalf("%+v", r)
	}
}

func TestAccountGroupsGoThroughThePlan(t *testing.T) {
	f := newFake(t)
	m := press(t, dash(f), "down", "down", "s") // side, in no group
	if !strings.Contains(screen(m), "Groups of side") {
		t.Fatal(screen(m))
	}
	m = press(t, m, "down", "space", "enter") // join team
	if !strings.Contains(screen(m), "Do you want to apply this plan?") || !strings.Contains(screen(m), "+history (group team)") {
		t.Fatal(screen(m))
	}
	m = press(t, m, "enter")
	if g, _ := f.cfg.FindGroup("team"); !g.HasMember("side") || !strings.Contains(screen(m), "side is in team") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	// Two groups that share the same item are refused before any plan.
	must(t, f.cfg.AddGroup("pair", []string{"settings"}, nil))
	m = press(t, dash(f), "s", "down", "down", "space", "enter")
	if !strings.Contains(screen(m), "both share settings") {
		t.Fatal(screen(m))
	}
}

func TestGroupsTabCreatesAndEdits(t *testing.T) {
	f := newFake(t)
	m := press(t, dash(f), "right", "right", "right")
	if s := screen(m); !strings.Contains(s, "default") || !strings.Contains(s, "no group") || !strings.Contains(s, "side") {
		t.Fatal(s)
	}
	m = press(t, m, "n")
	m = typeText(t, m, "docs")
	m = press(t, m, "enter")
	if !strings.Contains(screen(m), "new group docs") {
		t.Fatal(screen(m))
	}
	// memory: work gets it from default, so it cannot be added for work;
	// side can have it.
	m = press(t, m, "tab", "down", "down", "space", "tab", "down", "down", "space", "enter")
	if !strings.Contains(screen(m), "Do you want to apply this plan?") {
		t.Fatal(screen(m))
	}
	press(t, m, "enter")
	g, ok := f.cfg.FindGroup("docs")
	if !ok || !slices.Equal(g.Items, []string{"memory"}) || !slices.Equal(g.Members, []string{"side"}) {
		t.Fatalf("%+v", g)
	}
	// Editing team: adding settings is blocked while work gets it from default.
	m = press(t, dash(f), "right", "right", "right", "down", "enter", "down", "space")
	if !strings.Contains(screen(m), "settings (work: from default)") {
		t.Fatal(screen(m))
	}
	if g, _ := f.cfg.FindGroup("team"); g.Has("settings") {
		t.Fatal("blocked item toggled")
	}
}

func TestRemoveStartsOnNo(t *testing.T) {
	f := newFake(t)
	m := press(t, dash(f), "down", "down", "x")
	if !strings.Contains(screen(m), "Remove account side?") || strings.Contains(screen(m), "Claude Desktop") {
		t.Fatal(screen(m))
	}
	f.desktop = "side"
	if s := screen(press(t, dash(f), "down", "down", "x")); !strings.Contains(s, "Claude Desktop folder") {
		t.Fatal(s)
	}
	press(t, m, "enter")
	if len(f.calls) != 0 {
		t.Fatalf("enter on the first option must keep it: %v", f.calls)
	}
	m = press(t, dash(f), "down", "down", "x", "down", "enter")
	if _, ok := f.cfg.Find("side"); ok || !strings.Contains(screen(m), "side removed") {
		t.Fatalf("%v", f.calls)
	}
	// An account whose folder holds another's login is not logged out.
	f.same = map[string]string{"work": "personal"}
	if s := screen(press(t, dash(f), "down", "x")); !strings.Contains(s, "not logged out") || strings.Contains(s, "logged out first") {
		t.Fatal(s)
	}
	// A group with accounts: they leave it first.
	m = press(t, dash(f), "right", "right", "right", "down", "x")
	if s := screen(m); !strings.Contains(s, "Remove group team?") || !strings.Contains(s, "work leave") {
		t.Fatal(s)
	}
	press(t, m, "down", "enter")
	if _, ok := f.cfg.FindGroup("team"); ok {
		t.Fatal("not removed")
	}
}

func TestRenameAndShortcut(t *testing.T) {
	f := newFake(t)
	m := press(t, dash(f), "e")
	for range "personal" {
		m = press(t, m, "backspace")
	}
	m = typeText(t, m, "home")
	m = press(t, m, "enter")
	if _, ok := f.cfg.Find("home"); !ok || !strings.Contains(screen(m), "personal is now home") {
		t.Fatalf("%v", f.calls)
	}
	press(t, m, "c", "enter")
	if p, _ := f.cfg.Find("home"); p.Shortcut != "cchome" {
		t.Fatalf("suggested shortcut: %v", f.calls)
	}
}

func TestTabsHelpAndHealth(t *testing.T) {
	f := newFake(t)
	m := press(t, dash(f), "?")
	if !strings.Contains(screen(m), "Shortcuts") {
		t.Fatal(screen(m))
	}
	m = press(t, m, "x", "left", "left") // any key closes the help; left wraps to Settings, then Health
	if s := screen(m); !strings.Contains(s, "fine") || !strings.Contains(s, "everything looks fine") {
		t.Fatal(s)
	}
	m = press(t, m, "f") // the only box has nothing to repair
	if !strings.Contains(screen(m), "nothing to repair in General") || slices.Contains(f.calls, "doctor true ") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	m = press(t, m, "F", "enter")
	if !slices.Contains(f.calls, "doctor true ") || !strings.Contains(screen(m), "repaired") {
		t.Fatalf("%v", f.calls)
	}
}

func TestAddFromTheDashboard(t *testing.T) {
	f := newFake(t)
	d := dash(f)
	m := press(t, d, "a")
	m = typeText(t, m, "laptop")
	press(t, m, "enter", "3", "enter", "n", "enter") // log in later, default group, no shortcut
	r := d.Result()
	if r.Action != Add || r.Add.Name != "laptop" || r.Add.Login || !slices.Equal(r.Add.Groups, []string{"default"}) {
		t.Fatalf("%+v", r)
	}
}

func TestFirstFrameIsFastAndUsageArrives(t *testing.T) {
	f := newFake(t)
	f.slow = 300 * time.Millisecond
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: usage.Window{Percent: 72, Known: true}}}
	start := time.Now()
	tm := teatest.NewTestModel(t, dash(f), teatest.WithInitialTermSize(80, 24))
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool { return bytes.Contains(b, []byte("side")) },
		teatest.WithDuration(time.Second), teatest.WithCheckInterval(time.Millisecond))
	if took := time.Since(start); took > 100*time.Millisecond {
		t.Fatalf("first frame took %v", took)
	}
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool { return bytes.Contains(b, []byte("72%")) },
		teatest.WithDuration(2*time.Second))
	tm.Send(key("q"))
	tm.WaitFinished(t, teatest.WithFinalTimeout(2*time.Second))
}

// Every screen fits the terminal: at 80 columns, and at 60 with columns left out.
func TestScreensFit(t *testing.T) {
	f := newFake(t)
	f.cfg.Profiles[0].Name = "a-very-long-profile-name-32chars"
	f.cfg.Profiles[0].Email = "someone.with.a.long.address@example-company.com"
	must(t, f.cfg.Resolve())
	f.cfg.Default = ""
	f.cfg.SetFolder("/home/me/code/clients/a-long-client-name/services/billing-and-invoicing/api", "work")
	f.usage["work"] = usage.Report{Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: usage.Window{Percent: 100, Known: true}}}
	f.agents = AgentList{Sessions: longAgents(), Failed: []string{"side: could not list its sessions: " + strings.Repeat("a long reason ", 10)}}
	f.hours = []tokens.Hour{{At: time.Now().Add(-50 * time.Hour).Truncate(time.Hour), Account: "work", Count: tokens.Count{Sent: 999_900_000, Received: 999_900, CacheRead: 999_900_000, Calls: 12345}}}
	screens := [][]string{
		{}, {"?"}, {"u"}, {"o"}, {"s"}, {"x"}, {"a"}, {"e"},
		{"right"}, {"right", "?"}, {"right", "x"}, {"right", "down", "x"},
		{"right", "right"}, {"right", "right", "?"}, {"right", "right", "d"},
		{"right", "right", "right"}, {"right", "right", "right", "enter"}, {"right", "right", "right", "n"}, {"right", "right", "right", "down", "x"},
		{"right", "right", "right", "right"}, {"right", "right", "right", "right", "n"}, {"left", "left", "left", "left"}, {"left", "left", "left"}, {"left", "left"},
		{"left", "left", "f"}, {"left"}, {"left", "end", "enter"}, // Settings, and the confirm dialog of its last row
	}
	for _, width := range []int{80, 60} {
		for _, keys := range screens {
			d := dash(f)
			d.Update(tea.WindowSizeMsg{Width: width, Height: 24})
			m := drain(d, d.Init())
			m = press(t, m, keys...)
			for _, line := range strings.Split(m.(*Dashboard).render(), "\n") {
				if w := ansi.StringWidth(line); w > width {
					t.Errorf("%d columns after %v: line is %d: %q", width, keys, w, ansi.Strip(line))
				}
			}
			if n := strings.Count(m.(*Dashboard).render(), "\n") + 1; n > 24 {
				t.Errorf("%v: %d lines for 24 rows", keys, n)
			}
		}
	}
}

func TestEmptyStateOffersAdd(t *testing.T) {
	f := newFake(t)
	f.cfg = &config.Config{}
	m := press(t, dash(f))
	if !strings.Contains(screen(m), "No accounts yet") {
		t.Fatal(screen(m))
	}
	m = press(t, m, "a")
	if !strings.Contains(screen(m), "Account name") {
		t.Fatal(screen(m))
	}
}

// A shortened folder path keeps the account column under its heading, also
// when the cut falls inside a double-width character (at one of two
// neighbouring widths it does).
func TestFolderColumnsLineUp(t *testing.T) {
	f := newFake(t)
	f.cfg.SetFolder("/home/me/code/clients/a-long-client-name/services/billing-and-invoicing/api", "work")
	f.cfg.SetFolder("/home/me/side", "side")
	f.cfg.SetFolder("/home/me/代码/客户/一个很长的客户名称/服务/计费和发票/接口", "side")
	for _, width := range []int{60, 61} {
		d := dash(f)
		d.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		m := press(t, drain(d, d.Init()), "right", "right", "right", "right")
		col := -1
		for _, line := range strings.Split(screen(m), "\n") {
			switch i := strings.Index(line, "Account"); {
			case strings.Contains(line, "Folder") && i >= 0:
				col = ansi.StringWidth(line[:i])
			case strings.HasSuffix(strings.TrimSpace(line), "work") || strings.HasSuffix(strings.TrimSpace(line), "side"):
				if got := ansi.StringWidth(line[:strings.LastIndex(line, " ")+1]); got != col {
					t.Errorf("%d columns: account at column %d, heading at %d: %q", width, got, col, line)
				}
			}
		}
		if col < 0 {
			t.Fatal(screen(m))
		}
	}
}

func TestCutLeft(t *testing.T) {
	for _, c := range []struct {
		path string
		w    int
		want string
	}{
		{"~/code/app", 10, "~/code/app"},
		{"~/code/app", 6, "…e/app"},
		{"~/代码/项目", 11, "~/代码/项目"},
		{"~/代码/项目", 6, "…/项目"},
		{"~/代码/项目", 7, "…/项目"}, // the cut falls inside 码, which goes too
		{"~/代码/项目", 8, "…码/项目"},
		{"~/代码/项目", 9, "…码/项目"}, // inside 代
	} {
		if got := cutLeft(c.path, c.w); got != c.want {
			t.Errorf("%q in %d: %q, want %q", c.path, c.w, got, c.want)
		}
	}
}

// The Health tab draws a box per account with a row per area, so where a
// problem is shows at a glance; ↓ moves to the next box.
func TestHealthBoxPerAccount(t *testing.T) {
	f := newFake(t)
	d := dash(f)
	d.width, d.height = 80, 40
	d.tab, d.loaded[tabHealth] = tabHealth, true
	d.health = []doctor.Finding{
		{Level: doctor.OK, Area: "Claude Code", Msg: "Claude Code 2.1.304"},
		{Level: doctor.OK, Profile: "personal", Area: "Login", Msg: "login valid"},
		{Level: doctor.OK, Profile: "personal", Area: "Share links", Msg: "share links OK"},
		{Level: doctor.Info, Profile: "personal", Area: "Folder", Msg: "unknown entries: x.json"},
		{Level: doctor.OK, Profile: "work", Area: "Login", Msg: "login valid"},
		{Level: doctor.Error, Profile: "work", Area: "Share links", Msg: "settings.json is a real file"},
	}
	s := screen(d)
	for _, want := range []string{
		"Checks Claude Code and each account's folder",
		"✔ General   ✔ personal   ✘ work",
		"╭─ ✘ work · 1 problem ─",
		"│ ✔ Folder       OK                                                          │\n │ ℹ              unknown entries: x.json",
		"│ ✘ Share links  settings.json is a real file",
		"1 problem; f repairs",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	for _, l := range strings.Split(s, "\n") {
		if w := ansi.StringWidth(l); w > 80 {
			t.Errorf("wider than 80 (%d): %s", w, l)
		}
	}
	m := press(t, d, "down", "down")
	if c := m.(*Dashboard).cursor[tabHealth]; c != 2 {
		t.Fatalf("cursor %d", c)
	}
	// f repairs only the selected account's box.
	m = press(t, m, "f")
	if s := screen(m); !strings.Contains(s, "Repair what can be repaired in work?") {
		t.Fatal(s)
	}
	m = press(t, m, "enter")
	if !slices.Contains(f.calls, "doctor true work") || !strings.Contains(screen(m), "repaired what could be repaired in work") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
}

func TestEveryTabSaysWhatItIsFor(t *testing.T) {
	if len(tabAbout) != len(tabNames) {
		t.Fatal("a tab has no description")
	}
	for _, a := range tabAbout {
		if len(a) > 79 {
			t.Errorf("wider than the screen: %s", a)
		}
	}
}

func TestAccountsShowFiveHourWeeklyAndFable(t *testing.T) {
	f := newFake(t)
	w := func(p float64) usage.Window { return usage.Window{Percent: p, Known: true} }
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, Limits: &usage.Limits{
		FiveHour: w(50), Weekly: w(25), Scoped: []usage.Scoped{{Name: "Fable", Window: w(100)}}}}
	f.usage["work"] = usage.Report{Name: "work", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(2)}}
	d := dash(f)
	d.width, d.height = 100, 30
	m := drain(d, d.fetchAll(false))
	s := screen(m)
	for _, want := range []string{"5-hour               Weekly               Fable", "███░░░  50%          █▌░░░░  25%          ██████ 100%", "  2%          -                    -"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
}

// Each window says how long until it resets: beside its bar in a wide
// terminal, in place of the bar in a narrow one. An account that holds an
// unused limit reset is marked, and its usage dialog says so.
func TestAccountsShowTimeToReset(t *testing.T) {
	f := newFake(t)
	now := time.Date(2026, 11, 11, 9, 0, 0, 0, time.UTC)
	w := func(p float64, in time.Duration) usage.Window {
		return usage.Window{Percent: p, Known: true, ResetsAt: now.Add(in)}
	}
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, HoldsReset: true, Limits: &usage.Limits{
		FiveHour: w(50, 2*time.Hour+10*time.Minute), Weekly: w(25, 76*time.Hour),
		Scoped: []usage.Scoped{{Name: "Fable", Window: w(100, 30*time.Hour)}}}}
	f.usage["work"] = usage.Report{Name: "work", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(2, 12*time.Hour+30*time.Minute)}}
	for width, wants := range map[int][]string{
		110: {"5-hour               Weekly               Fable", "███░░░  50% 2h 10m   █▌░░░░  25% 3d 4h    ██████ 100% 1d 6h",
			"  2% 12h 30m  -                    -", "↻ limit reset"},
		80: {"5-hour        Weekly        Fable", " 50% 2h 10m    25% 3d 4h    100% 1d 6h", "  2% 12h 30m  -             -"},
	} {
		d := dash(f)
		d.now = func() time.Time { return now }
		d.width, d.height = width, 30
		m := drain(d, d.fetchAll(false))
		s := screen(m)
		for _, want := range wants {
			if !strings.Contains(s, want) {
				t.Errorf("%d columns: missing %q in\n%s", width, want, s)
			}
		}
		for _, line := range strings.Split(s, "\n") {
			// The all-accounts line keeps a short bar; the account rows drop theirs.
			if width == 80 && strings.Contains(line, "█") && !strings.Contains(line, "All accounts") {
				t.Errorf("80 columns keeps the bars:\n%s", s)
			}
		}
		for _, line := range strings.Split(s, "\n") {
			if strings.Contains(line, "limit reset") { // the legend
				continue
			}
			if marked := strings.Contains(line, "↻"); marked != strings.Contains(line, "1. personal") {
				t.Errorf("%d columns: the reset mark: %q", width, line)
			}
		}
		if s := screen(press(t, m, "u")); !strings.Contains(s, "5-hour        ██████████░░░░░░░░░░  50%  resets in 2h 10m") ||
			!strings.Contains(s, "Holds an unused limit reset") {
			t.Errorf("%d columns: usage of personal:\n%s", width, s)
		}
		if s := screen(press(t, m, "esc", "down", "u")); !strings.Contains(s, "Usage of work") || strings.Contains(s, "Holds an unused") {
			t.Errorf("usage of work, which holds no reset:\n%s", s)
		}
	}
}

// The program sends Redraw each minute: the times to a reset count down
// while the dashboard is left open.
func TestRedrawCountsDown(t *testing.T) {
	f := newFake(t)
	now := time.Date(2026, 11, 11, 9, 0, 0, 0, time.UTC)
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, Limits: &usage.Limits{
		FiveHour: usage.Window{Percent: 50, Known: true, ResetsAt: now.Add(130 * time.Minute)}}}
	d := dash(f)
	d.now = func() time.Time { return now }
	d.width, d.height = 80, 24
	m := drain(d, d.fetchAll(false))
	if s := screen(m); !strings.Contains(s, " 50% 2h 10m") {
		t.Fatal(s)
	}
	now = now.Add(time.Minute)
	m, cmd := m.Update(Redraw{})
	if s := screen(m); cmd != nil || !strings.Contains(s, " 50% 2h 9m") {
		t.Fatalf("%v\n%s", cmd != nil, s)
	}
}

// Opening the dashboard shows the saved usage of an account whose access
// token has expired at once, then looks it up again as r does, which renews
// the token: the account need not be started for its usage to be current. One
// that still is expired is not asked a third time.
func TestOpeningRenewsAnExpiredToken(t *testing.T) {
	f := newFake(t)
	report := func(s usage.Status, pct float64) usage.Report {
		return usage.Report{Status: s, Limits: &usage.Limits{Weekly: usage.Window{Percent: pct, Known: true}}}
	}
	f.usage = map[string]usage.Report{"personal": report(usage.StatusExpired, 11), "work": report(usage.StatusOK, 22), "side": report(usage.StatusExpired, 33)}
	f.fresh = map[string]usage.Report{"personal": report(usage.StatusOK, 44)}
	d := dash(f)
	d.width, d.height = 100, 30
	m, renew := d.Update(d.fetchUsage("personal", false)())
	if s := screen(m); !strings.Contains(s, " 11%") || renew == nil {
		t.Fatalf("the saved usage waits for the renewal:\n%s", s)
	}
	if s := screen(drain(m, renew)); !strings.Contains(s, " 44%") || strings.Contains(s, " 11%") {
		t.Fatalf("not renewed:\n%s", s)
	}
	f.asked = nil
	drain(d, d.fetchAll(false))
	if want := []string{"personal false", "personal true", "work false", "side false", "side true"}; !slices.Equal(f.asked, want) {
		t.Fatalf("lookups %q, want %q", f.asked, want)
	}
	// Renewing a login another folder holds too would log that one out.
	f.asked, f.same = nil, map[string]string{"personal": "work"}
	drain(d, d.fetchUsage("personal", false))
	if want := []string{"personal false"}; !slices.Equal(f.asked, want) {
		t.Fatalf("a copied login: lookups %q, want %q", f.asked, want)
	}
}

// An expired access token renews itself; only a login that needs
// `ccam login` reads "login expired".
func TestExpiredTokenIsNotAnExpiredLogin(t *testing.T) {
	f := newFake(t)
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusExpired, Err: "access token expired; `ccam personal` renews it when it starts"}
	f.usage["work"] = usage.Report{Name: "work", Status: usage.StatusExpired, Err: "login expired → `ccam login work`"}
	f.usage["side"] = usage.Report{Name: "side", Status: usage.StatusExpired, Err: "login may be lost: the renewed login could not be saved"}
	d := dash(f)
	d.width, d.height = 100, 30
	s := screen(drain(d, d.fetchAll(false)))
	for name, want := range map[string]string{"personal": "token expired", "work": "login expired", "side": "login may be lost"} {
		line := ""
		for _, l := range strings.Split(s, "\n") {
			if strings.Contains(l, " "+name+" ") {
				line = l
			}
		}
		if !strings.Contains(line, want) || want != "login expired" && strings.Contains(line, "login expired") {
			t.Errorf("%s: want %q in %q", name, want, line)
		}
	}
}

// `ccam doctor` into a pipe: plain text, nothing wrapped or cut, and every
// box as wide as the widest.
func TestHealthReportForAPipe(t *testing.T) {
	long := strings.Repeat("x", 120)
	lines := HealthReport([]doctor.Finding{
		{Level: doctor.OK, Area: "Claude Code", Msg: "2.1.304"},
		{Level: doctor.Warn, Profile: "a", Area: "Share links", Msg: long},
	}, 0, false)
	out := strings.Join(lines, "\n")
	if strings.Contains(out, "\x1b[") || !strings.Contains(out, long) || !strings.Contains(out, "✔ General   ⚠ a") {
		t.Fatal(out)
	}
	w := ansi.StringWidth(lines[2])
	for _, l := range lines[2:] {
		if ansi.StringWidth(l) != w {
			t.Fatalf("boxes of different widths:\n%s", out)
		}
	}
}

// A newer release is recommended under the title; U asks, then updates.
func TestOffersANewerRelease(t *testing.T) {
	f := newFake(t)
	m := tea.Model(dash(f))
	m = drain(m, m.Init())
	if s := screen(m); strings.Contains(s, "is available") {
		t.Fatalf("no newer release, but:\n%s", s)
	}
	m = press(t, m, "U")
	if m.(*Dashboard).dlg != nil {
		t.Fatal("U without a newer release opened a dialog")
	}

	f.newer = "v0.11.0"
	d := dash(f)
	m = drain(d, d.Init())
	if s := screen(m); !strings.Contains(s, "● ccam 0.11.0 is available (you have v0.9.0) · press U to update") {
		t.Fatal(s)
	}
	m = press(t, m, "U")
	if s := screen(m); !strings.Contains(s, "Update ccam v0.9.0 → 0.11.0?") {
		t.Fatal(s)
	}
	m = press(t, m, "enter")
	s := screen(m)
	if !slices.Contains(f.calls, "update") || !strings.Contains(s, "ccam 0.11.0 is installed; quit and start ccam again") || strings.Contains(s, "is available") {
		t.Fatalf("%v\n%s", f.calls, s)
	}

	// A failed update says why and keeps the offer.
	f.updErr = fmt.Errorf("/usr/bin/ccam was installed by a package")
	d = dash(f)
	m = press(t, drain(d, d.Init()), "U", "enter")
	if s := screen(m); !strings.Contains(s, "installed by a package") || !strings.Contains(s, "is available") {
		t.Fatal(s)
	}
}

// In a folder reached through a symbolic link the dashboard finds the rule
// `ccam folder` stored (with links resolved) as a launch does, and a rule
// set here is stored the same way, so the CLI can match and remove it.
func TestFolderRulesThroughASymlink(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	link := filepath.Join(base, "link")
	os.Mkdir(real, 0o700)
	if err := os.Symlink(real, link); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	resolved, err := filepath.EvalSymlinks(real) // macOS: /var is /private/var
	if err != nil {
		t.Fatal(err)
	}
	at := func(f *fake) *Dashboard {
		d := NewDashboard(f, f.cfg, link, "v0.9.0")
		d.tickEvery = 0
		return d
	}
	f := newFake(t)
	f.cfg.SetFolder(resolved, "side")
	if r := press(t, at(f), "enter").(*Dashboard).Result(); r.Profile != "side" {
		t.Fatalf("Enter in the linked folder starts %q, want side", r.Profile)
	}
	if s := screen(press(t, at(f), "right", "right", "right", "right")); !strings.Contains(s, "uses side") {
		t.Fatalf("the Folders tab does not see the rule:\n%s", s)
	}

	// A rule set here is the resolved folder's.
	f = newFake(t)
	press(t, at(f), "right", "right", "right", "right", "n", "down", "enter")
	if len(f.cfg.Folders) != 1 || f.cfg.Folders[0].Path != resolved || f.cfg.Folders[0].Account != "work" {
		t.Fatalf("stored %+v, want work for %s", f.cfg.Folders, resolved)
	}

	// A rule an older dashboard stored for the link itself still counts.
	f = newFake(t)
	f.cfg.SetFolder(link, "side")
	if r := press(t, at(f), "enter").(*Dashboard).Result(); r.Profile != "side" {
		t.Fatalf("a rule for the link: Enter starts %q", r.Profile)
	}
}

// Down on the Health tab while it still checks left the cursor at -1, and
// f then crashed the dashboard.
func TestHealthDownWhileChecking(t *testing.T) {
	f := newFake(t)
	d := dash(f)
	d.width, d.height = 80, 40
	d.tab, d.loaded[tabHealth] = tabHealth, true
	m := press(t, d, "down")
	m, _ = m.Update(healthMsg{findings: []doctor.Finding{
		{Level: doctor.Error, Profile: "work", Area: "Share links", Msg: "settings.json is a real file"},
		{Level: doctor.OK, Profile: "personal", Area: "Login", Msg: "login valid"},
	}})
	if c := m.(*Dashboard).cursor[tabHealth]; c != 0 {
		t.Fatalf("cursor %d", c)
	}
	if s := screen(press(t, m, "f")); !strings.Contains(s, "Repair what can be repaired in work?") {
		t.Fatal(s)
	}
}

// Ctrl+C while a change is applied waits for it: quitting halfway would
// leave the moves half done.
func TestCtrlCWaitsForAChange(t *testing.T) {
	f := newFake(t)
	d := dash(f)
	d.busy = "Applying…"
	ctrlC := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	if _, cmd := d.Update(ctrlC); cmd != nil {
		if _, quit := cmd().(tea.QuitMsg); quit {
			t.Fatal("quit in the middle of a change")
		}
	}
	if s := screen(d); !strings.Contains(s, "ccam quits when it is done") {
		t.Fatal(s)
	}
	_, cmd := d.Update(doneMsg{})
	if cmd == nil {
		t.Fatal("did not quit once the change was done")
	}
	if _, quit := cmd().(tea.QuitMsg); !quit {
		t.Fatal("did not quit once the change was done")
	}
}

// A release U installed is not offered again by the dashboard that comes
// back after an add or a login: this process still runs the old one.
func TestKeepsAnInstalledUpdate(t *testing.T) {
	f := newFake(t)
	f.newer = "v0.11.0"
	d := dash(f)
	m := press(t, drain(d, d.Init()), "U", "enter")
	tag := m.(*Dashboard).Installed()
	if tag != "0.11.0" {
		t.Fatalf("installed %q", tag)
	}
	f.calls = nil
	d = dash(f)
	d.KeepInstalled(tag)
	m = drain(d, d.Init())
	s := screen(m)
	if strings.Contains(s, "is available") || !strings.Contains(s, "ccam 0.11.0 is installed; quit and start ccam again") {
		t.Fatal(s)
	}
	m = press(t, m, "U")
	if m.(*Dashboard).dlg != nil || slices.Contains(f.calls, "update") {
		t.Fatalf("offered again: %v", f.calls)
	}
	if s := screen(press(t, m, "?")); strings.Contains(s, "update ccam") {
		t.Fatal(s)
	}
}

// The Accounts tab's key line names r; a narrower screen leaves out the
// last keys first, never "? for shortcuts".
func TestAccountsKeyLineFits(t *testing.T) {
	f := newFake(t)
	for _, c := range []struct {
		width int
		want  string
	}{
		{120, " enter to launch · n for most room · r to refresh · a to add · s for groups · ? for shortcuts"},
		{93, " enter to launch · n for most room · r to refresh · a to add · s for groups · ? for shortcuts"},
		{92, " enter to launch · n for most room · r to refresh · a to add · ? for shortcuts"},
		{80, " enter to launch · n for most room · r to refresh · a to add · ? for shortcuts"},
		{40, " enter to launch · ? for shortcuts"},
	} {
		d := dash(f)
		d.Update(tea.WindowSizeMsg{Width: c.width, Height: 24})
		lines := strings.Split(screen(d), "\n")
		if got := strings.TrimRight(lines[len(lines)-1], " "); got != c.want {
			t.Errorf("width %d:\n got %q\nwant %q", c.width, got, c.want)
		}
	}
}

// Below 40x8 the dashboard says it needs more room; from there up every
// line fits, the key line included, even with a long error.
func TestSmallTerminals(t *testing.T) {
	f := newFake(t)
	f.agents = sampleAgents(time.Now())
	for _, size := range [][2]int{{39, 24}, {30, 24}, {10, 24}, {80, 7}, {80, 3}, {20, 2}, {40, 8}, {60, 9}, {80, 10}} {
		for _, keys := range [][]string{{}, {"?"}, {"x"}, {"right"}, {"right", "down", "x"}} {
			d := dash(f)
			d.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m := press(t, drain(d, d.Init()), keys...)
			if size == [2]int{60, 9} {
				m.(*Dashboard).notice = notice{text: strings.Repeat("an error that says at length what to do next ", 6), err: true}
			}
			out := m.(*Dashboard).render()
			lines := strings.Split(out, "\n")
			if len(lines) > size[1] {
				t.Errorf("%v %v: %d lines", size, keys, len(lines))
			}
			for _, l := range lines {
				if w := ansi.StringWidth(l); w > size[0] {
					t.Errorf("%v %v: line of %d: %q", size, keys, w, ansi.Strip(l))
				}
			}
			small := size[0] < 40 || size[1] < 8
			if small != strings.Contains(out, "Too small") {
				t.Errorf("%v: %q", size, ansi.Strip(out))
			}
			if !small && len(keys) == 0 && !strings.Contains(ansi.Strip(lines[len(lines)-1]), "enter to launch") {
				t.Errorf("%v: no key line: %q", size, ansi.Strip(out))
			}
		}
	}
}

// ccam doctor in a narrow terminal keeps every word: the boxes stay wide
// enough for their text, and the terminal wraps the lines. From the
// narrowest box up, every line fits, also auto_switch's seat line with
// its long link.
func TestHealthReportKeepsTextWhenNarrow(t *testing.T) {
	fs := []doctor.Finding{
		{Level: doctor.OK, Area: "Claude Code", Msg: "Claude Code 2.1.306 (/home/me/.local/bin/claude)"},
		{Level: doctor.Info, Area: "auto_switch", Msg: `Claude Team seats (work): auto_switch moves a session between seats of one organization. Anthropic's help center says "Each seat on a Team plan is assigned to one named individual, and only that person may use it." and "Users can't route their work through another user's account to use that user's remaining usage." Whether you use it there is your call: https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129`},
		{Level: doctor.Warn, Profile: "work", Area: "Share links", Msg: "settings.json is a real file, not a link to the group's copy"},
	}
	strip := strings.NewReplacer(" ", "", "│", "", "╭", "", "╮", "", "╰", "", "╯", "", "─", "", "\n", "")
	for _, w := range []int{19, 20, 25, 30, 31, 40, 79, 120} {
		lines := HealthReport(fs, w, false)
		out := strip.Replace(ansi.Strip(strings.Join(lines, "\n")))
		for _, f := range fs {
			if !strings.Contains(out, strings.ReplaceAll(f.Msg, " ", "")) {
				t.Errorf("width %d lost text of %q:\n%s", w, f.Msg, strings.Join(lines, "\n"))
			}
		}
		for _, l := range lines {
			if w >= healthMinBoxW+2 && ansi.StringWidth(l) > w {
				t.Errorf("width %d: a line of %d: %q", w, ansi.StringWidth(l), l)
			}
		}
	}
}

// The end of the tab line says whether auto_switch is on, on every tab,
// right-aligned with the last column free. Windows ignores the setting, so
// there it says nothing (the Health tab does).
func TestTabLineSaysWhetherAutoSwitchIsOn(t *testing.T) {
	f := newFake(t)
	tabLine := func(d *Dashboard) (plain, raw string) {
		lines := strings.Split(d.render(), "\n")
		i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(ansi.Strip(l), "Extensions") })
		return ansi.Strip(lines[i]), lines[i]
	}
	for _, tc := range []struct {
		goos, label string // label "": none
		on          bool
		styled      func(Theme) string
	}{
		{"linux", "auto_switch off", false, func(t Theme) string { return t.dim().Render("auto_switch off") }},
		{"darwin", "auto_switch on", true, func(t Theme) string { return t.accent().Render("auto_switch on") }},
		{"windows", "", true, nil},
	} {
		f.cfg.AutoSwitch = tc.on
		d := dash(f)
		d.goos = tc.goos
		d.width = 101
		for tab := range tabNames {
			d.tab = tab
			plain, raw := tabLine(d)
			n := strings.Count(screen(d), "auto_switch")
			if tab == tabSettings {
				n-- // the tab has a row of its own for the setting
			}
			before, labelled := strings.CutSuffix(plain, tc.label)
			if tc.label == "" && n != 0 || tc.label != "" && (n != 1 || !labelled || ansi.StringWidth(plain) != d.width-1 ||
				!strings.HasSuffix(strings.TrimRight(before, " "), "Settings") || !strings.HasSuffix(raw, tc.styled(d.theme))) {
				t.Fatalf("%s, auto_switch %v, tab %d: %q", tc.goos, tc.on, tab, plain)
			}
		}
		// The Accounts tab keeps its legend in 80 columns.
		d.tab, d.width = tabAccounts, 80
		if s := screen(d); !strings.Contains(strings.Split(s, "\n")[0], "default · ▸ this folder · • running") {
			t.Fatalf("%s: the legend is gone:\n%s", tc.goos, s)
		}
	}
	// Narrower than the label needs, it is left out, not cut: "on" needs
	// 91 columns and "off" 92.
	for _, tc := range []struct {
		on    bool
		label string
		least int
	}{{true, "auto_switch on", 91}, {false, "auto_switch off", 92}} {
		f.cfg.AutoSwitch = tc.on
		d := dash(f)
		d.goos = "linux"
		d.width = tc.least - 1
		if plain, _ := tabLine(d); !strings.HasSuffix(strings.TrimRight(plain, " "), "Settings") || strings.Contains(screen(d), "auto_s") {
			t.Fatalf("%d columns: %q", d.width, plain)
		}
		d.width = tc.least
		if plain, _ := tabLine(d); !strings.HasSuffix(plain, tc.label) || ansi.StringWidth(plain) != d.width-1 {
			t.Fatalf("%d columns: %q", d.width, plain)
		}
	}
}

// The Settings tab's Use priorities row turns use_priority on and off, p
// sets the selected account's priority, and n then takes the lowest number
// with room.
func TestPriority(t *testing.T) {
	f := newFake(t)
	w := func(p float64) usage.Window { return usage.Window{Percent: p, Known: true} }
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(70), Weekly: w(10)}}
	f.usage["work"] = usage.Report{Name: "work", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(20), Weekly: w(100)}}
	f.usage["side"] = usage.Report{Name: "side", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(40), Weekly: w(30)}}
	d := dash(f)
	m := drain(d, d.Init())
	m = press(t, m, "p")
	m = typeText(t, m, "x")
	m = press(t, m, "enter")
	if !strings.Contains(screen(m), "a whole number") || f.cfg.Profiles[0].Priority != 0 {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	m = press(t, m, "backspace")
	m = typeText(t, m, "1")
	m = press(t, m, "enter")
	if f.cfg.Profiles[0].Priority != 1 || !strings.Contains(screen(m), "personal has priority 1") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	// Off, the priority is kept but not used: side has the most room.
	if strings.Contains(screen(m), "Prio") {
		t.Fatal(screen(m))
	}
	press(t, m, "down", "n") // from work, which n never takes itself
	if r := d.Result(); r.Profile != "side" {
		t.Fatalf("priority off: %+v", r)
	}
	d = dash(f)
	d.Update(tea.WindowSizeMsg{Width: 120, Height: 24}) // room for "priority on" in the tab line
	m = drain(d, d.Init())
	m = press(t, m, "left", "enter", "right") // Settings, turn it on, Accounts
	if !f.cfg.UsePriority || !strings.Contains(screen(m), "priority on") || !strings.Contains(screen(m), "Prio") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	press(t, m, "down", "n")
	if r := d.Result(); r.Profile != "personal" {
		t.Fatalf("priority on: %+v", r)
	}
	d = dash(f)
	m = drain(d, d.Init())
	m = press(t, m, "p", "backspace", "enter") // empty: no priority
	if f.cfg.Profiles[0].Priority != 0 || !strings.Contains(screen(m), "personal has no priority") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	m = press(t, m, "left", "enter", "right")
	if f.cfg.UsePriority || strings.Contains(screen(m), "priority on") || strings.Contains(screen(m), "Prio") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
}

// tabLineOf is the plain line of the screen that holds the tab names,
// without the spaces at its end.
func tabLineOf(m tea.Model) string {
	for _, l := range strings.Split(screen(m), "\n") {
		if strings.Contains(l, "Extensions") {
			return strings.TrimRight(l, " ")
		}
	}
	return ""
}

// In a narrow terminal the tab line's labels drop from the front, priority
// first, then the strategy; none is cut.
func TestStrategyLabelFits(t *testing.T) {
	f := newFake(t)
	f.cfg.UsePriority, f.cfg.AutoStrategy, f.cfg.AutoSwitch = true, "expiring-weekly", false
	d := dash(f)
	d.goos = "linux"
	for width := 80; width <= 160; width++ {
		d.width = width
		line := tabLineOf(d)
		pri, by, sw := strings.Contains(line, "priority on"), strings.Contains(line, "by weekly reset"), strings.HasSuffix(line, "auto_switch off")
		if ansi.StringWidth(line) > width-1 || pri && !by || by && !sw || !sw && !strings.HasSuffix(line, "Settings") {
			t.Fatalf("%d columns: %q", width, line)
		}
		if width == 160 && !(pri && by && sw) {
			t.Fatalf("%d columns: %q", width, line)
		}
	}
}

var anOffer = fakeOffer{lines: []homesync.Line{{Item: "skills/", Text: "new: alpha"}, {Item: "settings.json", Text: "adds hooks.SessionStart"}}, accounts: []string{"personal", "work"}}

// clock is a dashboard clock the test moves.
type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

// homeDashAt is a dashboard whose check found f.home, after its first
// commands, at the moment the offer opened.
func homeDashAt(f *fake) (tea.Model, *clock) {
	d := dash(f)
	c := &clock{t: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}
	d.now = c.now
	d.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return drain(d, d.Init()), c
}

// homeDash is homeDashAt a second later, when keys reach the offer.
func homeDash(f *fake) tea.Model {
	m, c := homeDashAt(f)
	c.t = c.t.Add(time.Second)
	return m
}

func noticeOf(m tea.Model) notice { return m.(*Dashboard).notice }

func TestHomeDialog(t *testing.T) {
	f := newFake(t)
	f.home, f.homeRes = anOffer, homesync.Result{Accounts: []string{"personal", "work"}}
	m := homeDash(f)
	s := screen(m)
	for _, want := range []string{"~/.claude changed", "Since ccam last looked, ~/.claude gained:", "skills/        new: alpha", "settings.json  adds hooks.SessionStart",
		"Copy them into every account (personal, work)?", "1. Copy into every account", "2. No, skip these changes"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q:\n%s", want, s)
		}
	}
	m = press(t, m, "enter")
	if !slices.Contains(f.calls, "home apply") || noticeOf(m).text != "copied from ~/.claude into personal, work" {
		t.Fatalf("%v %+v", f.calls, noticeOf(m))
	}
	if strings.Contains(screen(m), "~/.claude changed") {
		t.Fatal("the dialog stayed open")
	}

	f = newFake(t)
	f.home, f.homeRes = anOffer, homesync.Result{Accounts: []string{"personal", "work"}, Kept: 2, Held: []string{"side"}}
	m = press(t, homeDash(f), "enter")
	if want := "copied from ~/.claude into personal, work; 2 files differ in the accounts and stay as they are; MCP servers wait until no session runs in side"; noticeOf(m).text != want {
		t.Fatalf("%q", noticeOf(m).text)
	}
}

func TestHomeDialogSkipAndEsc(t *testing.T) {
	f := newFake(t)
	f.home = anOffer
	m := press(t, homeDash(f), "2")
	if !slices.Contains(f.calls, "home skip") || noticeOf(m).text != "skipped; ccam asks again when ~/.claude changes" {
		t.Fatalf("%v %+v", f.calls, noticeOf(m))
	}

	f = newFake(t)
	f.home = anOffer
	m = press(t, homeDash(f), "esc")
	if strings.Contains(screen(m), "~/.claude changed") || len(f.calls) != 0 {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	m = press(t, m, "j")
	if strings.Contains(screen(m), "~/.claude changed") {
		t.Fatal("offered twice")
	}
}

func TestHomeDialogWaits(t *testing.T) {
	f := newFake(t)
	m := press(t, homeDash(f), "o")
	m, _ = m.Update(homeMsg{offer: anOffer})
	if s := screen(m); !strings.Contains(s, "Launch personal") || strings.Contains(s, "~/.claude changed") {
		t.Fatalf("%s", s)
	}
	m = press(t, m, "esc")
	if s := screen(m); !strings.Contains(s, "~/.claude changed") {
		t.Fatalf("not offered after the other dialog closed:\n%s", s)
	}
}

func TestHomeFirstTime(t *testing.T) {
	f := newFake(t)
	o := anOffer
	o.first = true
	f.home = o
	s := screen(homeDash(f))
	for _, want := range []string{"Copy from ~/.claude", "~/.claude has what the accounts lack:"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q:\n%s", want, s)
		}
	}
}

func TestHomeCheckError(t *testing.T) {
	f := newFake(t)
	f.homeErr = errors.New("boom")
	m := homeDash(f)
	if n := noticeOf(m); n.text != "could not check ~/.claude: boom" || !n.err {
		t.Fatalf("%+v", n)
	}
	if strings.Contains(screen(m), "~/.claude changed") {
		t.Fatal("a dialog after an error")
	}
}

func TestHomeDialogIgnoresEarlyKeys(t *testing.T) {
	f := newFake(t)
	f.home = anOffer
	m, c := homeDashAt(f)
	// Keys meant for the dashboard, typed as the offer opens.
	m = press(t, m, "enter", "2", "esc")
	if len(f.calls) != 0 || !strings.Contains(screen(m), "~/.claude changed") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	c.t = c.t.Add(time.Second)
	press(t, m, "enter")
	if !slices.Contains(f.calls, "home apply") {
		t.Fatalf("%v", f.calls)
	}
}

// totalOf is the all-accounts line of the screen and its index; -1 when
// there is none.
func totalOf(m tea.Model) (string, int) {
	for i, l := range strings.Split(screen(m), "\n") {
		if strings.HasPrefix(l, " All accounts (") || strings.HasPrefix(l, " All (") {
			return l, i
		}
	}
	return "", -1
}

func usageFake(t *testing.T) *fake {
	f := newFake(t)
	w := func(p float64) usage.Window { return usage.Window{Percent: p, Known: true} }
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(70), Weekly: w(10),
		Scoped: []usage.Scoped{{Name: "Fable", Window: w(100)}}}}
	f.usage["work"] = usage.Report{Name: "work", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(20), Weekly: w(100)}}
	return f
}

func sized(f *fake, width int) tea.Model {
	d := dash(f)
	d.Update(tea.WindowSizeMsg{Width: width, Height: 40})
	return drain(d, d.Init())
}

func TestTotalUsageLine(t *testing.T) {
	f := usageFake(t)
	m := sized(f, 120)
	line, i := totalOf(m)
	for _, want := range []string{"All accounts (2 of 3)", "5-hour", " 45%", "Weekly", " 55%", "Fable", "100%"} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %q in %q", want, line)
		}
	}
	if !strings.Contains(line, "█") {
		t.Errorf("no bars on a wide screen: %q", line)
	}
	if head := strings.Index(screen(m), "# Account"); i < 0 || head < strings.Index(screen(m), line) {
		t.Errorf("the line is not above the table:\n%s", screen(m))
	}

	f.usage["side"] = usage.Report{Name: "side", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: usage.Window{Known: true}, Weekly: usage.Window{Known: true}}}
	line, _ = totalOf(sized(f, 120))
	for _, want := range []string{"All accounts (3)", " 30%", " 37%", "100%"} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %q in %q", want, line)
		}
	}
}

func TestTotalUsageLineNarrow(t *testing.T) {
	line, _ := totalOf(sized(usageFake(t), 80))
	if ansi.StringWidth(line) > 80 || !strings.Contains(line, "Fable") || !strings.Contains(line, "100%") || strings.Contains(line, symMore) {
		t.Errorf("%d %q", ansi.StringWidth(line), line)
	}
	if !strings.ContainsAny(line, "█░") {
		t.Errorf("80 columns: no bars in %q", line)
	}
	// Where "All accounts (2 of 3)" would cut the line, a shorter label
	// keeps it whole.
	for _, width := range []int{58, 54} {
		line, _ = totalOf(sized(usageFake(t), width))
		if !strings.HasPrefix(line, " All (2 of 3)  5-hour") || strings.Contains(line, symMore) || !strings.HasSuffix(line, "100%") {
			t.Errorf("%d columns: %q", width, line)
		}
	}
	line, _ = totalOf(sized(usageFake(t), 70))
	if strings.ContainsAny(line, "█░") || !strings.Contains(line, " 45%") || !strings.Contains(line, " 55%") || !strings.Contains(line, "100%") {
		t.Errorf("%q", line)
	}
}

func TestTotalUsageLineNoData(t *testing.T) {
	d := dash(newFake(t))
	d.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	line, _ := totalOf(d)
	if !strings.Contains(line, "All accounts (0 of 3)") || strings.Count(line, " -") < 3 {
		t.Errorf("%q", line)
	}
}

func TestTotalUsageLineOneAccount(t *testing.T) {
	f := usageFake(t)
	f.cfg.Profiles = f.cfg.Profiles[:1]
	if line, _ := totalOf(sized(f, 120)); line != "" {
		t.Errorf("%q", line)
	}
}

func TestTotalUsageCursor(t *testing.T) {
	f := usageFake(t)
	d := dash(f)
	d.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m := drain(d, d.Init())
	press(t, m, "j", "enter")
	if r := d.Result(); r.Action != Launch || r.Profile != "work" {
		t.Fatalf("%+v", r)
	}
}

func TestTotalUsageKeepsTheSelectedRowInView(t *testing.T) {
	d := dash(usageFake(t))
	d.Update(tea.WindowSizeMsg{Width: 120, Height: 10})
	m := press(t, drain(d, d.Init()), "j")
	if s := screen(m); !strings.Contains(s, "❯ 2. work") {
		t.Fatalf("the selected row is off screen:\n%s", s)
	}
}

// Copying from ~/.claude changes what the Extensions and Health tabs show,
// so they load again.
func TestHomeCopyReloadsTabs(t *testing.T) {
	f := newFake(t)
	f.homeRes = homesync.Result{Accounts: []string{"personal"}}
	m, c := homeDashAt(f)
	// Settings, Health, Sign-ins, Extensions, and back to Health.
	m = press(t, m, "left", "left", "left", "left", "right", "right")
	if !m.(*Dashboard).loaded[tabExtensions] {
		t.Fatal("Extensions was not opened")
	}
	doctor := func() int {
		n := 0
		for _, call := range f.calls {
			if strings.HasPrefix(call, "doctor ") {
				n++
			}
		}
		return n
	}
	if doctor() != 1 {
		t.Fatalf("%v", f.calls)
	}
	m = drain(m.Update(homeMsg{offer: anOffer}))
	c.t = c.t.Add(time.Second)
	m = press(t, m, "enter")
	if !slices.Contains(f.calls, "home apply") || doctor() != 2 {
		t.Errorf("Health was not checked again after copying: %v", f.calls)
	}
	if m.(*Dashboard).loaded[tabExtensions] {
		t.Error("Extensions keeps what it showed before copying")
	}
}

// The notice counts the MCP servers that stay as the accounts have them.
func TestHomeNoticeCountsServers(t *testing.T) {
	for _, c := range []struct {
		r    homesync.Result
		want string
	}{
		{homesync.Result{KeptServers: 1}, "nothing was copied from ~/.claude; 1 MCP server differs in the accounts and stays as it is"},
		{homesync.Result{Accounts: []string{"side"}, Kept: 2, KeptServers: 1}, "copied from ~/.claude into side; 2 files and 1 MCP server differ in the accounts and stay as they are"},
	} {
		if got := homeNotice(c.r); got != c.want {
			t.Errorf("%+v: %q", c.r, got)
		}
	}
}

// When the accounts do not all fit, "↑ N more" and "↓ N more" count the
// accounts out of view, and the all-accounts line and the column heads stay
// where there is room for them and three lines of accounts.
func TestAccountsScrollCountsAccounts(t *testing.T) {
	f := usageFake(t)
	for i := 4; i <= 6; i++ {
		f.cfg.Profiles = append(f.cfg.Profiles, config.Profile{Name: fmt.Sprintf("extra%d", i), Slot: i})
	}
	var names []string
	for _, p := range f.cfg.Profiles {
		names = append(names, fmt.Sprintf("%d. %s", p.Slot, p.Name))
	}
	marker := regexp.MustCompile(`([↑↓]) (\d+) more`)
	tested := false
	for height := 30; height >= 8; height-- {
		for _, down := range []int{0, 3, 5} {
			d := dash(f)
			d.Update(tea.WindowSizeMsg{Width: 120, Height: height})
			m := drain(d, d.Init())
			for range down {
				m = press(t, m, "down")
			}
			s := screen(m)
			shown := 0
			for _, n := range names {
				if strings.Contains(s, n) {
					shown++
				}
			}
			hidden, markers := 0, marker.FindAllStringSubmatch(s, -1)
			for _, mk := range markers {
				n, _ := strconv.Atoi(mk[2])
				hidden += n
			}
			// With one line for the accounts, both markers would need it.
			if shown+len(markers) >= 2 && shown+hidden != len(names) {
				t.Errorf("height %d, cursor %d: %d accounts shown, the markers count %d:\n%s", height, down, shown, hidden, s)
			}
			if shown < len(names) && shown+len(markers) >= 4 {
				tested = true
				if _, i := totalOf(m); i < 0 || !strings.Contains(s, "# Account") {
					t.Errorf("height %d, cursor %d: the line or the heads scrolled away:\n%s", height, down, s)
				}
			}
		}
	}
	if !tested {
		t.Fatal("no height hid an account with room for the heads")
	}
}

// openSettings is a dashboard on the Settings tab, the last one: left wraps
// to it from Accounts. goos is the system the dashboard believes it runs on.
func openSettings(t *testing.T, f *fake, goos string, width, height int) (*Dashboard, tea.Model) {
	t.Helper()
	d := dash(f)
	d.goos = goos
	d.now = func() time.Time { return time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC) }
	d.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return d, press(t, drain(d, d.Init()), "left")
}

// cursorLine is the last line of the screen that holds the cursor mark: on
// the Settings tab its row, and in a dialog its option (which comes after).
func cursorLine(m tea.Model) string {
	lines := strings.Split(screen(m), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], symCursor) {
			return lines[i]
		}
	}
	return ""
}

// lineHolding is the first line of the screen that holds s, or "".
func lineHolding(m tea.Model, s string) string {
	for _, l := range strings.Split(screen(m), "\n") {
		if strings.Contains(l, s) {
			return l
		}
	}
	return ""
}

// The Settings tab lists the choices that cover all accounts under three
// headings; ↑/↓ move between the six options, never onto a heading.
func TestSettingsTab(t *testing.T) {
	f := newFake(t)
	_, m := openSettings(t, f, "linux", 120, 30)
	s := screen(m)
	for _, want := range []string{"Priority", "Choose accounts by", "At a usage limit", "Use priorities", "auto_switch"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q:\n%s", want, s)
		}
	}
	for _, st := range strategies {
		if !strings.Contains(s, st.name) || !strings.Contains(s, st.about) {
			t.Errorf("no strategy %q:\n%s", st.name, s)
		}
	}
	if l := cursorLine(m); !strings.Contains(l, "Use priorities") {
		t.Fatalf("the cursor starts on %q", l)
	}
	for _, tc := range []struct{ keys, want string }{
		{"down", "Most room now"}, {"end", "auto_switch"}, {"home", "Use priorities"},
	} {
		m = press(t, m, tc.keys)
		if l := cursorLine(m); !strings.Contains(l, tc.want) {
			t.Fatalf("after %s the cursor is on %q, want %q", tc.keys, l, tc.want)
		}
	}
	if m = press(t, m, "up"); !strings.Contains(cursorLine(m), "Use priorities") {
		t.Fatalf("up at the top moved to %q", cursorLine(m))
	}
	// The cursor passes the six options, and skips the headings between them.
	var seen []string
	for range 6 {
		seen = append(seen, strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(cursorLine(m)), symCursor)))
		m = press(t, m, "down")
	}
	for i, want := range []string{"Use priorities", "Most room now", "Weekly reset soonest", "5-hour reset soonest", "Even weekly use", "auto_switch"} {
		if !strings.Contains(seen[i], want) {
			t.Errorf("row %d is %q, want %q", i, seen[i], want)
		}
	}
	if !strings.Contains(cursorLine(m), "auto_switch") {
		t.Errorf("down at the end moved to %q", cursorLine(m))
	}
	if s := screen(m); !strings.Contains(s, "enter to change") {
		t.Errorf("no key line:\n%s", s)
	}
	if s := screen(press(t, m, "?")); !strings.Contains(s, "turn on or off, or choose") {
		t.Errorf("no help row:\n%s", s)
	}

	// A short screen scrolls to the cursor.
	_, m = openSettings(t, newFake(t), "linux", 80, 12)
	m = press(t, m, "end")
	if l := cursorLine(m); !strings.Contains(l, "auto_switch") {
		t.Fatalf("at 80x12 the cursor row is out of view:\n%s", screen(m))
	}
}

// Enter on Use priorities turns use_priority on and off, saved at once.
func TestSettingsPriority(t *testing.T) {
	f := newFake(t)
	_, m := openSettings(t, f, "linux", 120, 30)
	m = press(t, m, "enter")
	if !f.cfg.UsePriority || f.calls[len(f.calls)-1] != "use priority true" ||
		!strings.Contains(screen(m), "priority is on: the lowest number with room goes first") ||
		!strings.Contains(lineHolding(m, "Use priorities"), "[✔]") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	m = press(t, m, "enter")
	if f.cfg.UsePriority || f.calls[len(f.calls)-1] != "use priority false" ||
		!strings.Contains(screen(m), "priority is off: accounts are chosen by usage alone") ||
		strings.Contains(lineHolding(m, "Use priorities"), "[✔]") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
}

// The settings cover all accounts, so they work with none.
func TestSettingsWithNoAccounts(t *testing.T) {
	f := newFake(t)
	f.cfg = &config.Config{}
	_, m := openSettings(t, f, "linux", 120, 30)
	if !strings.Contains(screen(m), "Use priorities") {
		t.Fatal(screen(m))
	}
	press(t, m, "enter")
	if !f.cfg.UsePriority {
		t.Fatalf("%v", f.calls)
	}
}

// A strategy row sets how accounts are chosen by usage: the row is marked
// when it is current, another one is saved and named in the tab line, and n
// then goes by it. A strategy ccam does not know counts as headroom.
func TestSettingsStrategy(t *testing.T) {
	f := newFake(t)
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	w := func(p float64, in time.Duration) usage.Window {
		return usage.Window{Percent: p, Known: true, ResetsAt: now.Add(in)}
	}
	report := func(name string, five, week float64, weekIn time.Duration) usage.Report {
		return usage.Report{Name: name, Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(five, time.Hour), Weekly: w(week, weekIn)}}
	}
	// From personal, headroom takes work (less of its 5 hours used) and
	// expiring-weekly takes side (its week resets first).
	f.usage["personal"] = report("personal", 10, 10, 72*time.Hour)
	f.usage["work"] = report("work", 50, 10, 48*time.Hour)
	f.usage["side"] = report("side", 60, 80, 24*time.Hour)

	d, m := openSettings(t, f, "linux", 120, 30)
	if l := lineHolding(m, "Most room now"); !strings.Contains(l, "(●)") {
		t.Fatalf("the current strategy is not marked: %q", l)
	}
	m = press(t, m, "down", "down", "enter")
	if f.cfg.AutoStrategy != "expiring-weekly" || f.calls[len(f.calls)-1] != "strategy expiring-weekly" ||
		!strings.Contains(screen(m), "accounts are now chosen by weekly reset soonest (expiring-weekly)") ||
		!strings.HasSuffix(tabLineOf(m), "by weekly reset · auto_switch off") ||
		!strings.Contains(lineHolding(m, "Weekly reset soonest"), "(●)") || strings.Contains(lineHolding(m, "Most room now"), "(●)") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	press(t, m, "right", "n")
	if r := d.Result(); r.Profile != "side" {
		t.Fatalf("expiring-weekly: %+v", r)
	}

	// The current one again writes nothing.
	d, m = openSettings(t, f, "linux", 120, 30)
	calls := len(f.calls)
	m = press(t, m, "down", "down", "enter")
	if len(f.calls) != calls {
		t.Fatalf("%v", f.calls)
	}
	// Back to headroom: saved as the default, and no label.
	m = press(t, m, "up", "enter")
	if f.calls[len(f.calls)-1] != "strategy headroom" || f.cfg.AutoStrategy != "" || strings.Contains(tabLineOf(m), "by ") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	press(t, m, "right", "n")
	if r := d.Result(); r.Profile != "work" {
		t.Fatalf("headroom: %+v", r)
	}

	// headroom written out in config.toml is current too: choosing it
	// again writes nothing (a write would drop the file's comments).
	f.cfg.AutoStrategy = "headroom"
	_, m = openSettings(t, f, "linux", 120, 30)
	calls = len(f.calls)
	m = press(t, m, "down")
	if l := lineHolding(m, "Most room now"); !strings.Contains(l, "(●)") {
		t.Fatalf("%q\n%s", l, screen(m))
	}
	press(t, m, "enter")
	if len(f.calls) != calls || f.cfg.AutoStrategy != "headroom" {
		t.Fatalf("%v, saved %q", f.calls, f.cfg.AutoStrategy)
	}

	// A strategy ccam does not know, such as a typo in config.toml: no
	// label, no row marked, and choosing headroom fixes it.
	f.cfg.AutoStrategy = "random"
	_, m = openSettings(t, f, "linux", 120, 30)
	if strings.Contains(tabLineOf(m), "by ") || strings.Contains(screen(m), "(●)") {
		t.Fatalf("%q\n%s", tabLineOf(m), screen(m))
	}
	press(t, m, "down", "enter")
	if f.calls[len(f.calls)-1] != "strategy headroom" || f.cfg.AutoStrategy != "" {
		t.Fatalf("%v, saved %q", f.calls, f.cfg.AutoStrategy)
	}
}

// The auto_switch row turns it on after asking, since moving sessions
// between accounts is the user's call, and off at once; the tab line follows.
// Windows ignores the setting, so there the row says so and saves nothing.
func TestSettingsAutoSwitch(t *testing.T) {
	f := newFake(t)
	_, m := openSettings(t, f, "linux", 120, 30)
	m = press(t, m, "end", "enter")
	if s := screen(m); f.cfg.AutoSwitch || len(f.calls) != 0 || !strings.Contains(s, "Turn auto_switch on?") || !strings.Contains(s, "https://ccam.dev/en/features/auto-switch") {
		t.Fatalf("%v\n%s", f.calls, s)
	}
	m = press(t, m, "esc")
	if f.cfg.AutoSwitch || len(f.calls) != 0 {
		t.Fatalf("esc: %v", f.calls)
	}
	m = press(t, m, "enter", "enter")
	if !f.cfg.AutoSwitch || !strings.Contains(screen(m), "auto_switch is on: ") || !strings.HasSuffix(tabLineOf(m), "auto_switch on") ||
		!strings.Contains(lineHolding(m, "move a session"), "[✔]") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	m = press(t, m, "enter")
	if f.cfg.AutoSwitch || !strings.Contains(screen(m), "auto_switch is off: ") || !strings.HasSuffix(tabLineOf(m), "auto_switch off") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}

	f = newFake(t)
	_, m = openSettings(t, f, "windows", 120, 30)
	if l := lineHolding(m, "auto_switch"); !strings.Contains(l, "ignored on Windows") {
		t.Fatalf("the row: %q", l)
	}
	m = press(t, m, "end", "enter")
	if s := screen(m); f.cfg.AutoSwitch || len(f.calls) != 0 || !strings.Contains(s, "auto_switch is ignored on Windows") {
		t.Fatalf("%v\n%s", f.calls, s)
	}
}

// In an 80-column terminal every option of the Settings tab is whole, the
// mark of the current strategy included, whichever strategy is current.
func TestSettingsFit80(t *testing.T) {
	for _, s := range strategies {
		f := newFake(t)
		f.cfg.AutoStrategy = s.value
		_, m := openSettings(t, f, "linux", 80, 24)
		out := screen(m)
		if strings.Contains(out, symMore) {
			t.Errorf("%s: cut:\n%s", s.value, out)
		}
		for _, want := range []string{"lowest priority number first (p on Accounts)", "move a session to another account with room", s.name, s.about} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: no %q:\n%s", s.value, want, out)
			}
		}
		if got := strings.Count(out, "(●)"); got != 1 || !strings.Contains(lineHolding(m, s.name), "(●)") {
			t.Errorf("%s: the current strategy is not the one marked:\n%s", s.value, out)
		}
	}
}

// P, b and w moved to the Settings tab: on Accounts they only say so (no
// call, no dialog), the help and the key line no longer name them, and p
// points to the tab, its whole hint in 80 columns.
func TestAccountsKeysMoved(t *testing.T) {
	f := newFake(t)
	open := func() (*Dashboard, tea.Model) {
		d := dash(f)
		d.goos = "linux"
		d.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
		return d, drain(d, d.Init())
	}
	_, m := open()
	before := screen(m)
	for _, k := range []string{"P", "b", "w"} {
		d, m := open()
		got := press(t, m, k)
		if len(f.calls) != 0 || d.dlg != nil || noticeOf(got) != (notice{text: "P, b and w moved to the Settings tab", err: true}) {
			t.Fatalf("%s: calls %v, dialog %v, notice %+v\n%s", k, f.calls, d.dlg, noticeOf(got), screen(got))
		}
	}
	_, m = open()
	help := screen(press(t, m, "?"))
	for _, gone := range []string{"turn priority on or off", "how accounts are chosen", "auto_switch on or off"} {
		if strings.Contains(help, gone) {
			t.Errorf("the help still says %q:\n%s", gone, help)
		}
	}
	lines := strings.Split(before, "\n")
	if last := lines[len(lines)-1]; strings.Contains(last, "b for") {
		t.Errorf("the key line still names b: %q", last)
	}
	_, m = open()
	if s := screen(press(t, m, "p")); !strings.Contains(s, "Settings tab") {
		t.Errorf("p does not point to the Settings tab:\n%s", s)
	}
	// The hint is one line, so a narrow screen would cut its end: the
	// instruction to leave the field empty must stay.
	d := dash(f)
	d.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	m = press(t, drain(d, d.Init()), "p")
	const hint = "1 or more, lower first, while priorities are on (Settings tab); empty for none"
	if s := screen(m); !strings.Contains(s, hint) || strings.Contains(lineHolding(m, "empty for none"), symMore) {
		t.Errorf("at 80 columns the hint of p is cut:\n%s", s)
	}
}

// At 80 columns the nine tab names have one space between them instead of
// their own padding, so that none is cut.
func TestTabNamesFit80(t *testing.T) {
	f := newFake(t)
	d := dash(f)
	d.width = 80
	for tab := range tabNames {
		d.tab = tab
		line := tabLineOf(d)
		if strings.Contains(line, symMore) {
			t.Errorf("tab %d: cut: %q", tab, line)
		}
		for _, name := range tabNames {
			if !strings.Contains(line, name) {
				t.Errorf("tab %d: no %q in %q", tab, name, line)
			}
		}
	}
}

// t leaves the selected account out of automatic choices and puts it back.
// While one is left out the Auto column says off, n passes it over, and
// when every account is, n says so and names the setting.
func TestAutoOff(t *testing.T) {
	f := newFake(t)
	w := func(p float64) usage.Window { return usage.Window{Percent: p, Known: true} }
	f.usage["personal"] = usage.Report{Name: "personal", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(70), Weekly: w(10)}}
	f.usage["work"] = usage.Report{Name: "work", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(20), Weekly: w(100)}}
	f.usage["side"] = usage.Report{Name: "side", Status: usage.StatusOK, Limits: &usage.Limits{FiveHour: w(40), Weekly: w(30)}}
	row := func(m tea.Model, name string) string {
		for _, l := range strings.Split(screen(m), "\n") {
			if strings.Contains(l, ". "+name) {
				return l
			}
		}
		return ""
	}
	d := dash(f)
	m := drain(d, d.Init())
	if strings.Contains(screen(m), "Auto") {
		t.Fatalf("the Auto column with no account left out:\n%s", screen(m))
	}
	m = press(t, m, "down", "down", "t") // side
	if !f.cfg.Profiles[2].SkipAuto || f.calls[len(f.calls)-1] != "auto side false" || !strings.Contains(screen(m), "side is left out of automatic choices") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	if !strings.Contains(screen(m), "Auto") || !strings.Contains(row(m, "side"), " off ") || strings.Contains(row(m, "work"), " off ") {
		t.Fatalf("the Auto column:\n%s", screen(m))
	}
	press(t, m, "n")
	if r := d.Result(); r.Action != Launch || r.Profile != "personal" {
		t.Fatalf("side is left out and work's week is full, so personal: %+v", r)
	}
	// Naming it launches it all the same.
	d = dash(f)
	press(t, drain(d, d.Init()), "down", "down", "enter")
	if r := d.Result(); r.Action != Launch || r.Profile != "side" {
		t.Fatalf("enter on side: %+v", r)
	}
	d = dash(f)
	m = press(t, drain(d, d.Init()), "t", "down", "t", "n") // personal and work as well
	if r := d.Result(); r.Action == Launch || !strings.Contains(screen(m), "every account that could be chosen is left out") || !strings.Contains(screen(m), "ccam config set <account>.auto true") {
		t.Fatalf("every account left out: %+v\n%s", r, screen(m))
	}
	m = press(t, m, "t")
	if f.cfg.Profiles[1].SkipAuto || f.calls[len(f.calls)-1] != "auto work true" || !strings.Contains(screen(m), "work is in automatic choices again") {
		t.Fatalf("%v\n%s", f.calls, screen(m))
	}
	if m = press(t, m, "?"); !strings.Contains(screen(m), "automatic choice on or off") {
		t.Fatalf("the shortcuts:\n%s", screen(m))
	}
}
