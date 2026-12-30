package agent

import (
	"regexp"
	"strings"
)

// OMP's composer is a curved gutter under its status band, with any hint at the
// right of the same row:
//
//	 π > ◒ model > 📁 cwd ▶──────────...──╎─────┃────────200K─
//	╰─                                          ⇧⇥ to change thinking effort
//
// A draft starts right after the gutter. Only a line starting with ╰─ that ends
// the screen is that composer: an overlay (a picker, a dialog, an approval) is
// drawn after it or replaces it.

// ompKey is a key hint's key label: OMP formats keybindings as symbols or
// names, and a double-tapped key as the key twice.
const ompKey = `(?:(?:Ctrl\+?|Alt\+?|Shift\+?|Super\+?|[⌃⌥⇧⌘])*(?:Esc(?:ape)?|Enter|Return|Tab|Space|Backspace|Delete|Up|Down|Left|Right|Home|End|PgUp|PgDn|Ins|F(?:[1-9]|1[0-2])|[A-Za-z0-9]|[⏎⎋⇥␣⌫⌦↑↓←→]{1,2}))`

// ompHint is the hint OMP draws in its composer (composer-hints.ts): thinking
// effort before a conversation starts, or the running agents count.
var ompHint = regexp.MustCompile(`^(?:(?:` + ompKey + `) to change thinking effort|(?:` + ompKey + `)(?: (?:` + ompKey + `))? to see \d+ running agents?)$`)

// ompWorking is OMP's working row, which workingShown doesn't know: its
// starburst spinner and words, drawn just above the status band.
var ompWorking = regexp.MustCompile(`(?i)\b(?:Working|Thinking|Compacting|Retrying)\b(?:…|\.\.\.)|(?:\besc\b|\bctrl\+c\b)\s+Stop\b|[✶✸✹✺]|[\x{2800}-\x{28FF}]`)

// ompDialog are OMP's overlay/dialog footers and approval prompts, which take
// the keys a line typed into the composer would.
var ompDialog = regexp.MustCompile(`(?i)(?:^|\s)(?:esc|escape)\s+(?:close|back|cancel|deny)\b|(?:^|\s)(?:enter|ctrl\+enter)\s+(?:select|submit|save)\b|approve this call|deny this call|approve once|always allow|type to deny`)

// ompEmpty says lines end on OMP's composer with nothing typed in it: the last
// line is its ╰─ gutter, empty or carrying one of its known right-hand hints,
// with nothing at work, no dialog and nothing asking to allow something. Any
// text after the gutter is a draft.
func ompEmpty(lines []string) bool {
	if len(lines) == 0 {
		return false
	}
	line := lines[len(lines)-1]
	if !strings.HasPrefix(line, "╰─") {
		return false
	}
	if rest := strings.TrimSpace(strings.TrimPrefix(line, "╰─")); rest != "" && !ompHint.MatchString(rest) {
		return false
	}
	text := strings.Join(lines, "\n")
	if workingShown.MatchString(text) || permissionPrompts.MatchString(text) || ompDialog.MatchString(text) {
		return false
	}
	// OMP's working row sits just above the composer; look only there for
	// words a transcript can also say.
	hud := strings.Join(lines[max(0, len(lines)-6):len(lines)-1], "\n")
	if ompWorking.MatchString(hud) {
		return false
	}
	if _, ok := PromptShown(text); ok {
		return false
	}
	if _, ok := StalledPrompt(text); ok {
		return false
	}
	return true
}
