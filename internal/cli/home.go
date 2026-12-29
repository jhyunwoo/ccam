package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/doctor"
	"github.com/jhyunwoo/ccam/internal/ext"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/group"
	"github.com/jhyunwoo/ccam/internal/homesync"
	"github.com/jhyunwoo/ccam/internal/launcher"
	"github.com/jhyunwoo/ccam/internal/profile"
	"github.com/jhyunwoo/ccam/internal/session"
	"github.com/jhyunwoo/ccam/internal/shim"
	"github.com/jhyunwoo/ccam/internal/signin"
	tokencount "github.com/jhyunwoo/ccam/internal/tokens"
	"github.com/jhyunwoo/ccam/internal/tui"
	"github.com/jhyunwoo/ccam/internal/update"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// dashFPS is how many times a second the dashboard is drawn. Bubble Tea
// draws on a clock even when nothing changed, 60 times a second by default,
// which kept an idle dashboard waking about 290 times a second; at 20 a key
// still shows within about 50 ms and the first frame within 100 ms.
const dashFPS = 20

// interactive reports whether both ends are a terminal.
func interactive(e *env) bool { return isTerminal(e.stdin) && isTerminal(e.stdout) }

// runHome is bare `ccam`: the dashboard on a terminal, the list otherwise.
// Launching ends it; adding an account or logging in leaves the dashboard
// for the terminal and comes back to it.
func runHome(e *env) error {
	if !interactive(e) {
		return listProfiles(e, false)
	}
	installed := "" // a release U installed: this process still runs the old one
	for {
		cfg, err := e.load()
		if err != nil {
			return err
		}
		cwd, _ := os.Getwd()
		// Nothing may print over the dashboard: the backend's notes go nowhere.
		quiet := *e
		quiet.stdout, quiet.stderr = io.Discard, io.Discard
		renew := newRenewals()
		be := backend{e: &quiet, renew: renew}
		be.signins = signin.NewManager(be.launchSignIn, be.signedIn)
		dash := tui.NewDashboard(be, cfg, cwd, version())
		dash.KeepInstalled(installed)
		prog := tea.NewProgram(dash, tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout), tea.WithFPS(dashFPS))
		// The times to a reset count down while the dashboard is left open.
		clock, closed := time.NewTicker(time.Minute), make(chan struct{})
		go func() {
			for {
				select {
				case <-clock.C:
					prog.Send(tui.Redraw{})
				case <-closed:
					return
				}
			}
		}()
		release := holdSignals(prog.Quit)
		final, err := prog.Run()
		clock.Stop()
		close(closed)
		waited := time.AfterFunc(300*time.Millisecond, func() { e.printf("Finishing a usage lookup that may be renewing a login…\n") })
		renew.end()
		waited.Stop()
		be.signins.Close() // kills the sign-ins still running
		if s := release(); s != nil {
			return exitError(128 + int(s.(syscall.Signal))) // as if the signal had ended ccam
		}
		if err != nil {
			return err
		}
		installed = final.(*tui.Dashboard).Installed()
		res := final.(*tui.Dashboard).Result()
		// The dashboard may have been open for a while; act on the current config.
		if cfg, err = e.load(); err != nil {
			return err
		}
		switch res.Action {
		case tui.Launch:
			return launcher.LaunchWith(e.paths, cfg, res.Profile, res.Args, e.dryRun || res.DryRun, e.stdout)
		case tui.Add:
			err := errDryRun
			if !e.dryRun {
				err = addFromAnswers(e, res.Add, false) // the dashboard asks about ~/.claude itself
			}
			if err != nil {
				fmt.Fprintln(e.stderr, "ccam:", err)
			}
		case tui.Login:
			if e.dryRun {
				fmt.Fprintln(e.stderr, "ccam:", errDryRun)
			} else if p, err := loginProfile(e, res.Profile); err != nil {
				fmt.Fprintln(e.stderr, "ccam:", err)
			} else {
				e.printf("✓ %s logged in: %s\n", p.Name, p.Email)
			}
		default:
			return nil
		}
		e.printf("Press Enter to return to ccam.")
		_, _ = e.lines().readLine()
	}
}

// addInteractive runs the wizard, then the same steps as `ccam add`.
func addInteractive(e *env, cfg *config.Config, name string) error {
	check := func(name, shortcut string) error { return checkShortcut(e, cfg, name, shortcut) }
	ans, err := tui.RunAddWizard(cfg, name, shim.Suggest, check)
	if err != nil {
		return err
	}
	return addFromAnswers(e, ans, true)
}

