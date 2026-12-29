package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/signin"
	"github.com/jhyunwoo/ccam/internal/tokens"
)

// The Korean 2-set layout from its chart: the jamo each key types, then
// the keys where shift types another jamo.
const (
	koreanTyped = "ㅂㅈㄷㄱㅅㅛㅕㅑㅐㅔㅁㄴㅇㄹㅎㅗㅓㅏㅣㅋㅌㅊㅍㅠㅜㅡㅃㅉㄸㄲㅆㅒㅖ"
	koreanKeys  = "qwertyuiopasdfghjklzxcvbnmQWERTOP"
)

func TestLatinKey(t *testing.T) {
	for i, r := range []rune(koreanTyped) {
		if got := latinKey(string(r)); got != koreanKeys[i:i+1] {
			t.Errorf("%q is %q, want %q", r, got, koreanKeys[i:i+1])
		}
	}
	// Only Korean: what other layouts type in the place of a key command
	// stays as it is, and so does what is not one key.
	for _, s := range []string{
		"й", "к", "о", "ق", "ी", "१", "พ", "た", "ㄐ", "ρ", "ר", "ქ", "ճ", "é", "ñ", "ö",
		"ㅂㅂ", "alt+ㅂ", "x", "R", "1", "?", "enter", "",
	} {
		if got := latinKey(s); got != s {
			t.Errorf("%q is %q, want it unchanged", s, got)
		}
	}
}

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

// Refresh, move and quit work on the Korean layout without switching to
// English, in the migrate picker too; a text field keeps the jamo.
func TestKoreanKeys(t *testing.T) {
	f := newFake(t)
	press(t, dash(f), "right", "ㄱ") // the Agents tab asks again
	if n := asked(f); n != 2 {
		t.Fatalf("refresh: asked %d times: %v", n, f.calls)
	}

	d := dash(newFake(t))
	if press(t, d, "ㅓ"); d.cursor[tabAccounts] != 1 {
		t.Fatalf("down: cursor %d", d.cursor[tabAccounts])
	}
	if press(t, d, "ㅏ"); d.cursor[tabAccounts] != 0 {
		t.Fatalf("up: cursor %d", d.cursor[tabAccounts])
	}
	if _, cmd := d.Update(key("ㅂ")); !quits(cmd) {
		t.Fatal("ㅂ did not quit")
	}

	d = dash(newFake(t))
	press(t, d, "e", "ㅂ", "ㄱ")
	if in, ok := d.dlg.(*inputDialog); !ok || in.in.Value() != "personalㅂㄱ" {
		t.Fatalf("text field: %#v", d.dlg)
	}

	m, _ := newMigrate().Update(key("ㅓ"))
	if p := m.(MigratePicker); p.list.cursor != 1 {
		t.Fatalf("migrate: cursor %d", p.list.cursor)
	}
	if _, cmd := m.Update(key("ㅂ")); !quits(cmd) {
		t.Fatal("ㅂ did not cancel the migrate picker")
	}
}

// A screen and what it led to, to compare two runs of the same keys.
type keyRun func(t *testing.T) (tea.Model, func(tea.Model) string)

func dashRun(t *testing.T) (tea.Model, func(tea.Model) string) {
	f := newFake(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	f.agents = sampleAgents(now)
	f.hours = []tokens.Hour{{At: now, Account: "work", Count: tokens.Count{Sent: 5, Calls: 1}}}
	f.cfg.Folders = []config.Folder{{Path: "/home/me", Account: "side"}}
	d := dash(f)
	d.now = func() time.Time { return now }
	return d, func(m tea.Model) string {
		d := m.(*Dashboard)
		return fmt.Sprintf("%s\n%q\n%+v %v %q", screen(m), f.calls, d.Result(), d.cursor, d.digits)
	}
}

func signInsRun(t *testing.T) (tea.Model, func(tea.Model) string) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	f := signFake(t, "c1", "c2")
	f.found["c1"] = SignInFound{Servers: []string{"alpha", "bravo"}}
	sendEvents(f, signin.Event{Key: signin.Key{Account: "c1", Server: "alpha"}, Kind: signin.Waiting, URL: "https://a.example/1", Expires: now.Add(time.Minute)})
	d := openSignIns(t, f, now)
	return d, func(m tea.Model) string { return fmt.Sprintf("%s\n%q", screen(m), f.calls) }
}

