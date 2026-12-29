package transcript

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Rows yields the prompts a person sent, the replies with their token
// counts and the owner rows, and nothing of what Claude Code adds itself.
func TestRows(t *testing.T) {
	long := strings.Repeat("x", 200_000) // longer than the reader's buffer
	lines := []string{
		`{"type":"session-owner","accountUuid":"acct-1","organizationUuid":"org-1","via":"login","sessionId":"s"}`,
		`{"type":"user","timestamp":"2026-12-27T10:00:00Z","cwd":"/home/u/code/app","message":{"role":"user","content":"secret words"}}`,
		`{"type":"assistant","timestamp":"2026-12-27T10:00:05Z","cwd":"/home/u/code/app","message":{"id":"msg_1","model":"claude-opus-5-5","content":[{"type":"text","text":"reply words"}],"usage":{"input_tokens":10,"cache_read_input_tokens":200,"cache_creation_input_tokens":30,"cache_creation":{"ephemeral_1h_input_tokens":20,"ephemeral_5m_input_tokens":10},"output_tokens":4,"speed":"standard","inference_geo":"global"}}}`,
		`{"type":"user","timestamp":"2026-12-27T10:00:06Z","message":{"role":"user","content":[{"type":"tool_result","content":"` + long + `"}]}}`,
		`{"type":"user","isMeta":true,"timestamp":"2026-12-27T10:00:07Z","message":{"role":"user","content":"a reminder"}}`,
		`{"type":"user","timestamp":"2026-12-27T10:00:08Z","message":{"role":"user","content":"<local-command-stdout>x</local-command-stdout>"}}`,
		`{"type":"assistant","timestamp":"2026-12-27T10:00:09Z","message":{"id":"msg_2","model":"<synthetic>","usage":{"input_tokens":0,"output_tokens":0}}}`,
		`{"type":"assistant","timestamp":"2026-12-27T10:00:10Z","message":{"id":"msg_3","model":"claude-haiku-5-5","usage":{"input_tokens":1,"cache_read_input_tokens":null,"cache_creation":null,"output_tokens":2,"speed":"fast","inference_geo":"us"}}}`,
		`{"type":"assistant","timestamp":"2026-12-27T10:00:11Z","message":{"id":"msg_4","model":"claude-haiku-5-5","usage":{"input_tokens":-1,"output_tokens":2}}}`,
		`{"type":"assistant","timestamp":"2026-12-27T10:00:12Z","message":{"id":"msg_5","model":"claude-haiku-5-5"}}`,
		`{"type":"session-owner","organizationUuid":"org-1"}`,
		`{"type":"user","timestamp":"2026-12-27T10:00:30Z","message":{"role":"user","content":[{"type":"text","text":"ccam moved this conversation. Continue."}]}}`,
		`{"type":"user","timestamp":"2026-12-27T10:00:31Z","message":{"role":"user","content":[{"type":"tool_result","content":"ccam moved this conversation"}]}}`,
		`{"type":"user","timestamp":"2026-12-27T10:01:00Z","message":{"role":"user","content":[{"type":"text","text":"` + long + `"}]}}`,
		`{"type":"assistant","timestamp":"2026-12-27T10:01:05Z","message":{"id":"msg_6","model":"claude-opus-5-5","usage":{"input_tokens":7,"output_tok`, // half written
	}
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	var got []Row
	if err := Rows(path, []string{"never said", "ccam moved this conversation"}, func(r Row) { got = append(got, r) }); err != nil {
		t.Fatal(err)
	}
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	want := []Row{
		{Kind: Owner, Account: "acct-1", Org: "org-1"},
		{Kind: Prompt, At: at("2026-12-27T10:00:00Z"), Cwd: "/home/u/code/app"},
		{Kind: Reply, At: at("2026-12-27T10:00:05Z"), Cwd: "/home/u/code/app", MessageID: "msg_1", Model: "claude-opus-5-5", Input: 10, CacheRead: 200, CacheWrite: 30, Output: 4, CacheWrite1h: 20},
		{Kind: Reply, At: at("2026-12-27T10:00:10Z"), MessageID: "msg_3", Model: "claude-haiku-5-5", Input: 1, Output: 2, Fast: true, US: true},
		{Kind: Prompt, At: at("2026-12-27T10:00:30Z"), Marked: true},
		{Kind: Prompt, At: at("2026-12-27T10:01:00Z")},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d rows, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: %+v, want %+v", i, got[i], want[i])
		}
	}
	if err := Rows(filepath.Join(t.TempDir(), "none.jsonl"), nil, func(Row) {}); err == nil {
		t.Fatal("a missing file is an error")
	}
}
