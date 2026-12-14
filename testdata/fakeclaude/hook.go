package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// hookGrace is how long a session goes on after its StopFailure hook when
// the hook did not end it: the hook sends SIGTERM before it exits, so none
// comes later. Meanwhile the SIGTERM handler (main) may still end it.
const hookGrace = time.Second

// stopFailure plays a turn that Claude Code stops at a usage limit: it
// writes what Claude Code writes into the conversation, runs the ccam
// plugin's StopFailure hook (the real `ccam hook stop-failure` at FAKE_CCAM)
// with the input and environment Claude Code gives a hook, and shows the
// hook's terminalSequence as Claude Code does. Unlike Claude Code it waits
// for the hook. The rows are synthetic: Claude Code 2.1.306's keys,
// placeholder values.
//
// The conversation is FAKE_SWITCH_TRANSCRIPT, of session FAKE_SWITCH_SESSION
// (by default the file's name). Claude Code says FAKE_LIMIT_TEXT, and the
// 5-hour window resets FAKE_LIMIT_RESET (a Go duration, 1h) from now.
// FAKE_MODE writes the permission mode first, FAKE_BRIDGE a Remote Control
// connection ("off": turned off again after it), FAKE_EFFORT is the
// session's effort level, and with FAKE_LIMIT_AFTER the limit comes once
// that file is there. With FAKE_AGENT_ID the limit stops that subagent's
// loop instead: its row goes into the subagent's own conversation, and the
// hook gets its agent_id.
func stopFailure() {
	if v := os.Getenv("FAKE_HOOK"); v != "stop-failure" {
		fmt.Fprintf(os.Stderr, "fakeclaude: FAKE_HOOK=%s: only stop-failure is played\n", v)
		os.Exit(2)
	}
	ccam := os.Getenv("FAKE_CCAM")
	if ccam == "" {
		fmt.Fprintln(os.Stderr, "fakeclaude: FAKE_HOOK needs FAKE_CCAM, the ccam the hook runs")
		os.Exit(2)
	}
	if gate := os.Getenv("FAKE_LIMIT_AFTER"); gate != "" {
		// The session works on until the test lets the limit come.
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if _, err := os.Stat(gate); err == nil {
				break
			}
		}
	}
	conv := os.Getenv("FAKE_SWITCH_TRANSCRIPT")
	session := cmp.Or(os.Getenv("FAKE_SWITCH_SESSION"), strings.TrimSuffix(filepath.Base(conv), ".jsonl"))
	text := cmp.Or(os.Getenv("FAKE_LIMIT_TEXT"), "You've hit your limit · resets 3pm")
	after, err := time.ParseDuration(cmp.Or(os.Getenv("FAKE_LIMIT_RESET"), "1h"))
	must(err)
	var rows []string
	if mode := os.Getenv("FAKE_MODE"); mode != "" {
		rows = append(rows, fmt.Sprintf(`{"type":"permission-mode","permissionMode":%s,"sessionId":%s}`, js(mode), js(session)))
	}
	if bridge := os.Getenv("FAKE_BRIDGE"); bridge != "" {
		rows = append(rows, fmt.Sprintf(`{"type":"bridge-session","sessionId":%s,"bridgeSessionId":"bridge-synthetic","lastSequenceNum":0,`+
			`"noHistoryBackfill":false,"ownerAccountUuid":"account-synthetic","ownerOrganizationUuid":"org-synthetic"}`, js(session)))
		if bridge == "off" {
			rows = append(rows, fmt.Sprintf(`{"type":"bridge-session","sessionId":%s,"bridgeSessionId":"","lastSequenceNum":0}`, js(session)))
		}
	}
	agent := os.Getenv("FAKE_AGENT_ID")
	now := time.Now()
	limitRow := fmt.Sprintf(`{"parentUuid":null,"isSidechain":%t,"type":"assistant","uuid":"limit-synthetic","timestamp":%s,`+
		`"message":{"model":"<synthetic>","role":"assistant","type":"message","content":[{"type":"text","text":%s}]},"apiError":"usage_limit_reached",`+
		`"apiErrorParams":{"rate_limit_info":{"status":"rejected","resetsAt":%d,"rateLimitType":"five_hour","overageStatus":"rejected",`+
		`"overageDisabledReason":"out_of_credits","isUsingOverage":false}},"error":"rate_limit","isApiErrorMessage":true,"apiErrorStatus":429,"sessionId":%s}`,
		agent != "", js(now.UTC().Format(time.RFC3339Nano)), js(text), now.Add(after).Unix(), js(session))
	if agent == "" {
		rows = append(rows, limitRow)
	}
	appendRows(conv, rows)
	if agent != "" {
		// Claude Code 2.1.316 keeps a subagent's conversation below its session's.
		appendRows(filepath.Join(strings.TrimSuffix(conv, ".jsonl"), "subagents", "agent-"+agent+".jsonl"), []string{limitRow})
	}

	cwd, _ := os.Getwd()
	in := map[string]any{"session_id": session, "transcript_path": conv, "cwd": cwd, "hook_event_name": "StopFailure",
		"error": "rate_limit", "last_assistant_message": text}
	if agent != "" {
		in["agent_id"], in["agent_type"] = agent, "general-purpose"
	}
	effort := os.Getenv("FAKE_EFFORT")
	if effort != "" {
		in["effort"] = map[string]string{"level": effort}
	}
	input, err := json.Marshal(in)
	must(err)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // the plugin's timeout
	defer cancel()
	hook := exec.CommandContext(ctx, ccam, "hook", "stop-failure")
	hook.Stdin, hook.Stderr = bytes.NewReader(input), os.Stderr
	// Later entries win, so what the developer's own Claude Code exported
	// does not reach the hook. Remote Control shows in the rows alone.
	hook.Env = append(os.Environ(), "CLAUDE_PID="+strconv.Itoa(os.Getpid()), "CLAUDE_CODE_SESSION_ATTENDED=1", "CLAUDE_CODE_ENTRYPOINT=cli",
		"CLAUDE_PROJECT_DIR="+cwd, "CLAUDE_EFFORT="+effort, "CLAUDE_CODE_BRIDGE_SESSION_ID=")
	out, err := hook.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakeclaude: ccam hook stop-failure:", err)
	}
	var answer struct {
		TerminalSequence string `json:"terminalSequence"`
	}
	if json.Unmarshal(out, &answer) == nil && answer.TerminalSequence != "" {
		fmt.Println(answer.TerminalSequence)
	}
	time.Sleep(hookGrace)
}

