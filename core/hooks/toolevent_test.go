package hooks

import (
	"slices"
	"testing"
)

// A tool's command and the files it touches are read from the inputs agents send:
// Kiro's read (CLI 2.x) names its files in a list of operations.
func TestToolEventPaths(t *testing.T) {
	for _, c := range []struct {
		tool, input string
		paths       []string
		command     string
	}{
		{"Read", `{"file_path":"/w/main.go"}`, []string{"main.go"}, ""},
		{"read", `{"operations":[{"mode":"Line","path":"/w/.env"},{"mode":"Line","path":"/etc/hosts"}]}`, []string{".env", "/etc/hosts"}, ""},
		{"read_file", `{"path":"/w/a.md","offset":null}`, []string{"a.md"}, ""},
		{"shell", `{"command":"ls"}`, nil, "ls"},
	} {
		ev := ToolEvent("tool.before", c.tool, []byte(c.input), "/w")
		if !slices.Equal(ev.Paths, c.paths) || ev.Command != c.command {
			t.Errorf("%s %s: paths %q command %q", c.tool, c.input, ev.Paths, ev.Command)
		}
	}
}
