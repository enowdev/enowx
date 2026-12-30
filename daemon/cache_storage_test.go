package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/enowx/enowx/proto"
)

// The cache view lists each session's storage by the session's name, and an agent's
// own databases, as information.
func TestCacheShowsWhatSessionsKeep(t *testing.T) {
	if cache, err := os.UserCacheDir(); err == nil {
		t.Setenv("XDG_CACHE_HOME", cache) // the terminal's library, downloaded once
	}
	t.Setenv("HOME", t.TempDir()) // no agent's folders of the user's to walk
	srv := startServer(t)
	c := connect(t, srv, nil)
	info, err := c.CreateSession(proto.SessionCreateParams{Agent: "shell", Name: "webapp-dashboard", Dir: t.TempDir(), Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srv.dataDir, "uploads", info.ID+".png"), []byte("x"), 0o600); err != nil {
		os.MkdirAll(filepath.Join(srv.dataDir, "uploads"), 0o700)
		if err := os.WriteFile(filepath.Join(srv.dataDir, "uploads", info.ID+".png"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var report proto.CacheReport
	if err := c.Call(proto.MethodCacheList, proto.CacheListParams{}, &report); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, k := range report.Kinds {
		if k.ID == "session-storage" {
			if !k.Info {
				t.Error("offered to clean")
			}
			for _, it := range k.Items {
				found = found || strings.Contains(it.Name, "webapp-dashboard ("+info.ID+")")
			}
		}
	}
	if !found {
		t.Errorf("not listed: %+v", report.Kinds)
	}
}