// herdrSession plays what Claude Code does for the ccam-herdr plugin: its
// SessionStart hook as the session opens, then a first turn, which is when
// the conversation first gets a file (one prompt row), then its Stop hook.
// Each runs the real `ccam hook herdr` at FAKE_CCAM with the input and
// environment Claude Code gives a hook. Unlike Claude Code it fails when the
// hook does, and passes on what it prints: the hook must do neither.
//
// The conversation is FAKE_SWITCH_TRANSCRIPT, of session FAKE_SWITCH_SESSION
// (by default the file's name). FAKE_HOOK_MODE is the permission mode the
// input gives, FAKE_EFFORT the session's effort level, and
// FAKE_HOOK_ENTRYPOINT the entrypoint that replaces cli (sdk-cli: an
// unattended session). FAKE_HOOK_TIMES lists each hook's wall time in ms.
func herdrSession() {
	ccam := os.Getenv("FAKE_CCAM")
	if ccam == "" {
		fmt.Fprintln(os.Stderr, "fakeclaude: FAKE_HOOK needs FAKE_CCAM, the ccam the hook runs")
		os.Exit(2)
	}
	conv := os.Getenv("FAKE_SWITCH_TRANSCRIPT")
	session := cmp.Or(os.Getenv("FAKE_SWITCH_SESSION"), strings.TrimSuffix(filepath.Base(conv), ".jsonl"))
	cwd, _ := os.Getwd()
	effort := os.Getenv("FAKE_EFFORT")
	hook := func(event string) {
		in := map[string]any{"session_id": session, "transcript_path": conv, "cwd": cwd, "hook_event_name": event}
		if mode := os.Getenv("FAKE_HOOK_MODE"); mode != "" {
			in["permission_mode"] = mode
		}
		if effort != "" {
			in["effort"] = map[string]string{"level": effort}
		}
		input, err := json.Marshal(in)
		must(err)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // the plugin's timeout
		defer cancel()
		cmd := exec.CommandContext(ctx, ccam, "hook", "herdr")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(input), os.Stdout, os.Stderr
		// Later entries win, so what the developer's own Claude Code exported
		// does not reach the hook.
		cmd.Env = append(os.Environ(), "CLAUDE_PID="+strconv.Itoa(os.Getpid()), "CLAUDE_CODE_SESSION_ATTENDED=1",
			"CLAUDE_CODE_ENTRYPOINT="+cmp.Or(os.Getenv("FAKE_HOOK_ENTRYPOINT"), "cli"), "CLAUDE_PROJECT_DIR="+cwd, "CLAUDE_EFFORT="+effort)
		start := time.Now()
		err = cmd.Run()
		if path := os.Getenv("FAKE_HOOK_TIMES"); path != "" {
			f, ferr := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			must(ferr)
			fmt.Fprintln(f, time.Since(start).Milliseconds())
			f.Close()
		}
		must(err)
	}
	hook("SessionStart")
	appendRows(conv, []string{fmt.Sprintf(`{"type":"user","message":{"role":"user","content":"Fix the tests"},"timestamp":%s,"sessionId":%s}`,
		js(time.Now().UTC().Format(time.RFC3339Nano)), js(session))})
	hook("Stop")
}

