package agent

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/enowx/enowx/proto"
)

// Kiro CLI as GOD of Agents runs an agent profile of enowX's, named with --agent:
// its tools for files and enowX's MCP server only, and hooks handing every tool
// call to the daemon first. The profile is global (~/.kiro/agents), which Kiro
// loads wherever it starts and without a workspace's trust, in CLI 2.x and V3
// alike; one named that isn't there ends Kiro with an error, so GOA never starts
// on its default agent instead. Its hooks are in the object form both read. All
// of it run on Kiro CLI 2.33.1 and its --v3.

// KiroGOAProfile is the name of the profile GOA runs on Kiro.
const KiroGOAProfile = "enowx-goa"

// IsKiro says agent id is Kiro CLI.
func IsKiro(id string) bool { return id == "kiro" }

// GOAHooks says agent id's GOA has hooks of its own beyond HookArgs: Kiro's are in
// its GOA profile, its sessions otherwise running without.
func GOAHooks(id string) bool { return IsKiro(id) && hooksSupported(id) }

// GOAHookContext says agent id's hook for event takes text back into its context,
// for lines waiting for GOA. Kiro reads a hook's output at a prompt only: at a tool's
// end and a turn's end only from 3.10 and V3, and a line given where it isn't read
// would be lost.
func GOAHookContext(id, event string) bool {
	if IsKiro(id) {
		return event == proto.HookPromptStart
	}
	return true
}

// GOAHookAsks says agent id's hook can have it ask the user about a call. Kiro's
// can only from 3.4 and V3, earlier ones taking the call as allowed.
func GOAHookAsks(id string) bool { return !IsKiro(id) }

// kiroSecrets are files Kiro's GOA doesn't read unasked in V3, whose rules allow
// reading anywhere else (its hook refuses them in every version).
var kiroSecrets = []string{"**/.env", "**/.env.*", "**/*.pem", "**/*.key", "**/id_rsa*", "**/id_ed25519*", "**/.netrc"}

// kiroGOAProfileJSON is the profile: guideFile as its prompt, enowX's MCP server at
// exe, its hooks when hooks.
func kiroGOAProfileJSON(exe, guideFile string, hooks bool) []byte {
	p := map[string]any{
		"name":        KiroGOAProfile,
		"description": "GOD of Agents in enowX, which writes this file each time GOA starts on Kiro: a change to it is lost.",
		"prompt":      "file://" + filepath.ToSlash(guideFile),
		// Tags both versions read: read and write are each a group of tools.
		"tools":        []string{"read", "write", "@enowx"},
		"allowedTools": []string{"read", "@enowx"}, // 2.x
		"permissions": map[string]any{"rules": []map[string]any{ // V3, which skips a profile with allowedTools alone
			{"capability": "fs_read", "match": []string{"**"}, "exclude": kiroSecrets, "effect": "allow"},
			{"capability": "mcp", "match": []string{"enowx/*"}, "effect": "allow"},
		}},
		"includeMcpJson": false,
		"mcpServers": map[string]any{"enowx": map[string]any{
			"command": exe, "args": []string{"mcp"}, "env": map[string]string{proto.EnvGOA: "1"},
		}},
	}
	if hooks {
		p["hooks"] = kiroHooks()
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	return b
}

// kiroHooks are the profile's hooks, each handing the daemon its event: a prompt
// sent and a tool's end mean working, a turn's end done.
func kiroHooks() map[string][]map[string]any {
	on := func(event, state string, seconds int) []map[string]any {
		return []map[string]any{{"command": eventCommand(event, state) + " --agent=kiro", "timeout_ms": seconds * 1000}}
	}
	return map[string][]map[string]any{
		"agentSpawn":       on(proto.HookSessionStart, "", waitTimeout),
		"userPromptSubmit": on(proto.HookPromptStart, proto.StateWorking, waitTimeout),
		"preToolUse":       on(proto.HookToolBefore, "", waitTimeout),
		"postToolUse":      on(proto.HookToolAfter, proto.StateWorking, waitTimeout),
		"stop":             on(proto.HookTurnDone, proto.StateDone, waitTimeout),
	}
}

// kiroGOAArgs writes GOA's profile in the user's Kiro home and names it. Written or
// not, it is named: one that couldn't be written is the last start's, enowX's too,
// and none at all ends Kiro with an error GOA's screen shows.
func kiroGOAArgs(exe, guideFile string) []string {
	_ = writeKiroGOAProfile(exe, guideFile)
	return []string{"--agent", KiroGOAProfile}
}

// KiroGOAProfilePath is where GOA's profile is, in the user's Kiro home.
func KiroGOAProfilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".kiro", "agents", KiroGOAProfile+".json"), nil
}

func writeKiroGOAProfile(exe, guideFile string) error {
	path, err := KiroGOAProfilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, kiroGOAProfileJSON(exe, guideFile, hooksSupported("kiro")), 0o644)
}
