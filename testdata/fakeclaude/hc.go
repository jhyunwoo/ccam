package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// fakeHerdrCore is this program run by the name herdr-core or hc, the program
// the ccam-herdr hook and `ccam agent --pane` call inside the Herdr app: it
// appends its arguments (NUL separated, one line per call) to FAKE_HC_LOG, and
// ends with FAKE_HC_EXIT (default 0). With FAKE_HC_STATE it also plays the
// terminals of `ccam agent --pane` (hcTerminals).
func fakeHerdrCore() {
	if path := os.Getenv("FAKE_HC_LOG"); path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		must(err)
		// One write, so that calls at the same time do not mix their lines.
		_, err = f.WriteString(strings.Join(os.Args[1:], "\x00") + "\n")
		must(err)
		f.Close()
	}
	if state := os.Getenv("FAKE_HC_STATE"); state != "" {
		if code, ok := hcTerminals(state, os.Args[1:]); ok {
			os.Exit(code)
		}
	}
	code, _ := strconv.Atoi(os.Getenv("FAKE_HC_EXIT"))
	os.Exit(code)
}

// hcTerminal is what the fake keeps of a terminal it started: <address>.json in
// its state folder.
type hcTerminal struct {
	Address string   `json:"address"`
	Name    string   `json:"name"`
	Cwd     string   `json:"cwd"`
	Labels  []string `json:"labels"`
	PID     int      `json:"pid"`
}

// hcTerminals plays the herdr-core calls of `ccam agent --pane` on terminals
// kept in the folder state, and returns the exit code; ok is false for any
// other call.
//
//   - `ls --json` lists the terminals that run, and one for each name in
//     FAKE_HC_LIVE (comma list), as live terminals the person has.
//   - `run --bg --json … -- <argv>` makes the terminal t2, then t3 and so on,
//     and starts argv as it, without waiting: a process of its own session,
//     with only the environment the app gives a terminal's process (no FAKE_*
//     variable, not the caller's PATH), no input, and output to <address>.out.
//     It prints the address as JSON. FAKE_HC_RUN_EXIT makes it fail instead.
//   - `get --json <t>` says whether the terminal is live (its process runs) or
//     finished, and, while it is live and has a status file, the status of the
//     Claude Code in it (the fake claude writes <address>.status).
//   - `wait <t> --timeout N --json` polls every 20 ms until the status
//     changes, is idle, done, blocked or error, the terminal has finished, or N
//     seconds have passed (exit 1).
//   - `label <t> <k=v>` adds a label; `kill <t>` sends TERM to its process; `rm
//     <t>` fails while it runs, and else removes it from the listing.
func hcTerminals(state string, args []string) (code int, ok bool) {
	if len(args) == 0 {
		return 0, false
	}
	// The terminal a call is about is its first argument that is not a flag.
	target, label := "", ""
	for i, a := range args[1:] {
		if !strings.HasPrefix(a, "--") {
			target = a
			if i+2 < len(args) {
				label = args[i+2]
			}
			break
		}
	}
	fail := func(format string, a ...any) (int, bool) {
		fmt.Fprintf(os.Stderr, "herdr-core: "+format+"\n", a...)
		return 1, true
	}
	switch args[0] {
	case "ls":
		var terms []string
		files, _ := filepath.Glob(filepath.Join(state, "t*.json"))
		for _, f := range files {
			if t, ok := hcLoad(state, strings.TrimSuffix(filepath.Base(f), ".json")); ok && hcLive(t) {
				// As herdr-core's ls prints a row: the status is a word, not
				// get's {app, state} record.
				row := fmt.Sprintf(`{"address":%s,"agent":"ccam","name":%s,"state":"live"`, js(t.Address), js(t.Name))
				if s := hcStatus(state, t); s != "" {
					row += fmt.Sprintf(`,"status":%s`, js(s))
				}
				terms = append(terms, row+"}")
			}
		}
		for i, name := range strings.Split(os.Getenv("FAKE_HC_LIVE"), ",") {
			if name != "" {
				terms = append(terms, fmt.Sprintf(`{"address":"own%d","agent":"claude-code","name":%s,"state":"live","status":"working"}`, i+1, js(name)))
			}
		}
		fmt.Printf(`{"terminals":[%s],"hidden_finished":0,"machines":[]}`+"\n", strings.Join(terms, ","))
	case "run":
		if code, _ := strconv.Atoi(os.Getenv("FAKE_HC_RUN_EXIT")); code != 0 {
			return fail("run failed")
		}
		return hcRun(state, args[1:])
	case "get", "wait", "label", "kill", "rm":
		t, ok := hcLoad(state, target)
		if !ok {
			return fail("no terminal %q", target)
		}
		switch args[0] {
		case "get":
			fmt.Println(hcJSON(state, t))
		case "wait":
			secs, _ := strconv.ParseFloat(after(args, "--timeout"), 64)
			return hcWait(state, t, secs)
		case "label":
			t.Labels = append(t.Labels, label)
			hcSave(state, t)
		case "kill":
			if p, err := os.FindProcess(t.PID); err == nil {
				_ = p.Signal(syscall.SIGTERM)
			}
		case "rm":
			if hcLive(t) {
				return fail("terminal %s is running; kill it first", t.Address)
			}
			must(os.WriteFile(filepath.Join(state, t.Address+".removed"), nil, 0o600))
		}
	default:
		return 0, false
	}
	return 0, true
}

