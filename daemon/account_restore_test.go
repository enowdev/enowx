package daemon

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/enowx/enowx/proto"
)

// A session of an account whose home can't be prepared comes back stopped, and isn't
// started as the default account (#37): its agent isn't run at all until the
// account can be prepared, and then it continues.
func TestSessionOfAnUnpreparedAccountStaysStopped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh and links")
	}
	if cache, err := os.UserCacheDir(); err == nil {
		t.Setenv("XDG_CACHE_HOME", cache) // the terminal's library, downloaded once
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	def := filepath.Join(home, ".codex")
	os.MkdirAll(def, 0o755)
	os.WriteFile(filepath.Join(def, "state_5.sqlite-wal"), []byte("wal"), 0o600)

	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "starts")
	// A line each start: its home, and no more (its arguments hold the guide, many lines).
	script := "#!/bin/sh\necho \"CODEX_HOME=$CODEX_HOME\" >> " + log + "\necho '› '\nwhile read -r line; do echo \"heard: $line\"; done\n"
	os.WriteFile(filepath.Join(bin, "codex"), []byte(script), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SHELL", "/bin/sh")

	dir, srv, c := restartServers(t)
	acc, err := srv.accounts.Add("codex", "Work")
	if err != nil {
		t.Fatal(err)
	}
	info, err := c.CreateSession(proto.SessionCreateParams{Agent: "codex", Account: acc.ID, Dir: t.TempDir(), Cols: 100, Rows: 30})
	if err != nil {
		t.Fatal(err)
	}
	starts := func() int { data, _ := os.ReadFile(log); return strings.Count(string(data), "CODEX_HOME=") }
	waitFor(t, "its first start", func() bool { return starts() == 1 })
	if data, _ := os.ReadFile(log); !strings.Contains(string(data), "CODEX_HOME="+srv.accounts.Home(acc.ID)) {
		t.Fatalf("started on %q", data)
	}
	srv.Close()

	legacy := filepath.Join(srv.accounts.Home(acc.ID), "state_5.sqlite-wal")
	if err := os.Symlink(filepath.Join(def, "state_5.sqlite-wal"), legacy); err != nil {
		t.Skip(err)
	}
	again, err := NewServer(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(again.Close)
	sess, err := again.sessions.Get(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !sess.Info().Exited {
		t.Error("it was started")
	}
	if data, _ := os.ReadFile(log); starts() != 1 {
		t.Errorf("its agent ran again, as the default account: %q", data)
	}
	if err := os.Remove(legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := connect(t, again, nil).ContinueSession(info.ID); err != nil {
		t.Fatalf("continued after the link was taken away: %v", err)
	}
	waitFor(t, "its start on the account", func() bool {
		data, _ := os.ReadFile(log)
		return starts() == 2 && strings.Contains(string(data), "CODEX_HOME="+again.accounts.Home(acc.ID))
	})
}