// fakeHerdr is this program run by the name herdr, the program the ccam-herdr
// hook calls: it appends its arguments (NUL separated, one line per call) to
// FAKE_HERDR_LOG, sleeps FAKE_HERDR_SLEEP (a Go duration) if set, and ends
// with FAKE_HERDR_EXIT (default 0). With FAKE_HERDR_STATE it also plays the
// panes of `ccam agent --pane` (herdrPanes).
func fakeHerdr() {
	if path := os.Getenv("FAKE_HERDR_LOG"); path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		must(err)
		// One write, so that calls at the same time do not mix their lines.
		_, err = f.WriteString(strings.Join(os.Args[1:], "\x00") + "\n")
		must(err)
		f.Close()
	}
	if s := os.Getenv("FAKE_HERDR_SLEEP"); s != "" {
		d, err := time.ParseDuration(s)
		must(err)
		time.Sleep(d)
	}
	if state := os.Getenv("FAKE_HERDR_STATE"); state != "" {
		if code, ok := herdrPanes(state, os.Args[1:]); ok {
			os.Exit(code)
		}
	}
	code, _ := strconv.Atoi(os.Getenv("FAKE_HERDR_EXIT"))
	os.Exit(code)
}

// herdrPanes plays the herdr calls of `ccam agent --pane` on panes kept in
// the folder state, and returns the exit code; ok is false for any other
// call. `pane split` makes w1:p2, then w1:p3 and so on; `pane run <pane>
// <command>` runs the command as the pane's shell would (paneRun); `agent
// get` and `agent wait` (every 20 ms, until one of its --until statuses:
// idle, done or blocked by default) read the status the worker writes to
// <pane>.status, and fail as herdr does when the pane has no agent; `pane
// process-info --pane <pane>` shows the pane's shell at its prompt, or vim in
// front of it for a pane in FAKE_HERDR_BUSY (comma list), and fails once
// `pane close <pane>` has closed it.
func herdrPanes(state string, args []string) (code int, ok bool) {
	at := func(i int) string {
		if i < len(args) {
			return args[i]
		}
		return ""
	}
	closed := func(pane string) bool {
		_, err := os.Stat(filepath.Join(state, pane+".closed"))
		return err == nil
	}
	switch at(0) + " " + at(1) {
	case "pane split":
		counter := filepath.Join(state, "counter")
		n := 2
		if data, err := os.ReadFile(counter); err == nil {
			n, _ = strconv.Atoi(string(data))
		}
		must(os.WriteFile(counter, []byte(strconv.Itoa(n+1)), 0o600))
		fmt.Printf(`{"id":"1","result":{"type":"pane_info","pane":{"pane_id":"w1:p%d"}}}`+"\n", n)
	case "pane run":
		if closed(at(2)) {
			fmt.Fprintln(os.Stderr, `{"error":{"code":"pane_not_found","message":"pane not found"}}`)
			return 1, true
		}
		paneRun(state, at(2), at(3))
	case "pane process-info":
		pane := after(args, "--pane")
		if closed(pane) {
			fmt.Fprintln(os.Stderr, `{"error":{"code":"pane_not_found","message":"pane not found"}}`)
			return 1, true
		}
		front, name := 4000, "zsh"
		if slices.Contains(strings.Split(os.Getenv("FAKE_HERDR_BUSY"), ","), pane) {
			front, name = 4100, "vim"
		}
		fmt.Printf(`{"id":"1","result":{"type":"pane_process_info","process_info":{"pane_id":%s,"shell_pid":4000,"foreground_process_group_id":%d,`+
			`"tty":"/dev/ttys004","foreground_processes":[{"pid":%d,"name":%s,"argv":[%s]}]}}}`+"\n", js(pane), front, front, js(name), js(name))
	case "pane close":
		must(os.WriteFile(filepath.Join(state, at(2)+".closed"), nil, 0o600))
	case "agent get", "agent wait":
		var until []string
		for i, a := range args {
			if a == "--until" {
				until = append(until, at(i+1))
			}
		}
		if len(until) == 0 {
			until = []string{"idle", "done", "blocked"}
		}
		for {
			data, err := os.ReadFile(filepath.Join(state, at(2)+".status"))
			if err != nil || closed(at(2)) {
				fmt.Fprintln(os.Stderr, `{"error":{"code":"agent_not_found","message":"no agent in that pane"}}`)
				return 1, true
			}
			if status := string(data); at(1) == "get" || slices.Contains(until, status) {
				fmt.Printf(`{"id":"1","result":{"type":"agent_info","agent":{"agent":"claude","agent_status":%s}}}`+"\n", js(status))
				return 0, true
			}
			time.Sleep(20 * time.Millisecond)
		}
	default:
		return 0, false
	}
	return 0, true
}

