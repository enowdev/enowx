package agent

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/enowx/enowx/proto"
)

// Kiro's screens, taken from Kiro CLI 2.33.1 and its --v3 at 120×40: its composer
// is empty with its placeholder alone, and not with a draft, at work or asking.
func TestKiroComposer(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("testdata", "kiro", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, name := range []string{"v2-idle.txt", "v3-idle.txt"} {
		if !PromptEmpty(read(name)) {
			t.Errorf("%s: not taken for empty", name)
		}
	}
	for _, name := range []string{"v2-draft.txt", "v3-draft.txt", "v2-working.txt", "v2-ask.txt", "v3-trust.txt"} {
		if PromptEmpty(read(name)) {
			t.Errorf("%s: taken for empty", name)
		}
	}
	if _, ok := PromptShown(read("v2-ask.txt")); !ok {
		t.Error("its permission prompt isn't read")
	}
	if moves, ok := TrustMoves(read("v3-trust.txt")); !ok || moves != 0 {
		t.Errorf("V3's trust question: %d %v", moves, ok)
	}
}

// GOA on Kiro runs enowX's profile, written in the user's Kiro home: its guide
// as its prompt, its tools for files and enowX's MCP server only, and its hooks
// handing each event to the daemon.
func TestKiroGOAProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	args := GOAArgs("kiro", "/opt/enowx/bin/enowx", "You are GOD of Agents, the guide")
	if !slices.Equal(args, []string{"--agent", KiroGOAProfile}) {
		t.Fatalf("args %q", args)
	}
	if GOANote("kiro", "the guide") != "" {
		t.Error("its first prompt points at a guide its profile has")
	}
	data, err := os.ReadFile(filepath.Join(home, ".kiro", "agents", KiroGOAProfile+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Prompt     string
		Tools      []string
		MCPServers map[string]struct {
			Command string
			Args    []string
			Env     map[string]string
		} `json:"mcpServers"`
		IncludeMcpJson bool `json:"includeMcpJson"`
		Hooks          map[string][]struct{ Command string }
	}
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile(strings.TrimPrefix(p.Prompt, "file://"))
	if err != nil || !strings.Contains(string(guide), "You are GOD of Agents") {
		t.Errorf("its prompt %q: %v", p.Prompt, err)
	}
	if !slices.Equal(p.Tools, []string{"read", "write", "@enowx"}) || p.IncludeMcpJson {
		t.Errorf("its tools %q, other servers %v", p.Tools, p.IncludeMcpJson)
	}
	if s := p.MCPServers["enowx"]; s.Command != "/opt/enowx/bin/enowx" || s.Env[proto.EnvGOA] != "1" || len(p.MCPServers) != 1 {
		t.Errorf("its MCP servers %+v", p.MCPServers)
	}
	if runtime.GOOS == "windows" {
		if len(p.Hooks) != 0 {
			t.Error("hooks on Windows")
		}
		return
	}
	log := filepath.Join(t.TempDir(), "log")
	bin := fakeBin(t, log)
	for _, event := range []string{"userPromptSubmit", "preToolUse", "stop"} {
		for _, h := range p.Hooks[event] {
			cmd := exec.Command("sh", "-c", h.Command)
			cmd.Env = append(os.Environ(), EnvBin+"="+bin)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v: %s", event, err, out)
			}
		}
	}
	got, _ := os.ReadFile(log)
	want := "hook --event prompt.start --state working --agent=kiro\nhook --event tool.before --agent=kiro\nhook --event turn.done --state done --agent=kiro\n"
	if string(got) != want {
		t.Fatalf("ran %q, want %q", got, want)
	}
}
