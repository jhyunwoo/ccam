package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/usage"
)

// strategy is a way of choosing accounts by usage, as the Settings tab
// offers it.
type strategy struct {
	value, name, about string
	label              string // what the tab line says; "" for none
}

// strategies are the values of auto_strategy in the order the Settings tab
// lists them.
var strategies = []strategy{
	{usage.Headroom, "Most room now", "the least 5-hour use, then weekly", ""},
	{usage.ExpiringWeekly, "Weekly reset soonest", "waste no weekly quota", "by weekly reset"},
	{usage.Expiring, "5-hour reset soonest", "waste no 5-hour quota", "by 5-hour reset"},
	{usage.Balance, "Even weekly use", "the most weekly quota left per day", "by balance"},
}

// strategyIndex is the strategy of cfg in strategies: headroom when
// auto_strategy is empty or not one ccam knows.
func strategyIndex(cfg *config.Config) int {
	for i, s := range strategies {
		if s.value == cfg.AutoStrategy {
			return i
		}
	}
	return 0
}

// currentStrategy is the strategy of cfg and whether ccam knows it. A
// strategy it does not know (a typo in config.toml) counts as headroom but
// is not the current one: no row is marked, and choosing any row writes it.
func currentStrategy(cfg *config.Config) (int, bool) {
	i := strategyIndex(cfg)
	return i, cfg.AutoStrategy == "" || strategies[i].value == cfg.AutoStrategy
}

// The Settings tab's options, as the cursor counts them: use_priority, one
// per strategy, auto_switch. The headings between them are only lines.
const settingsPriorityRow, settingsFirstStrategyRow = 0, 1

func settingsAutoSwitchRow() int { return settingsFirstStrategyRow + len(strategies) }

// settingsView is the six options under their three headings, and the line
// the cursor's row is on. The headings are only lines, so that line is not
// the row's number.
func (d *Dashboard) settingsView(w int) ([]string, int) {
	t := d.theme
	sel := d.cursor[tabSettings]
	cur, known := currentStrategy(d.cfg)

	labelW := max(ansi.StringWidth("Use priorities"), ansi.StringWidth("auto_switch"))
	for _, s := range strategies {
		labelW = max(labelW, ansi.StringWidth(s.name))
	}
	// A row is " ", the cursor, "[ ]", the label and two spaces; the last
	// column stays free, so a narrow screen cuts the explanation.
	aboutW := w - 1 - (1 + 2 + 3 + 1 + labelW + 2)

	var out []string
	at := -1
	heading := func(s string) { out = append(out, " "+t.bold().Render(s)) }
	row := func(i int, mark, label, about string, blocked bool) {
		cursor := "  "
		if i == sel {
			cursor = t.accent().Render(symCursor) + " "
			at = len(out)
			if !blocked {
				label = t.accent().Render(label)
			}
		}
		text := mark + " " + padRight(label, labelW)
		if blocked { // as the group editor draws a row that cannot be turned on
			text = padRight(t.inactive().Render(mark+" "+label), 3+1+labelW)
		}
		out = append(out, " "+cursor+text+"  "+t.dim().Render(ansi.Truncate(about, aboutW, symMore)))
	}
	box := func(on bool) string {
		if on {
			return "[" + t.success().Render(symOK) + "]"
		}
		return "[ ]"
	}
	radio := func(on bool) string {
		if on {
			return "(" + t.success().Render(symItem) + ")"
		}
		return "( )"
	}

	heading("Priority")
	row(settingsPriorityRow, box(d.cfg.UsePriority), "Use priorities", "lowest priority number first (p on Accounts)", false)
	out = append(out, "")
	heading("Choose accounts by")
	for i, s := range strategies {
		row(settingsFirstStrategyRow+i, radio(i == cur && known), s.name, s.about, false)
	}
	out = append(out, "")
	heading("At a usage limit")
	if d.goos == "windows" {
		row(settingsAutoSwitchRow(), "[ ]", "auto_switch", "ignored on Windows", true)
	} else {
		row(settingsAutoSwitchRow(), box(d.cfg.AutoSwitch), "auto_switch", "move a session to another account with room", false)
	}
	return out, at
}

// settingsKey moves between the options; enter changes the one under the
// cursor and saves it at once.
func (d *Dashboard) settingsKey(k tea.KeyPressMsg) tea.Cmd {
	if latinKey(k.String()) != "enter" {
		return d.moveCursor(k)
	}
	switch row := d.cursor[tabSettings]; {
	case row == settingsPriorityRow:
		on := !d.cfg.UsePriority
		cfg, err := d.be.SetUsePriority(on)
		msg := "priority is off: accounts are chosen by usage alone"
		if on {
			msg = "priority is on: the lowest number with room goes first"
		}
		d.after(cfg, err, msg)
	case row == settingsAutoSwitchRow():
		d.autoSwitch()
	default:
		i := row - settingsFirstStrategyRow
		// The current one stays: there is nothing to write.
		if cur, known := currentStrategy(d.cfg); i == cur && known {
			return nil
		}
		s := strategies[i]
		cfg, err := d.be.SetStrategy(s.value)
		d.after(cfg, err, "accounts are now chosen by "+strings.ToLower(s.name)+" ("+s.value+")")
	}
	return nil
}

// autoSwitch turns auto_switch off at once and on after asking: moving
// sessions between accounts is the user's call (doctor's auto_switch check
// says the same). Windows ignores the setting, so there nothing is saved.
func (d *Dashboard) autoSwitch() {
	if d.goos == "windows" {
		d.notice = notice{text: "auto_switch is ignored on Windows", err: true}
		return
	}
	if d.cfg.AutoSwitch {
		cfg, err := d.be.SetAutoSwitch(false)
		d.after(cfg, err, "auto_switch is off: a session stays on its account at a usage limit")
		return
	}
	body := "At a usage limit, ccam moves an interactive session it started to another account like the one it leaves (a seat of the same organization, or another personal plan) with room. Only sessions started from now on are moved (earlier ones only with relay = true), and the Health tab says what else it needs. Whether that fits Anthropic's terms is your call: https://ccam.dev/en/features/auto-switch"
	d.dlg = newConfirm("Turn auto_switch on?", body, "Yes, turn it on", func(d *Dashboard) tea.Cmd {
		cfg, err := d.be.SetAutoSwitch(true)
		d.after(cfg, err, "auto_switch is on: new sessions move to another account at a limit")
		return nil
	})
}
