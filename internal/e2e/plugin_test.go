package e2e

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jhyunwoo/ccam/internal/handoff"
)

// The plugin's instructions are what Claude tells the person: they must
// match what ccam does. /ccam:switch is how a session moves on, and
// `ccam next --continue` works between accounts that do not share history.
func TestPluginSaysHowToCarryOn(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(repoRoot(), "plugins", "ccam", path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	skill := read(filepath.Join("skills", "ccam", "SKILL.md"))
	if !strings.Contains(skill, "/ccam:switch") || !strings.Contains(skill, "ccam next --continue") || strings.Contains(skill, "must share") {
		t.Fatalf("SKILL.md:\n%s", skill)
	}
	// The hook cannot end Claude Code on Windows: the person types /exit
	// there, and the relay carries the conversation on then.
	if !strings.Contains(skill, "on Windows, once they type `/exit`") {
		t.Fatalf("SKILL.md does not say what Windows takes:\n%s", skill)
	}
	// Without the hook, the account /ccam:switch names is unknown to ccam.
	if sw := read(filepath.Join("commands", "switch.md")); !strings.Contains(sw, "/ccam:switch <account>") {
		t.Fatalf("switch.md:\n%s", sw)
	}
	// With auto_switch, a session can start on another account with ccam's
	// fixed first message; the skill says what it means, and the hooks'
	// description names it. A long conversation goes on more cheaply from
	// ccam's summary.
	if !strings.Contains(skill, "auto_switch") || !strings.Contains(skill, handoff.ContinuePrompt) || !strings.Contains(skill, handoff.SubagentPrompt) ||
		!strings.Contains(skill, "ccam next --continue --brief") {
		t.Fatalf("SKILL.md does not explain auto_switch and --brief:\n%s", skill)
	}
	if hooks := read(filepath.Join("hooks", "hooks.json")); !strings.Contains(hooks, "auto_switch") {
		t.Fatalf("hooks.json:\n%s", hooks)
	}
}

// Only the person moves a conversation to another account. Claude Code
// expands a slash command in the prompt of a job the model scheduled
// (CronCreate, ScheduleWakeup) or of a durable one in
// .claude/scheduled_tasks.json like a typed one, and runs the switch hook
// for it; with disable-model-invocation it does not expand /ccam:switch for
// the model, and the prompt reaches the model as plain text.
func TestSwitchIsThePersonsCommand(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(), "plugins", "ccam", "commands", "switch.md"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	end := slices.Index(lines[1:], "---")
	if lines[0] != "---" || end < 0 || !slices.Contains(lines[1:1+end], "disable-model-invocation: true") {
		t.Fatalf("switch.md's frontmatter lets the model invoke it:\n%s", data)
	}
}

// Inside herdr the skills run workers in panes: the ccam skill says how, and
// that this comes before herdr's own way of starting Claude (which types a
// plain `claude` and so bypasses ccam); the plan-running skill passes --pane
// on every dispatch; and no worker is told it may ask the person anything,
// because its questions travel back in its report.
func TestSkillsUsePanesInHerdr(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(repoRoot(), "plugins", "ccam", path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	skill := read(filepath.Join("skills", "ccam", "SKILL.md"))
	for _, want := range []string{"ccam agent --pane", "herdr pane close", "herdr agent start", "ccam $(ccam pick)"} {
		if !strings.Contains(skill, want) {
			t.Errorf("ccam SKILL.md lacks %q", want)
		}
	}
	if desc, _, _ := strings.Cut(skill, "\n---\n"); !strings.Contains(desc, "herdr pane") {
		t.Errorf("ccam SKILL.md description does not name a herdr pane as a trigger:\n%s", desc)
	}
	adSkill := filepath.Join("skills", "agent-driven-development")
	if !strings.Contains(read(filepath.Join(adSkill, "SKILL.md")), "--pane") {
		t.Error("agent-driven-development SKILL.md does not pass --pane")
	}
	for _, tmpl := range []string{"implementer-prompt.md", "task-reviewer-prompt.md", "re-review-prompt.md"} {
		if !strings.Contains(read(filepath.Join(adSkill, tmpl)), "Do not ask the user; put any question in your report.") {
			t.Errorf("%s does not tell the worker to put questions in its report", tmpl)
		}
	}
	// Installed copies only update on a version change.
	for plugin, version := range map[string]string{"ccam": "0.7.1", "ccam-agents": "0.2.2", "ccam-herdr": "0.2.0"} {
		if manifest := read(filepath.Join("..", plugin, ".claude-plugin", "plugin.json")); !strings.Contains(manifest, `"version": "`+version+`"`) {
			t.Errorf("%s plugin.json is not version %s:\n%s", plugin, version, manifest)
		}
	}
}

// The Herdr app (herdr-core, `hc`) is a second host for panes: the ccam skill
// says that ccam agent --pane is how Claude Code starts there, not hc run or
// an hc template, and that an empty Claude for the person opens through
// herdr-app; the plan-running skill covers it wherever it says herdr; and
// the ccam-herdr plugin says it serves both and which ccam it needs.
func TestSkillsUseHerdrApp(t *testing.T) {
	read := func(path ...string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(append([]string{repoRoot()}, path...)...))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	skill := read("plugins", "ccam", "skills", "ccam", "SKILL.md")
	for _, want := range []string{"Herdr app", "HC_TERMINAL_ID", "hc run", "herdr-app do tab.new", `herdr-app do tab.new --name <account> --folder "$PWD" --argv '["ccam","<account>"]'`, "ccam agent --pane", "hc send", "hc wait", "--pane --resume", "--pane needs herdr"} {
		if !strings.Contains(skill, want) {
			t.Errorf("ccam SKILL.md lacks %q", want)
		}
	}
	if desc, _, _ := strings.Cut(skill, "\n---\n"); !strings.Contains(desc, "Herdr app") || !strings.Contains(desc, "`hc`") {
		t.Errorf("ccam SKILL.md description does not name the Herdr app and hc as triggers:\n%s", desc)
	}
	adSkill := read("plugins", "ccam", "skills", "agent-driven-development", "SKILL.md")
	for _, want := range []string{"Herdr app", "HC_TERMINAL_ID", "hc read", "command -v herdr-core || command -v hc", "--pane needs herdr"} {
		if !strings.Contains(adSkill, want) {
			t.Errorf("agent-driven-development SKILL.md lacks %q", want)
		}
	}
	for _, name := range []string{"ccam", "ccam-herdr"} {
		version := map[string]string{"ccam": "0.7.1", "ccam-herdr": "0.2.0"}[name]
		if manifest := read("plugins", name, ".claude-plugin", "plugin.json"); !strings.Contains(manifest, `"version": "`+version+`"`) {
			t.Errorf("%s plugin.json is not version %s:\n%s", name, version, manifest)
		}
	}
	for _, path := range [][]string{{"plugins", "ccam-herdr", ".claude-plugin", "plugin.json"}, {"plugins", "ccam-herdr", "hooks", "hooks.json"}, {".claude-plugin", "marketplace.json"}} {
		if data := read(path...); !strings.Contains(data, "Herdr app") {
			t.Errorf("%s does not say the plugin covers the Herdr app", filepath.Join(path...))
		}
	}
}
