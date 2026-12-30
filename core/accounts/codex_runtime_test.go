package accounts

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A Codex account shares the default home's settings and conversations, and nothing
// of its runtime: its databases and their journals, sockets and whatever a later
// version keeps there are the account's own, whatever order they came in (#37).
func TestCodexAccountSharesOnlySettingsAndConversations(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a right on Windows")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	def := filepath.Join(home, ".codex")
	for _, d := range []string{"sessions", "skills", "archived_sessions", "shell_snapshots", "log"} {
		os.MkdirAll(filepath.Join(def, d), 0o755)
	}
	for _, f := range []string{"config.toml", "auth.json", "history.jsonl", "AGENTS.md", "state_5.sqlite", "state_5.sqlite-wal", "state_5.sqlite-shm",
		"logs_1.sqlite", "logs_1.sqlite-wal", "models_cache.json", "installation_id", "future-runtime.db", "app-server.sock"} {
		if err := os.WriteFile(filepath.Join(def, f), []byte(f), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	acc, err := s.Add("codex", "Work")
	if err != nil {
		t.Fatal(err)
	}
	// Prepared again, as each start does.
	for range 3 {
		env, err := s.Env("codex", acc.ID)
		if err != nil || len(env) != 1 || env[0] != "CODEX_HOME="+s.Home(acc.ID) {
			t.Fatalf("env %q: %v", env, err)
		}
	}
	got := map[string]bool{}
	entries, _ := os.ReadDir(s.Home(acc.ID))
	for _, e := range entries {
		got[e.Name()] = e.Type()&os.ModeSymlink != 0
	}
	for _, name := range []string{"config.toml", "history.jsonl", "AGENTS.md", "sessions", "skills", "archived_sessions"} {
		if !got[name] {
			t.Errorf("%s isn't shared: %v", name, got)
		}
	}
	for _, name := range []string{"auth.json", "state_5.sqlite", "state_5.sqlite-wal", "state_5.sqlite-shm", "logs_1.sqlite", "logs_1.sqlite-wal",
		"models_cache.json", "installation_id", "future-runtime.db", "app-server.sock", "shell_snapshots", "log"} {
		if _, there := got[name]; there {
			t.Errorf("%s reached the account: %v", name, got)
		}
	}
}

// An account home that carries links of an earlier version into the default's
// runtime is refused, named, and left as it is.
func TestCodexAccountWithRuntimeLinksIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a right on Windows")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	def := filepath.Join(home, ".codex")
	os.MkdirAll(def, 0o755)
	os.WriteFile(filepath.Join(def, "state_5.sqlite-wal"), []byte("wal"), 0o600)
	s, _ := Open(t.TempDir())
	acc, _ := s.Add("codex", "Work")
	os.MkdirAll(s.Home(acc.ID), 0o700)
	legacy := filepath.Join(s.Home(acc.ID), "state_5.sqlite-wal")
	if err := os.Symlink(filepath.Join(def, "state_5.sqlite-wal"), legacy); err != nil {
		t.Skip(err)
	}
	env, err := s.Env("codex", acc.ID)
	if err == nil || env != nil || !strings.Contains(err.Error(), "state_5.sqlite-wal") {
		t.Fatalf("env %q: %v", env, err)
	}
	if target, err := os.Readlink(legacy); err != nil || target != filepath.Join(def, "state_5.sqlite-wal") {
		t.Errorf("the link was changed: %q %v", target, err)
	}
	if data, _ := os.ReadFile(filepath.Join(def, "state_5.sqlite-wal")); string(data) != "wal" {
		t.Errorf("its target was changed: %q", data)
	}
	// Taken away, as the message says, it goes on.
	if err := os.Remove(legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Env("codex", acc.ID); err != nil {
		t.Fatalf("after removing it: %v", err)
	}
}

// Other agents' accounts share as they did: all but their own files.
func TestClaudeAccountSharesAsBefore(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a right on Windows")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	def := filepath.Join(home, ".claude")
	os.MkdirAll(def, 0o755)
	for _, f := range []string{"settings.json", ".credentials.json", "cache.bin"} {
		os.WriteFile(filepath.Join(def, f), []byte(f), 0o600)
	}
	s, _ := Open(t.TempDir())
	acc, _ := s.Add("claude", "Work")
	if _, err := s.Env("claude", acc.ID); err != nil {
		t.Fatal(err)
	}
	for name, linked := range map[string]bool{"settings.json": true, "cache.bin": true, ".credentials.json": false} {
		_, err := os.Lstat(filepath.Join(s.Home(acc.ID), name))
		if (err == nil) != linked {
			t.Errorf("%s: linked %v", name, err == nil)
		}
	}
}
