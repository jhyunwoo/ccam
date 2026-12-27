package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/desktop"
	"github.com/jhyunwoo/ccam/internal/fsutil"
	"github.com/jhyunwoo/ccam/internal/lock"
)

func desktopCmd(e *env) *cobra.Command {
	var del bool
	cmd := &cobra.Command{
		Use:   "desktop [name|number]",
		Short: "Open a Claude Desktop window for an account (macOS and Windows, experimental)",
		Long: "Opens a Claude Desktop window for the account, beside your normal Claude Desktop and\n" +
			"the windows of your other accounts, or brings it forward when it is open. Without an\n" +
			"account it lists the windows: open or closed, and their size on disk.\n\n" +
			"Each window is a copy of the app started on a data folder of its own (--user-data-dir),\n" +
			"in ccam's data folder. The app keeps its sign-in there, so every window stays signed in\n" +
			"to its own account. The first time, sign in in the window: ccam copies no login into the\n" +
			"app and does not check which account you sign in to. Your normal Claude Desktop and its\n" +
			"data are not read or changed.\n\n" +
			"The app is started without the variables of this terminal (CLAUDE_CONFIG_DIR, CCAM_*,\n" +
			"tokens). When ccam cannot tell whether a window is open, it starts and deletes nothing.\n\n" +
			"`ccam remove` moves the account's window folder to the trash with the account, `ccam\n" +
			"rename` renames it, and `ccam uninstall` deletes it. All refuse while the window is open.\n\n" +
			"On Windows the app must be installed per user (%LOCALAPPDATA%\\AnthropicClaude\\claude.exe),\n" +
			"and closing a window does not quit it: choose File, then Exit. Linux is not supported.",
		Example: "  ccam desktop work            # open work's window, or bring it forward\n" +
			"  ccam desktop                 # list the windows\n" +
			"  ccam desktop work --delete   # delete work's window folder: its sign-in and conversation list",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch {
			case !desktop.Host.Supported:
				return desktop.ErrUnsupported
			case len(args) == 0 && del:
				return fmt.Errorf("--delete needs an account: ccam desktop <name> --delete")
			case len(args) == 0:
				return listDesktop(e)
			case del:
				return deleteDesktop(e, args[0])
			}
			return openDesktop(e, args[0])
		},
	}
	cmd.Flags().BoolVar(&del, "delete", false, "delete the account's window folder instead of opening the window")
	cmd.ValidArgsFunction = profileNames(e)
	return cmd
}

// desktopDir is the data folder of an account's Claude Desktop window.
func desktopDir(e *env, name string) string { return desktop.Dir(e.paths.Data, name) }

// desktopLock makes the start of a window and the removal or renaming of a
// window's folder take turns. A start holds it until the copy it started
// shows up.
func desktopLock(e *env) (func(), error) {
	l, err := lock.WaitFlock(filepath.Join(e.paths.Runtime, "desktop.lock"), 30*time.Second)
	if errors.Is(err, lock.ErrBusy) {
		return nil, fmt.Errorf("another ccam is opening a Claude Desktop window or removing its folder; try again in a moment")
	}
	if err != nil {
		return nil, err
	}
	return l.Unlock, nil
}

// refuseDesktopOpen stops commands that move or delete the Claude Desktop
// folders of these accounts while a window runs on one, or while that
// cannot be told. Accounts without a folder cost nothing.
func refuseDesktopOpen(e *env, names ...string) error {
	dirs := make([]string, len(names))
	for i, name := range names {
		dirs[i] = desktopDir(e, name)
	}
	open, err := desktop.Running(dirs...)
	if err != nil {
		return fmt.Errorf("%w, so ccam cannot tell whether a Claude Desktop window is open; nothing was changed", err)
	}
	names = slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		_, ok := open[desktopDir(e, name)]
		return !ok
	})
	if len(names) > 0 {
		return fmt.Errorf("the Claude Desktop window of %s is open; quit it first, then run this again%s", strings.Join(names, ", "), desktop.QuitHint)
	}
	return nil
}

// holdDesktop takes the lock of desktopLock and makes sure no window of
// these accounts is open; the func lets the lock go.
func holdDesktop(e *env, names ...string) (func(), error) {
	unlock, err := desktopLock(e)
	if err != nil {
		return nil, err
	}
	if err := refuseDesktopOpen(e, names...); err != nil {
		unlock()
		return nil, err
	}
	return unlock, nil
}

// desktopFolders names the folders under the desktop root, whether or not
// an account of that name exists.
func desktopFolders(e *env) []string {
	entries, _ := os.ReadDir(desktop.Root(e.paths.Data))
	var names []string
	for _, en := range entries {
		if en.IsDir() {
			names = append(names, en.Name())
		}
	}
	return names
}

// desktopSize renders the size of a window's folder.
func desktopSize(dir string) string {
	return fmt.Sprintf("%.0f MB", float64(desktop.Size(dir))/1e6)
}

// desktopRemovalNote is what the question of `ccam remove` adds for an
// account with a Claude Desktop folder.
func desktopRemovalNote(e *env, name string) string {
	dir := desktopDir(e, name)
	if !fsutil.Exists(dir) {
		return ""
	}
	return fmt.Sprintf(" Its Claude Desktop folder (%s, %s: that window's sign-in and conversation list) goes to the trash too.", dir, desktopSize(dir))
}