// hcRun is `run`: it takes the argv after `--`, and the name, folder and labels
// the flags give.
func hcRun(state string, args []string) (code int, ok bool) {
	argv := []string(nil)
	if i := slices.Index(args, "--"); i >= 0 {
		args, argv = args[:i], args[i+1:]
	}
	if len(argv) == 0 {
		fmt.Fprintln(os.Stderr, "herdr-core: run needs a command after --")
		return 1, true
	}
	counter := filepath.Join(state, "counter")
	n := 2
	if data, err := os.ReadFile(counter); err == nil {
		n, _ = strconv.Atoi(string(data))
	}
	must(os.WriteFile(counter, []byte(strconv.Itoa(n+1)), 0o600))
	t := hcTerminal{Address: "t" + strconv.Itoa(n), Name: after(args, "--name"), Cwd: after(args, "--cwd")}
	for i, a := range args {
		if a == "--label" && i+1 < len(args) {
			t.Labels = append(t.Labels, args[i+1])
		}
	}
	in, err := os.Open(os.DevNull)
	must(err)
	defer in.Close()
	out, err := os.OpenFile(filepath.Join(state, t.Address+".out"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must(err)
	defer out.Close()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = t.Cwd
	cmd.Env = []string{"HOME=" + os.Getenv("HOME"), "PATH=/usr/bin:/bin", "HC_TERMINAL_ID=" + t.Address, "OSC7577_TOKEN=tok-" + t.Address,
		"TERM=xterm-ghostty", "TERM_PROGRAM=ghostty"}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, out
	detach(cmd)
	must(cmd.Start())
	t.PID = cmd.Process.Pid
	must(cmd.Process.Release())
	hcSave(state, t)
	fmt.Printf(`{"address":%s,"name":%s,"state":"live"}`+"\n", js(t.Address), js(t.Name))
	return 0, true
}

// hcLoad is the terminal at address, and false when there is none or it was
// removed.
func hcLoad(state, address string) (hcTerminal, bool) {
	var t hcTerminal
	data, err := os.ReadFile(filepath.Join(state, address+".json"))
	if err != nil || address == "" || json.Unmarshal(data, &t) != nil {
		return t, false
	}
	if _, err := os.Stat(filepath.Join(state, address+".removed")); err == nil {
		return t, false
	}
	return t, true
}

func hcSave(state string, t hcTerminal) {
	data, err := json.Marshal(t)
	must(err)
	must(os.WriteFile(filepath.Join(state, t.Address+".json"), data, 0o600))
}

// hcLive reports whether the terminal's process runs.
func hcLive(t hcTerminal) bool {
	p, err := os.FindProcess(t.PID)
	return t.PID > 0 && err == nil && p.Signal(syscall.Signal(0)) == nil
}

// hcStatus is the status of the Claude Code in the terminal: what the fake
// claude wrote to <address>.status, and "" for none.
func hcStatus(state string, t hcTerminal) string {
	if !hcLive(t) {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(state, t.Address+".status"))
	if err != nil {
		return ""
	}
	return string(data)
}

// hcJSON is the terminal as `get --json` prints it.
func hcJSON(state string, t hcTerminal) string {
	status, term := `null`, "finished"
	if hcLive(t) {
		term = "live"
	}
	if s := hcStatus(state, t); s != "" {
		status = fmt.Sprintf(`{"app":"claude-code","state":%s,"kind":null,"msg":""}`, js(s))
	}
	return fmt.Sprintf(`{"address":%s,"name":%s,"state":%s,"status":%s}`, js(t.Address), js(t.Name), js(term), status)
}

// hcWait is `wait`: it returns when the status is not the one the call began
// with or is one that needs someone, and when the terminal has finished; it
// fails after secs seconds.
func hcWait(state string, t hcTerminal, secs float64) (code int, ok bool) {
	began := hcStatus(state, t)
	end := time.Now().Add(time.Duration(secs * float64(time.Second)))
	for {
		now := hcStatus(state, t)
		switch {
		case !hcLive(t):
			fmt.Printf(`{"terminal":%s,"ended":true,"reason":"finished","status":null}`+"\n", js(t.Address))
			return 0, true
		case now != began || slices.Contains([]string{"idle", "done", "blocked", "error"}, now):
			fmt.Printf(`{"terminal":%s,"ended":false,"reason":"status","status":%s}`+"\n", js(t.Address), js(now))
			return 0, true
		case !time.Now().Before(end):
			fmt.Printf(`{"terminal":%s,"ended":false,"reason":"timeout","status":null}`+"\n", js(t.Address))
			return 1, true
		}
		time.Sleep(20 * time.Millisecond)
	}
}