// paneRun runs command as the shell of pane would: split at spaces, its first
// word found on FAKE_HERDR_PANE_PATH (else PATH), started without waiting for
// it, with the pane's environment, input from the null device and output to
// <pane>.out in state. A command that is not found does nothing, as a shell
// that only says so.
func paneRun(state, pane, command string) {
	words := strings.Fields(command)
	if len(words) == 0 {
		return
	}
	bin := ""
	for _, dir := range filepath.SplitList(cmp.Or(os.Getenv("FAKE_HERDR_PANE_PATH"), os.Getenv("PATH"))) {
		for _, name := range []string{words[0], words[0] + ".exe"} {
			if info, err := os.Stat(filepath.Join(dir, name)); bin == "" && err == nil && !info.IsDir() {
				bin = filepath.Join(dir, name)
			}
		}
	}
	if bin == "" {
		return
	}
	self, err := os.Executable()
	must(err)
	in, err := os.Open(os.DevNull)
	must(err)
	defer in.Close()
	out, err := os.OpenFile(filepath.Join(state, pane+".out"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must(err)
	defer out.Close()
	cmd := exec.Command(bin, words[1:]...)
	cmd.Env = append(os.Environ(), "HERDR_ENV=1", "HERDR_PANE_ID="+pane, "HERDR_BIN_PATH="+self)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, out
	must(cmd.Start())
	must(cmd.Process.Release())
}

// paneWorker plays Claude Code as `ccam agent --pane` runs it in a herdr pane
// (CCAM_AGENT=1 and HERDR_PANE_ID, no -p) or a terminal of the Herdr app
// (HC_TERMINAL_ID and FAKE_HC_STATE instead), and shows its host how it stands
// in the file status: it works on its first prompt (the argument after --) in
// the conversation of --session-id (a copy of --resume's first, as
// --fork-session makes) and adds a line to FAKE_AGENT_LOG (account, then the
// arguments). FAKE_WORKER_BLOCK (a Go duration) waits that long on the person
// first; with FAKE_WORKER_INTERRUPT the person interrupts its reply "half"
// and it goes on 300 ms later; an account in FAKE_WORKER_LIMIT (comma list)
// stops at its usage limit (five_hour, resetting in FAKE_LIMIT_RESET, 1h by
// default) instead of answering FAKE_WORKER_ANSWER (by default "done: " and
// the prompt's first 20 characters). Then it waits at its prompt for SIGTERM,
// a minute at most.
func paneWorker(args []string, dir, profile, status string) {
	show := func(s string) {
		must(os.WriteFile(status+".tmp", []byte(s), 0o600))
		must(os.Rename(status+".tmp", status))
	}
	show("working")
	id := after(args, "--session-id")
	cwd, err := os.Getwd()
	must(err)
	if real, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = real
	}
	conv := filepath.Join(dir, "projects", slug(cwd), id+".jsonl")
	must(os.MkdirAll(filepath.Dir(conv), 0o700))
	if from := after(args, "--resume"); from != "" {
		data, err := os.ReadFile(from)
		must(err)
		must(os.WriteFile(conv, data, 0o600))
	}
	prompt := ""
	if i := slices.Index(args, "--"); i >= 0 && i+1 < len(args) {
		prompt = args[i+1]
	}
	if log := os.Getenv("FAKE_AGENT_LOG"); log != "" {
		f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		must(err)
		fmt.Fprintf(f, "%s\t%s\n", profile, strings.Join(args, " "))
		f.Close()
	}
	now := func() string { return js(time.Now().UTC().Format(time.RFC3339Nano)) }
	reply := func(text string) string {
		return fmt.Sprintf(`{"isSidechain":false,"type":"assistant","timestamp":%s,"message":{"model":"claude-opus-5-5","role":"assistant","stop_reason":"end_turn","content":[{"type":"text","text":%s}]},"sessionId":%s}`,
			now(), js(text), js(id))
	}
	appendRows(conv, []string{fmt.Sprintf(`{"type":"user","message":{"role":"user","content":%s},"permissionMode":%s,"sessionId":%s,"timestamp":%s}`,
		js(prompt), js(cmp.Or(after(args, "--permission-mode"), "default")), js(id), now())})
	if s := os.Getenv("FAKE_WORKER_BLOCK"); s != "" {
		d, err := time.ParseDuration(s)
		must(err)
		show("blocked")
		time.Sleep(d)
		show("working")
	}
	if os.Getenv("FAKE_WORKER_INTERRUPT") != "" {
		appendRows(conv, []string{reply("half"),
			fmt.Sprintf(`{"type":"user","message":{"role":"user","content":[{"type":"text","text":"[Request interrupted by user]"}]},"sessionId":%s,"timestamp":%s}`, js(id), now())})
		show("idle")
		time.Sleep(300 * time.Millisecond)
		show("working")
	}
	if slices.Contains(strings.Split(os.Getenv("FAKE_WORKER_LIMIT"), ","), profile) {
		reset, err := time.ParseDuration(cmp.Or(os.Getenv("FAKE_LIMIT_RESET"), "1h"))
		must(err)
		appendRows(conv, []string{fmt.Sprintf(`{"isSidechain":false,"type":"assistant","timestamp":%s,`+
			`"message":{"model":"<synthetic>","role":"assistant","type":"message","content":[{"type":"text","text":%s}]},"apiError":"usage_limit_reached",`+
			`"apiErrorParams":{"rate_limit_info":{"status":"rejected","resetsAt":%d,"rateLimitType":"five_hour"}},"error":"rate_limit","isApiErrorMessage":true,"apiErrorStatus":429,"sessionId":%s}`,
			now(), js(cmp.Or(os.Getenv("FAKE_LIMIT_TEXT"), "You've hit your session limit · resets 3pm")), time.Now().Add(reset).Unix(), js(id))})
	} else {
		first := []rune(prompt)
		first = first[:min(len(first), 20)]
		appendRows(conv, []string{reply(cmp.Or(os.Getenv("FAKE_WORKER_ANSWER"), "done: "+string(first)))})
	}
	show("idle")
	time.Sleep(time.Minute)
	os.Exit(0)
}

// appendRows adds rows, if any, to the conversation at path.
func appendRows(path string, rows []string) {
	if len(rows) == 0 {
		return
	}
	must(os.MkdirAll(filepath.Dir(path), 0o700))
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must(err)
	fmt.Fprintln(f, strings.Join(rows, "\n"))
	f.Close()
}

// js is s as a JSON string.
func js(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