func addFromAnswers(e *env, a tui.AddAnswers, wizard bool) error {
	if a.API != nil {
		if _, err := ReadKeyForCheck(a.API); err != nil {
			fmt.Fprintf(e.stderr, "Note: %v. Set it before starting the account.\n", err)
		}
	}
	if a.Login {
		e.printf("→ Log in in your browser. ccam continues when you are done.\n")
	}
	return addProfile(e, newAccount{name: a.Name, groups: a.Groups, items: a.Items, login: a.Login, shortcut: a.Shortcut, api: a.API, wizard: wizard})
}

// backend carries out what the dashboard asks for, with the same code as
// the commands.
type backend struct {
	e       *env
	renew   *renewals       // nil: no login is renewed
	signins *signin.Manager // nil: the Sign-ins tab signs in to nothing
}

// renewals are the lookups that renew an expired login as `ccam usage
// --refresh` does: those the dashboard's r makes, and those it makes for the
// expired logins it finds as it opens. A renewal cut off once sent may lose
// the login (the server may have rotated the refresh token), so runHome ends
// them before it goes on: lookups not yet renewing stop, and end waits for a
// renewal in flight.
type renewals struct {
	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func newRenewals() *renewals {
	r := &renewals{}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	return r
}

// start reports whether a renewing lookup may begin; wg.Done must follow.
func (r *renewals) start() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ctx.Err() != nil {
		return false
	}
	r.wg.Add(1)
	return true
}

// holdSignals keeps the signals that end ccam from doing so until release is
// called, which returns the first one that came (nil: none). That one calls
// quit. A login ccam renews itself is lost when ccam ends before it has saved
// the answer.
func holdSignals(quit func()) (release func() os.Signal) {
	sig, done, stopped := make(chan os.Signal, 1), make(chan struct{}), make(chan struct{})
	var first os.Signal
	signal.Notify(sig, endSignals...)
	go func() {
		defer close(stopped)
		select {
		case first = <-sig:
			quit()
		case <-done:
		}
	}()
	return func() os.Signal {
		signal.Stop(sig)
		close(done)
		<-stopped
		if first == nil {
			select {
			case first = <-sig:
			default:
			}
		}
		return first
	}
}

func (r *renewals) end() {
	r.mu.Lock()
	r.cancel()
	r.mu.Unlock()
	r.wg.Wait()
}

var errDryRun = errors.New("this is a dry run (ccam --dry-run): nothing was changed")

func (b backend) changing() error {
	if b.e.dryRun {
		return errDryRun
	}
	return nil
}

func (b backend) Usage(ctx context.Context, name string, fresh bool) usage.Report {
	cfg, err := b.e.load()
	if err == nil {
		for _, a := range usageAccounts(b.e, cfg) {
			if a.Name == name {
				opt := usage.Options{NoCache: fresh}
				// A fresh lookup renews an expired login too, except in a dry run.
				if fresh && !b.e.dryRun && b.renew != nil && b.renew.start() {
					defer b.renew.wg.Done()
					ctx, opt.Refresh = b.renew.ctx, true
				}
				r := b.e.fetcher().Fetch(ctx, a, opt)
				r.HoldsReset = !a.API && profile.HoldsReset(a.Dir, time.Now())
				return r
			}
		}
		err = fmt.Errorf("no account %q", name)
	}
	return usage.Report{Name: name, Status: usage.StatusError, Err: err.Error()}
}

func (b backend) Running(name string) bool {
	cfg, err := b.e.load()
	if err != nil {
		return false
	}
	p, ok := cfg.Find(name)
	return ok && launcher.Running(b.e.paths, p.Name, profile.Dir(b.e.paths, p))
}
func (b backend) Sessions(name string) int {
	return session.Count(launcher.SessionDir(b.e.paths, name))
}

func (b backend) Takeover(from string) []string {
	cfg, err := b.e.load()
	if err != nil {
		return nil
	}
	return takeover(b.e, cfg, from)
}
func (b backend) LastUsed(name string) time.Time { return launcher.LastUsed(b.e.paths, name) }

func (b backend) SuggestShortcut(name string) string { return shim.Suggest(name) }

func (b backend) CheckShortcut(name, shortcut string) error {
	cfg, err := b.e.load()
	if err != nil {
		return err
	}
	return checkShortcut(b.e, cfg, name, shortcut)
}

func (b backend) update(change func(*config.Config) error) (*config.Config, error) {
	if err := b.changing(); err != nil {
		return nil, err
	}
	return b.e.update(change)
}

