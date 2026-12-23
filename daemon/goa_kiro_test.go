package daemon

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/enowx/enowx/core/agent"
	"github.com/enowx/enowx/core/session"
	"github.com/enowx/enowx/proto"
)

// GOA on Kiro starts on enowX's profile, enforced on the board; its hooks, sent
// as Kiro sends them (CLI 2.33.1 and its --v3), refuse what isn't enowX's or a
// file's, keep it from reading secrets it can't ask about, report its turns, and
// take waiting lines at a prompt only, where Kiro reads them.
func TestGOAOnKiro(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	if cache, err := os.UserCacheDir(); err == nil {
		t.Setenv("XDG_CACHE_HOME", cache) // the terminal's library, downloaded once
	}
	home := t.TempDir()
	t.Setenv("HOME", home) // its profile goes in this Kiro home
	bin := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done > \"$0.args\"\nwhile read -r line; do echo \"heard: $line\"; done\n"
	os.WriteFile(filepath.Join(bin, "kiro-cli"), []byte(script), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	srv, _ := hookServer(t)
	c := connect(t, srv, nil)
	g, err := c.CreateSession(proto.SessionCreateParams{Agent: "kiro", GOA: true})
	if err != nil {
		t.Fatal(err)
	}
	var args []string
	waitFor(t, "kiro-cli started", func() bool {
		data, _ := os.ReadFile(filepath.Join(bin, "kiro-cli.args"))
		args = strings.Split(strings.TrimSpace(string(data)), "\n")
		return len(data) > 0
	})
	if i := slices.Index(args, "--agent"); i < 0 || i+1 >= len(args) || args[i+1] != agent.KiroGOAProfile || args[0] != "chat" {
		t.Errorf("Kiro as GOA: %q", args)
	}
	profile, err := os.ReadFile(filepath.Join(home, ".kiro", "agents", agent.KiroGOAProfile+".json"))
	if err != nil || !strings.Contains(string(profile), `"preToolUse"`) || !strings.Contains(string(profile), `"ENOWX_GOA": "1"`) {
		t.Fatalf("its profile: %v\n%s", err, profile)
	}
	if b := goaBoardOf(t, c); b.Session != g.ID || b.Agent != "kiro" || b.Level != proto.GOAEnforced {
		t.Errorf("the board, on Kiro: %+v", b)
	}

	t.Setenv(session.EnvSession, g.ID)
	for _, in := range []string{
		`{"hook_event_name":"preToolUse","tool_name":"shell","tool_tags":["shell","@builtin"],"tool_input":{"command":"go version"}}`,
		`{"hook_event_name":"PreToolUse","tool_name":"execute_bash","tool_input":{"command":"go test ./..."}}`,
		`{"hook_event_name":"preToolUse","tool_name":"@probe/echo","tool_input":{"text":"ping"}}`,
		`{"hook_event_name":"PreToolUse","tool_name":"tool_load","tool_input":{"tool_ids":["probe::echo"]}}`,
		`{"hook_event_name":"preToolUse","tool_name":"write","tool_input":{"command":"create","path":"/src/shop/plan.md","content":"x"}}`,
		`{"hook_event_name":"preToolUse","tool_name":"read","tool_input":{"operations":[{"mode":"Line","path":"/src/shop/.env"}]}}`,
		`{"hook_event_name":"preToolUse","tool_name":"code","tool_input":{"operation":"pattern_rewrite"}}`,
	} {
		code, _, reason := hookOf(in, "--event", proto.HookToolBefore, "--agent=kiro")
		if code != 2 || !strings.Contains(reason, "GOD of Agents") {
			t.Errorf("%s: exit %d, %q", in, code, reason)
		}
	}
	for _, in := range []string{
		`{"hook_event_name":"preToolUse","tool_name":"@enowx/goa_board","tool_input":{}}`,
		`{"hook_event_name":"PreToolUse","tool_name":"mcp_enowx_goa_board","tool_input":{}}`,
		`{"hook_event_name":"PreToolUse","tool_name":"tool_load","tool_input":{"tool_ids":["enowx::goa_board"]}}`,
		`{"hook_event_name":"preToolUse","tool_name":"read","tool_input":{"operations":[{"mode":"Line","path":"/src/shop/totals.go"}]}}`,
		`{"hook_event_name":"preToolUse","tool_name":"write","tool_input":{"command":"create","path":"` + filepath.Join(srv.goaDir(), "plan.md") + `","content":"x"}}`,
	} {
		if code, _, reason := hookOf(in, "--event", proto.HookToolBefore, "--agent=kiro"); code != 0 {
			t.Errorf("%s: refused: %q", in, reason)
		}
	}

	// A line for GOA waits through a tool's end and a turn's end, whose output Kiro
	// doesn't read, and goes at the next prompt.
	sess, _ := srv.sessions.Get(g.ID)
	srv.goaTell("[enowX GOA] Task t1 is done")
	if _, out, _ := hookOf(`{"hook_event_name":"postToolUse","tool_name":"read","tool_input":{}}`, "--event", proto.HookToolAfter, "--state", proto.StateWorking, "--agent=kiro"); out != "" {
		t.Errorf("a line at a tool's end: %q", out)
	}
	if _, out, _ := hookOf(`{"hook_event_name":"stop","assistant_response":"Handed it to codex."}`, "--event", proto.HookTurnDone, "--state", proto.StateDone, "--agent=kiro"); out != "" {
		t.Errorf("a line at a turn's end: %q", out)
	}
	if st := sess.Info().State; st != proto.StateDone {
		t.Errorf("after its turn: state %q", st)
	}
	if _, out, _ := hookOf(`{"hook_event_name":"userPromptSubmit","prompt":"what's next?"}`, "--event", proto.HookPromptStart, "--state", proto.StateWorking, "--agent=kiro"); !strings.Contains(out, "Task t1 is done") || strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Errorf("the line at the next prompt, as text: %q", out)
	}
}