// trashDesktop moves an account's Claude Desktop folder to the trash and
// returns where it is now, "" when there was none.
func trashDesktop(e *env, name string) (string, error) {
	dir := desktopDir(e, name)
	if !fsutil.Exists(dir) {
		return "", nil
	}
	dst := fsutil.UniqueDir(filepath.Join(e.paths.TrashDir(), name+"-desktop-"+fsutil.Stamp(time.Now())))
	return dst, fsutil.Move(dir, dst)
}

// moveDesktop makes an account's Claude Desktop folder follow a new name.
func moveDesktop(e *env, oldName, newName string) error {
	from, to := desktopDir(e, oldName), desktopDir(e, newName)
	if !fsutil.Exists(from) {
		return nil
	}
	if fsutil.Exists(to) {
		return fmt.Errorf("the Claude Desktop folder %s is in the way (it belongs to no account); delete it or choose another name", to)
	}
	return os.Rename(from, to)
}

func openDesktop(e *env, sel string) error {
	unlock, err := desktopLock(e)
	if err != nil {
		return err
	}
	defer unlock()
	// Loaded under the lock: a remove or rename that held it is done.
	_, p, err := e.loadProfile(sel)
	if err != nil {
		return err
	}
	dir := desktopDir(e, p.Name)
	res, err := desktop.Open(dir)
	switch {
	case err != nil:
		return err
	case !res.Started:
		e.printf("The Claude Desktop window of %s is already open.\n", p.Name)
		return nil
	case res.Unused:
		return fmt.Errorf("the app started, but it left %s empty: this version of Claude Desktop did not use the folder ccam gave it, so the window is not a separate one", dir)
	case !res.FirstUse:
		e.printf("✓ Opened the Claude Desktop window of %s.\n", p.Name)
	default:
		e.printf("✓ Opened a Claude Desktop window for %s.\n", p.Name)
		who := "the account this window is for"
		if p.Email != "" {
			who = p.Email
		}
		e.printf("  Sign in there as %s. ccam copies no login into the app and does not check which account you sign in to.\n", who)
		e.printf("  If the browser offers to open the app after the sign-in link, cancel and choose \"Log in with code\": the link may reach another window.\n")
	}
	if desktop.LongPath(dir) {
		fmt.Fprintf(e.stderr, "Note: the window's folder %s has a long path (%d bytes). If the window misbehaves, a shorter XDG_DATA_HOME gives it a shorter one.\n", dir, len(dir))
	}
	return nil
}

func deleteDesktop(e *env, sel string) error {
	_, p, err := e.loadProfile(sel)
	if err != nil {
		return err
	}
	name, dir := p.Name, desktopDir(e, p.Name)
	if !fsutil.Exists(dir) {
		e.printf("%s has no Claude Desktop folder.\n", name)
		return nil
	}
	if err := refuseDesktopOpen(e, name); err != nil {
		return err
	}
	if !e.confirm(fmt.Sprintf("Delete the Claude Desktop folder of %s (%s, %s)? Its window's sign-in and its list of conversations go with it.", name, dir, desktopSize(dir))) {
		e.printf("Cancelled.\n")
		return nil
	}
	// Again, under the lock: the window may have opened during the question.
	unlock, err := holdDesktop(e, name)
	if err != nil {
		return err
	}
	defer unlock()
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	e.printf("✓ %s deleted\n", dir)
	return nil
}

func listDesktop(e *env) error {
	cfg, err := e.load()
	if err != nil {
		return err
	}
	if len(cfg.Profiles) == 0 {
		e.printf("No accounts yet. Add one with `ccam add <name>`.\n")
		return nil
	}
	dirs := make([]string, len(cfg.Profiles))
	for i := range cfg.Profiles {
		dirs[i] = desktopDir(e, cfg.Profiles[i].Name)
	}
	open, lookErr := desktop.Running(dirs...)
	tw := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tName\tWindow\tSize")
	for i := range cfg.Profiles {
		p, state, size := &cfg.Profiles[i], "never opened", "-"
		if desktop.Used(dirs[i]) {
			state, size = "closed", desktopSize(dirs[i])
			if _, ok := open[dirs[i]]; ok {
				state = "open"
			} else if lookErr != nil {
				state = "unknown"
			}
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", p.Slot, p.Name, state, size)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if lookErr != nil {
		fmt.Fprintf(e.stderr, "ccam: %v, so open windows are not marked.\n", lookErr)
	}
	if strays := strayDesktopFolders(e, cfg); len(strays) > 0 {
		e.printf("Folders in %s that belong to no account: %s\n", desktop.Root(e.paths.Data), strings.Join(strays, ", "))
	}
	e.printf("Open one with `ccam desktop <name>`.\n")
	return nil
}

// strayDesktopFolders names the folders under the desktop root that are no
// account's.
func strayDesktopFolders(e *env, cfg *config.Config) []string {
	return slices.DeleteFunc(desktopFolders(e), func(name string) bool {
		return slices.ContainsFunc(cfg.Profiles, func(p config.Profile) bool { return p.Name == name })
	})
}