func (b backend) SetDefault(name string) (*config.Config, error) {
	return b.update(func(c *config.Config) error {
		p, err := c.MustFind(name)
		if err == nil {
			c.Default = p.Name
		}
		return err
	})
}

func (b backend) SetPriority(account string, n int) (*config.Config, error) {
	return b.update(func(c *config.Config) error {
		p, err := c.MustFind(account)
		if err == nil {
			p.Priority = n
		}
		return err
	})
}

func (b backend) SetAuto(account string, on bool) (*config.Config, error) {
	return b.update(func(c *config.Config) error {
		p, err := c.MustFind(account)
		if err == nil {
			p.SkipAuto = !on
		}
		return err
	})
}

func (b backend) SetUsePriority(on bool) (*config.Config, error) {
	return b.update(func(c *config.Config) error {
		c.UsePriority = on
		return nil
	})
}

func (b backend) SetAutoSwitch(on bool) (*config.Config, error) {
	return b.update(func(c *config.Config) error {
		c.AutoSwitch = on
		return nil
	})
}

func (b backend) SetStrategy(s string) (*config.Config, error) {
	if err := (usage.Policy{Strategy: s}).Check(); err != nil {
		return nil, err
	}
	if s == usage.Headroom {
		s = "" // the default
	}
	return b.update(func(c *config.Config) error {
		c.AutoStrategy = s
		return nil
	})
}

