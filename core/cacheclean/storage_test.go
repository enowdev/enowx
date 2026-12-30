package cacheclean

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/enowx/enowx/proto"
)

func kindOf(t *testing.T, e Env, id string) proto.CacheKind {
	t.Helper()
	for _, k := range List(e).Kinds {
		if k.ID == id {
			return k
		}
	}
	t.Fatalf("no kind %s", id)
	return proto.CacheKind{}
}

// What each session keeps is shown, the largest first and by name, and never cleaned:
// a clean asked for it takes nothing.
func TestSessionStorageIsShownNotCleaned(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "agent-sessions/aaa/chat.jsonl", strings.Repeat("x", 300), 0)
	write(t, dir, "agent-files/aaa/ENOWX.md", strings.Repeat("x", 50), 0)
	write(t, dir, "history/aaa.vt", strings.Repeat("x", 100), 0)
	write(t, dir, "history/bbb.vt", strings.Repeat("x", 200), 0)
	e := Env{Dir: dir, Now: time.Now(), SessionName: func(id string) string {
		if id == "aaa" {
			return "webapp"
		}
		return ""
	}}
	k := kindOf(t, e, "session-storage")
	if !k.Info || len(k.Items) != 2 || k.Items[0].Name != "webapp (aaa)" || k.Items[0].Bytes != 450 || k.Items[1].Name != "bbb" || k.Items[1].Bytes != 200 {
		t.Fatalf("%+v", k)
	}
	if k.Bytes != 0 {
		t.Errorf("it would free %d", k.Bytes)
	}
	var items []string
	for _, it := range k.Items {
		items = append(items, it.Path)
	}
	if res := Clean(e, proto.CacheCleanParams{Kinds: []string{"session-storage"}, Items: items}); res.Done != 0 || res.Freed != 0 {
		t.Errorf("cleaned: %+v", res)
	}
	for _, rel := range []string{"agent-sessions/aaa/chat.jsonl", "history/bbb.vt"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Errorf("%s: %v", rel, err)
		}
	}
	// Only the largest are listed.
	for i := range 20 {
		write(t, dir, "history/s"+string(rune('a'+i))+".vt", strings.Repeat("x", 1000+i), 0)
	}
	if n := len(kindOf(t, e, "session-storage").Items); n != topSessions {
		t.Errorf("%d listed", n)
	}
}

// The databases and conversations agents keep of their own are sized, journals with
// their database, and left alone.
func TestAgentStoresAreSizedAndKept(t *testing.T) {
	dir, home := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	write(t, home, ".local/share/opencode/opencode.db", strings.Repeat("x", 4000), 0)
	write(t, home, ".local/share/opencode/opencode.db-wal", strings.Repeat("x", 500), 0)
	write(t, home, ".local/share/opencode/auth.json", "secret", 0)
	write(t, home, ".claude/projects/p1/a.jsonl", strings.Repeat("x", 700), 0)
	write(t, home, ".codex/state_5.sqlite", strings.Repeat("x", 90), 0)
	write(t, home, ".codex/auth.json", "secret", 0)
	e := Env{Dir: dir, Now: time.Now(), Home: home}
	k := kindOf(t, e, "agent-stores")
	got := map[string]int64{}
	for _, it := range k.Items {
		got[it.Name] = it.Bytes
	}
	want := map[string]int64{"OpenCode: opencode.db": 4500, "Claude Code: projects": 700, "Codex: state_5.sqlite": 90}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for name, n := range want {
		if got[name] != n {
			t.Errorf("%s: %d, want %d (%v)", name, got[name], n, got)
		}
	}
	if k.Items[0].Name != "OpenCode: opencode.db" || !k.Info {
		t.Errorf("not the largest first, or not information: %+v", k.Items)
	}
	if res := Clean(e, proto.CacheCleanParams{Kinds: []string{"agent-stores"}}); res.Done != 0 {
		t.Errorf("cleaned: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(home, ".local/share/opencode/opencode.db")); err != nil {
		t.Error(err)
	}
}