func wizardRun(start func() tea.Model) keyRun {
	return func(t *testing.T) (tea.Model, func(tea.Model) string) {
		return start(), func(m tea.Model) string {
			w := m.(Wizard)
			a, api := w.Answers(), "no API"
			if a.API != nil {
				api = fmt.Sprintf("%+v", *a.API)
			}
			a.API = nil
			return fmt.Sprintf("%s\n%v %v %+v %s", wizardView(m), w.Done(), w.cancelled, a, api)
		}
	}
}

// Every key command does on the Korean layout what it does in English: the
// jamo in the place of the English keys give the same screen and the same
// calls. Keys that type no jamo (enter, an arrow, a digit) are the same on
// both layouts.
func TestKoreanKeysMatchEnglish(t *testing.T) {
	right := func(n int, keys ...string) []string {
		return append(slices.Repeat([]string{"right"}, n), keys...)
	}
	newAccount := wizardRun(func() tea.Model { return NewWizard(&config.Config{}, "gw") })
	for _, tc := range []struct {
		run  keyRun
		keys []string
	}{
		{dashRun, []string{"r"}}, {dashRun, []string{"k"}}, {dashRun, []string{"k", "j"}}, {dashRun, []string{"g"}},
		{dashRun, []string{"n"}}, {dashRun, []string{"p"}}, {dashRun, []string{"P"}}, {dashRun, []string{"o"}},
		{dashRun, []string{"o", "j"}}, {dashRun, []string{"u"}}, {dashRun, []string{"a"}}, {dashRun, []string{"l"}},
		{dashRun, []string{"s"}}, {dashRun, []string{"s", "j", "x"}}, {dashRun, []string{"d"}}, {dashRun, []string{"f"}},
		{dashRun, []string{"e"}}, {dashRun, []string{"c"}}, {dashRun, []string{"x"}}, {dashRun, []string{"x", "j"}},
		{dashRun, []string{"x", "q"}}, {dashRun, []string{"b"}}, {dashRun, []string{"w"}},
		{dashRun, right(1, "x")}, {dashRun, right(1, "j", "enter")},
		{dashRun, right(2, "d")}, {dashRun, right(2, "a")},
		{dashRun, right(3, "n")}, {dashRun, right(3, "e")}, {dashRun, right(3, "x")},
		{dashRun, right(3, "enter", "x")}, {dashRun, right(3, "enter", "j", "x")},
		{dashRun, right(4, "n")}, {dashRun, right(4, "x")},
		{dashRun, []string{"left", "left", "f"}},
		{dashRun, right(8, "j", "j", "enter")}, {dashRun, right(8, "j", "k")},
		{signInsRun, []string{"o"}}, {signInsRun, []string{"p"}}, {signInsRun, []string{"j", "x"}}, {signInsRun, []string{"r"}},
		{newAccount, []string{"j", "enter"}},
		{wizardRun(shortcutWizard), []string{"3", "enter", "y"}}, {wizardRun(shortcutWizard), []string{"3", "enter", "n"}},
		{wizardRun(shortcutWizard), []string{"3", "j", "x"}},
	} {
		play := func(keys []string) string {
			m, state := tc.run(t)
			return state(press(t, m, keys...))
		}
		korean := make([]string, len(tc.keys))
		for i, k := range tc.keys {
			korean[i] = k
			if j := strings.Index(koreanKeys, k); len(k) == 1 && j >= 0 {
				korean[i] = string([]rune(koreanTyped)[j])
			}
		}
		if slices.Equal(korean, tc.keys) {
			t.Errorf("%q: no key types a jamo, so the case shows nothing", tc.keys)
			continue
		}
		english := play(tc.keys)
		if english == play(tc.keys[:len(tc.keys)-1]) {
			t.Errorf("%q: the last key does nothing in English, so the case shows nothing", tc.keys)
			continue
		}
		if got := play(korean); got != english {
			t.Errorf("%q (%q) differs from English:\n%s\n--- English:\n%s", tc.keys, korean, got, english)
		}
	}
}
