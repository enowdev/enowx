package agent

import (
	"os"
	"strings"
	"testing"
)

// ompOnWindows is OMP 19.9.0's idle composer on Windows, from a session at rest:
// its status band above the curved ╰─ gutter, with a draft or a hint on it.
func ompOnWindows(draft, hint string) string {
	row := "╰─"
	if draft != "" {
		row = "╰─ " + draft
	} else if hint != "" {
		row = "╰─" + strings.Repeat(" ", 120) + hint
	}
	return " Connected to MCP servers: rea, ssh, stitch.\n\n" +
		" π > ◒ DeepSeek/DeepSeek-v4.1-flash-1214-free > 📁 ~/AppData/Local/Temp ▶─────────────14%─────────────────────────────────────────────────╎─────────┃────────────200K─\n" +
		row + "\n"
}

// OMP's composer with nothing typed reads as empty, so lines for GOD of Agents
// go in; with a draft it doesn't, nor while OMP works, shows a dialog or asks
// to allow something.
func TestOMPComposer(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cases := []struct {
		name   string
		screen string
		empty  bool
	}{
		{"Windows, idle from the real screen", read("omp-19.9.0-empty.txt"), true},
		{"Windows, a draft from the real screen", read("omp-19.9.0-draft.txt"), false},
		{"Windows, empty with a thinking-effort hint", ompOnWindows("", "⇧⇥ to change thinking effort"), true},
		{"Windows, empty with no hint", ompOnWindows("", ""), true},
		{"Windows, its ASCII key hint", ompOnWindows("", "Shift+Tab to change thinking effort"), true},
		{"Windows, running agents hint", ompOnWindows("", "←← to see 2 running agents"), true},
		{"Windows, ASCII running agents hint", ompOnWindows("", "Left Left to see 1 running agent"), true},
		{"Windows, a draft", ompOnWindows("keren, cek juga footer di halaman /perusahaan", ""), false},
		{"Windows, a draft that looks like a hint", ompOnWindows("draft to change thinking effort", ""), false},
		{"working, starburst spinner", strings.Replace(ompOnWindows("", ""), "Connected to MCP servers: rea, ssh, stitch.", " ✶ 12s · Working…", 1), false},
		{"working, its Stop key", strings.Replace(ompOnWindows("", ""), "Connected to MCP servers: rea, ssh, stitch.", " π > ◒ model · Working…                                    esc Stop", 1), false},
		{"working, braille spinner", strings.Replace(ompOnWindows("", ""), "Connected to MCP servers: rea, ssh, stitch.", " ⠸ Compacting…", 1), false},
		{"an overlay after the composer", ompOnWindows("", "") + "╭──────────────────────────────────────────────────────────────────────────────╮\n│ Pick a model                                                                 │\n╰──────────────────────────────────────────────────────────────────────────────╯\n", false},
		{"an approval prompt", strings.Replace(ompOnWindows("", ""), "Connected to MCP servers: rea, ssh, stitch.", " Approve this call  ctrl+enter\n Deny this call  esc", 1), false},
		{"a permission question", strings.Replace(ompOnWindows("", ""), "Connected to MCP servers: rea, ssh, stitch.", " Do you want to run this command?\n   ❯ 1. Yes\n     2. No", 1), false},
		{"a dialog hint above the composer", strings.Replace(ompOnWindows("", ""), "Connected to MCP servers: rea, ssh, stitch.", " Resume Session\n 1. earlier task\n esc close", 1), false},
	}
	for _, c := range cases {
		if got := PromptEmpty(c.screen); got != c.empty {
			t.Errorf("%s: PromptEmpty = %v, want %v", c.name, got, c.empty)
		}
	}
}

// A ╰─ line that isn't the screen's end, or whose text isn't OMP's hint, isn't
// an empty composer.
func TestOMPComposerNeedsItsEnd(t *testing.T) {
	cases := []struct {
		screen string
		empty  bool
	}{
		{"some output\n╰─", true},
		{"some output\n╰─ ⇧⇥ to change thinking effort\n", true},
		{"some output\n╰─ draft\nmore output", false},
		{"some output\n╰─ ⇧⇥ to change thinking effort and more", false},
	}
	for _, c := range cases {
		if got := PromptEmpty(c.screen); got != c.empty {
			t.Errorf("PromptEmpty = %v, want %v for:\n%s", got, c.empty, c.screen)
		}
	}
}