func (b backend) SetFolder(dir, account string) (*config.Config, error) {
	return b.update(func(c *config.Config) error {
		p, err := c.MustFind(account)
		if err != nil {
			return err
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		c.SetFolder(abs, p.Name)
		return nil
	})
}

func (b backend) UnsetFolder(dir string) (*config.Config, error) {
	return b.update(func(c *config.Config) error {
		if !c.UnsetFolder(dir) {
			return fmt.Errorf("no rule for %s", dir)
		}
		return nil
	})
}

func (b backend) Rename(oldName, newName string) (*config.Config, error) {
	if err := b.changing(); err != nil {
		return nil, err
	}
	if _, _, err := renameAccount(b.e, oldName, newName); err != nil {
		return nil, err
	}
	return b.e.load()
}

func (b backend) SetShortcut(account, shortcut string) (*config.Config, error) {
	if err := b.changing(); err != nil {
		return nil, err
	}
	cfg, prof, err := b.e.loadProfile(account)
	if err != nil {
		return nil, err
	}
	if shortcut != "" {
		if err := checkShortcut(b.e, cfg, prof.Name, shortcut); err != nil {
			return nil, err
		}
	}
	old := prof.Shortcut
	prof.Shortcut = shortcut
	if err := saveShortcut(b.e, cfg, old, shortcut); err != nil {
		return nil, err
	}
	return b.e.load()
}

func (b backend) SameLogin(name string) string {
	cfg, p, err := b.e.loadProfile(name)
	if err != nil {
		return ""
	}
	return sameLogin(b.e, cfg, p)
}

func (b backend) HasDesktop(name string) bool { return fsutil.Exists(desktopDir(b.e, name)) }

func (b backend) Remove(name string) (*config.Config, string, error) {
	if err := b.changing(); err != nil {
		return nil, "", err
	}
	msg, err := removeAccount(b.e, name) // refuses a running account
	if err != nil {
		return nil, "", err
	}
	cfg, err := b.e.load()
	return cfg, msg, err
}

func (b backend) PlanGroups(edit func(*config.Config) error) (*group.Change, error) {
	old, err := b.e.load()
	if err != nil {
		return nil, err
	}
	if err := group.Unfinished(b.e.paths); err != nil {
		return nil, err
	}
	next := old.Clone()
	if err := edit(next); err != nil {
		return nil, err
	}
	ch, err := group.Build(b.e.paths, old, next, group.Options{})
	if err != nil {
		return nil, err
	}
	if b.e.dryRun {
		return ch, nil
	}
	return ch, ch.Check(group.Running(b.e.paths))
}

func (b backend) ApplyGroups(edit func(*config.Config) error, ch *group.Change) (*config.Config, error) {
	// The plan dialog may have stayed open while an account started or
	// another ccam changed the groups.
	cfg, err := b.update(func(c *config.Config) error { return recheck(ch, c, edit, group.Running(b.e.paths)) })
	if err != nil {
		ch.Abort()
		return nil, err
	}
	if err := ch.Apply(); err != nil {
		return cfg, fmt.Errorf("failed while applying: %w", err)
	}
	return cfg, nil
}

func (b backend) RemoveGroup(name string, ch *group.Change) (*config.Config, string, error) {
	old, err := b.e.load()
	if err != nil {
		return nil, "", err
	}
	g, err := old.MustFindGroup(name)
	if err != nil {
		return nil, "", err
	}
	folder := g.Folder()
	trash := len(old.FolderUsers(folder)) == 1 && fsutil.Exists(b.e.paths.GroupDir(folder))
	cfg, err := b.ApplyGroups(func(c *config.Config) error { return c.RemoveGroup(name) }, ch)
	if err != nil {
		return cfg, "", err
	}
	if !trash {
		return cfg, "group " + name + " removed", nil
	}
	dst := fsutil.UniqueDir(filepath.Join(b.e.paths.TrashDir(), "group-"+folder+"-"+fsutil.Stamp(time.Now())))
	if err := fsutil.Move(b.e.paths.GroupDir(folder), dst); err != nil {
		return cfg, "", fmt.Errorf("group %s is removed, but its folder could not go to the trash: %w", name, err)
	}
	return cfg, "group " + name + " removed; its folder is in " + dst, nil
}

func (b backend) NewerRelease(ctx context.Context) string { return newerRelease(ctx) }

func (b backend) Update(ctx context.Context) error {
	if err := b.changing(); err != nil {
		return err
	}
	// The dashboard says what happened; the steps' lines are not shown.
	return b.e.runUpdate(ctx, update.Options{}, io.Discard)
}

func (b backend) Doctor(fix bool, only string) ([]doctor.Finding, error) {
	cfg, err := b.e.load()
	if err != nil {
		return nil, err
	}
	if fix {
		if err := b.changing(); err != nil {
			return nil, err
		}
	}
	self, _ := ccamPath()
	// No live usage check: the dashboard looks usage up itself.
	return doctor.Run(b.e.paths, cfg, doctor.Options{Fix: fix, FixOnly: only, CcamPath: self, Reload: b.e.load}), nil
}

func (b backend) Agents() tui.AgentList {
	cfg, err := b.e.load()
	if err != nil {
		return tui.AgentList{Failed: []string{err.Error()}}
	}
	list, failed := listAgents(b.e, cfg, false)
	home, _ := os.UserHomeDir()
	out := tui.AgentList{Failed: failed}
	for _, a := range list {
		var started time.Time
		if a.StartedAt > 0 {
			started = time.UnixMilli(a.StartedAt)
		}
		out.Sessions = append(out.Sessions, tui.Agent{Account: a.Account, ID: a.ID, Name: a.Name,
			State: a.stateText(), Folder: tildeDir(a.Cwd, home), StartedAt: started})
	}
	return out
}

func (b backend) TokenHours() ([]tokencount.Hour, error) {
	folders := func() ([]tokencount.Folder, error) {
		cfg, err := b.e.load()
		if err != nil {
			return nil, err
		}
		return tokenFolders(b.e, cfg), nil
	}
	return tokencount.UpdateHours(hoursPath(b.e), folders, movesDir(b.e), clock(), !b.e.dryRun)
}

func (b backend) StopSession(account, id string) error {
	if err := b.changing(); err != nil {
		return err
	}
	return stopSession(b.e, account, id)
}

// HomeChanges builds what ~/.claude gained for the accounts since ccam
// last looked. When nothing would change it notes what it saw (except in a
// dry run) and returns nil; without ~/.claude and ~/.claude.json it does
// nothing.
func (b backend) HomeChanges() (tui.HomeOffer, error) {
	p := b.e.paths
	if !fsutil.Exists(filepath.Join(p.Home, ".claude")) && !fsutil.Exists(filepath.Join(p.Home, ".claude.json")) {
		return nil, nil
	}
	cfg, err := b.e.load()
	if err != nil {
		return nil, err
	}
	targets := homesync.Targets(cfg, p, b.Running)
	if len(targets) == 0 {
		return nil, nil // no accounts yet: the first one still gets the first offer
	}
	last, err := homesync.LoadSeen(homesync.SeenPath(p))
	if err != nil {
		return nil, err
	}
	src, err := homesync.Read(p.Home, last)
	if err != nil {
		return nil, err
	}
	pl, err := homesync.Build(src, last, targets)
	if err != nil {
		return nil, err
	}
	if !pl.Empty() {
		return pl, nil
	}
	if seen := pl.Seen(true); !b.e.dryRun && !reflect.DeepEqual(seen, last) {
		return nil, seen.Save(homesync.SeenPath(p))
	}
	return nil, nil
}

// ApplyHome copies the offer into the accounts and notes ~/.claude as seen.
func (b backend) ApplyHome(o tui.HomeOffer) (homesync.Result, error) {
	if err := b.changing(); err != nil {
		return homesync.Result{}, err
	}
	pl := o.(*homesync.Plan)
	res, err := pl.Apply(time.Now(), b.Running)
	if err != nil {
		return res, fmt.Errorf("could not copy from ~/.claude: %w", err)
	}
	if err := pl.Seen(true).Save(homesync.SeenPath(b.e.paths)); err != nil {
		return res, fmt.Errorf("could not note what ~/.claude holds: %w", err)
	}
	return res, nil
}

// SkipHome notes ~/.claude as seen without copying, so the same changes
// are not offered again.
func (b backend) SkipHome(o tui.HomeOffer) error {
	if err := b.changing(); err != nil {
		return err
	}
	if err := o.(*homesync.Plan).Seen(false).Save(homesync.SeenPath(b.e.paths)); err != nil {
		return fmt.Errorf("could not note what ~/.claude holds: %w", err)
	}
	return nil
}

func (b backend) Extensions() (tui.ExtView, error) {
	cfg, err := b.e.load()
	if err != nil {
		return tui.ExtView{}, err
	}
	profs := make([]*config.Profile, 0, len(cfg.Profiles))
	for i := range cfg.Profiles {
		profs = append(profs, &cfg.Profiles[i])
	}
	cwd, _ := os.Getwd()
	return extView(scanExt(b.e, cfg, profs, cwd)), nil
}

// extView sorts a scan for the Extensions tab: each extension once, with
// the groups it comes from and the accounts that have their own.
func extView(rep extReport) tui.ExtView {
	var v tui.ExtView
	where := func(row *tui.ExtRow, account, source string) {
		switch {
		case source == ext.Account || source == ext.Local:
			row.Own = append(row.Own, account)
		case !slices.Contains(row.Groups, source):
			row.Groups = append(row.Groups, source)
		}
	}
	kinds := []struct {
		title string
		pick  func(ext.Set) []ext.Item
	}{
		{"Skills", func(s ext.Set) []ext.Item { return s.Skills }},
		{"Commands", func(s ext.Set) []ext.Item { return s.Commands }},
		{"Agents", func(s ext.Set) []ext.Item { return s.Agents }},
		{"Plugins", func(s ext.Set) []ext.Item { return s.Plugins }},
		{"MCP servers", func(s ext.Set) []ext.Item { return s.MCP }},
	}
	for _, k := range kinds {
		kind := tui.ExtKind{Title: k.title}
		for _, n := range ext.Names(rep.Accounts, k.pick) {
			row := tui.ExtRow{Name: n}
			for _, s := range rep.Accounts {
				for _, it := range k.pick(s) {
					switch {
					case it.Name != n:
					case it.Off:
						row.Problem = row.Problem || it.Problem != ""
						row.Off = append(row.Off, s.Name)
					default:
						row.Problem = row.Problem || it.Problem != ""
						where(&row, s.Name, it.Source)
					}
				}
			}
			kind.Rows = append(kind.Rows, row)
		}
		v.Kinds = append(v.Kinds, kind)
	}
	hooks := tui.ExtKind{Title: "Hooks"}
	for _, r := range hookTable(rep.Accounts) {
		row := tui.ExtRow{Name: strings.TrimSpace(r[0])}
		for _, s := range rep.Accounts {
			for _, h := range s.Hooks {
				if h.Event == row.Name {
					where(&row, s.Name, h.Source)
				}
			}
		}
		hooks.Rows = append(hooks.Rows, row)
	}
	v.Kinds = append(v.Kinds, hooks)
	p := rep.Project
	for _, part := range []struct {
		label string
		items []ext.Item
	}{{"skills", p.Skills}, {"commands", p.Commands}, {"agents", p.Agents}, {"MCP servers", p.MCP}} {
		if len(part.items) > 0 {
			v.Project = append(v.Project, part.label+": "+joinNames(part.items))
		}
	}
	for _, h := range p.Hooks {
		v.Project = append(v.Project, fmt.Sprintf("hook %s: %d", h.Event, h.Count))
	}
	for _, pr := range rep.Problems {
		switch {
		case pr.Group != "":
			v.Problems = append(v.Problems, "group "+pr.Group+": "+pr.Problem)
		case pr.Account != "":
			v.Problems = append(v.Problems, pr.Account+": "+pr.Problem)
		default:
			v.Problems = append(v.Problems, pr.Problem)
		}
	}
	return v
}
