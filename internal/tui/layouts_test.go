package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The letters the q, r, j and k keys type on the layouts latinKey knows;
// "" where a layout's letter is left out because a layout before it has
// that letter on another key.
func TestLatinKey(t *testing.T) {
	for _, tc := range []struct {
		layout     string
		q, r, j, k string
	}{
		{"Korean 2-set", "ㅂ", "ㄱ", "ㅓ", "ㅏ"},
		{"Russian, Ukrainian, Belarusian, Kazakh", "й", "к", "о", "л"},
		{"Arabic, Persian", "ض", "ق", "ت", "ن"},
		{"Hindi, Marathi InScript", "ौ", "ी", "र", "क"},
		{"Bengali InScript", "ৌ", "ী", "র", "ক"},
		{"Tamil InScript", "ௌ", "ீ", "ர", "க"},
		{"Telugu InScript", "ౌ", "ీ", "ర", "క"},
		{"Gujarati InScript", "ૌ", "ી", "ર", "ક"},
		{"Kannada InScript", "ೌ", "ೀ", "ರ", "ಕ"},
		{"Malayalam InScript", "ൌ", "ീ", "ര", "ക"},
		{"Gurmukhi InScript", "ੌ", "ੀ", "ਰ", "ਕ"},
		{"Odia InScript", "ୌ", "ୀ", "ର", "କ"},
		{"Thai Kedmanee", "ๆ", "พ", "่", "า"},
		{"Japanese kana", "た", "す", "ま", "の"},
		{"Zhuyin", "ㄆ", "ㄐ", "ㄨ", "ㄜ"},
		{"Greek", "", "ρ", "ξ", "κ"},
		{"Hebrew", "", "ר", "ח", "ל"},
		{"Georgian", "ქ", "რ", "ჯ", "კ"},
		{"Armenian", "ճ", "ս", "ի", "տ"},
		{"Urdu phonetic", "", "ر", "ج", "ک"},
		{"Urdu NLA", "", "د", "ا", "ک"},
		{"Bulgarian BDS", "", "и", "т", "н"},
		{"Serbian, Macedonian", "љ", "р", "ј", ""},
		{"Bangla (Bangladesh)", "", "প", "", "ত"},
		{"Armenian phonetic", "ճ", "ր", "յ", "կ"},
	} {
		for i, s := range []string{tc.q, tc.r, tc.j, tc.k} {
			if want := "qrjk"[i : i+1]; s != "" && latinKey(s) != want {
				t.Errorf("%s: %q is %q, want %q", tc.layout, s, latinKey(s), want)
			}
		}
	}
	for s, want := range map[string]string{
		"ق": "r", // Urdu phonetic's q is Arabic's r
		"к": "r", // Serbian's k is Russian's r
		"ক": "k", // Bangladesh's j is Bengali InScript's k
		"ط": "ط", // Urdu NLA's q is ' on Arabic: it would quit there
		"ঙ": "ঙ", // Bangladesh's q is shift+u on Bengali InScript
		"ж": "ж", "R": "R", "x": "x", "alt+к": "alt+к", "кк": "кк", "enter": "enter", "": "",
	} {
		if got := latinKey(s); got != want {
			t.Errorf("%q is %q, want %q", s, got, want)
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

// Refresh, move and quit work on another layout without switching to
// English, in dialogs and checklists too; a text field keeps the letter.
func TestOtherLayoutKeys(t *testing.T) {
	f := newFake(t)
	press(t, dash(f), "right", "ㄱ") // the Agents tab asks again
	if n := asked(f); n != 2 {
		t.Fatalf("refresh: asked %d times: %v", n, f.calls)
	}

	d := dash(newFake(t))
	if press(t, d, "о"); d.cursor[tabAccounts] != 1 {
		t.Fatalf("down: cursor %d", d.cursor[tabAccounts])
	}
	if press(t, d, "л"); d.cursor[tabAccounts] != 0 {
		t.Fatalf("up: cursor %d", d.cursor[tabAccounts])
	}
	if _, cmd := d.Update(key("ㅂ")); !quits(cmd) {
		t.Fatal("ㅂ did not quit")
	}

	d = dash(newFake(t))
	press(t, d, "x", "ㅓ") // remove starts on No
	if c, ok := d.dlg.(*confirmDialog); !ok || c.cursor != 1 {
		t.Fatalf("confirm: %#v", d.dlg)
	}
	if press(t, d, "ㅂ"); d.dlg != nil {
		t.Fatalf("q left the confirm open: %#v", d.dlg)
	}
	press(t, d, "o", "ㅓ")
	if c, ok := d.dlg.(*choiceDialog); !ok || c.cursor != 1 {
		t.Fatalf("choice: %#v", d.dlg)
	}
	if press(t, d, "ㅂ"); d.dlg != nil {
		t.Fatalf("q left the choice open: %#v", d.dlg)
	}
	press(t, d, "s", "о")
	if g, ok := d.dlg.(*groupsDialog); !ok || g.list.cursor != 1 {
		t.Fatalf("checklist: %#v", d.dlg)
	}
	if press(t, d, "й"); d.dlg != nil {
		t.Fatalf("q left the checklist open: %#v", d.dlg)
	}
	press(t, d, "s", "о", "space", "enter")
	if _, ok := d.dlg.(*planDialog); !ok {
		t.Fatalf("plan: %#v\n%s", d.dlg, screen(d))
	}
	if press(t, d, "й"); d.dlg != nil {
		t.Fatalf("q left the plan open: %#v", d.dlg)
	}

	press(t, d, "e", "ㅂ", "к")
	if in, ok := d.dlg.(*inputDialog); !ok || in.in.Value() != "personalㅂк" {
		t.Fatalf("text field: %#v", d.dlg)
	}

	m, _ := newMigrate().Update(key("о"))
	if p := m.(MigratePicker); p.list.cursor != 1 {
		t.Fatalf("migrate: cursor %d", p.list.cursor)
	}
	if _, cmd := m.Update(key("й")); !quits(cmd) {
		t.Fatal("й did not cancel the migrate picker")
	}
}
