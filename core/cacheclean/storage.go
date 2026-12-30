package cacheclean

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/enowx/enowx/proto"
)

// What takes room that isn't offered to clean, only shown: the folders of each
// session in the host's enowX folder, and the databases and conversations the agents
// keep of their own. Neither is touched from here: an agent's database has to be
// locked by its program to be compacted, which fails the agent's own writes while it
// runs.

// topSessions is how many sessions the per-session view lists.
const topSessions = 15

// sessionFolders are the folders of the enowX folder that keep a file or folder per
// session, named by its ID (a file's extension left off).
var sessionFolders = []string{"agent-sessions", "agent-files", "history", "uploads"}

func sessionStorage(e Env) proto.CacheKind {
	sizes := map[string]int64{}
	for _, folder := range sessionFolders {
		for _, it := range entries(e, folder) {
			id := strings.TrimSuffix(it.Name, filepath.Ext(it.Name))
			sizes[id] += it.Bytes
		}
	}
	var items []proto.CacheItem
	for id, n := range sizes {
		it := proto.CacheItem{Path: "sessions/" + id, Name: id, Bytes: n}
		if e.SessionName != nil {
			if name := e.SessionName(id); name != "" {
				it.Name = name + " (" + id + ")"
			}
		}
		items = append(items, it)
	}
	slices.SortFunc(items, func(a, b proto.CacheItem) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.Path, b.Path))
	})
	if len(items) > topSessions {
		items = items[:topSessions]
	}
	return proto.CacheKind{ID: "session-storage", Name: "What each session keeps", Info: true, Items: items,
		About: "The largest sessions by what enowX keeps of each: its terminal's history, the agent's files and conversation copies, what was uploaded to it. Shown only: a session's own things go with the session (Close, in the session's menu), or by the kinds above."}
}

// agentStore is where an agent keeps its databases or conversations, under the home
// (or the data folder, under XDG_DATA_HOME).
type agentStore struct {
	agent string
	rel   string
	// dbs: each .db file there is an item (and its journals); else the folder is one.
	dbs bool
	// sqlite: the folder's *.sqlite files are items too.
	sqlite bool
	// data: under the XDG data folder, ~/.local/share, not the home.
	data bool
}

var agentStoreList = []agentStore{
	{agent: "OpenCode", rel: "opencode", dbs: true, data: true},
	{agent: "OpenCode 2", rel: "opencode2", dbs: true, data: true},
	{agent: "Kilo Code", rel: "kilo", dbs: true, data: true},
	{agent: "MiMo Code", rel: "mimocode", dbs: true, data: true},
	{agent: "Claude Code", rel: ".claude/projects"},
	{agent: "Codex", rel: ".codex/sessions"},
	{agent: "Codex", rel: ".codex", sqlite: true},
	{agent: "Kiro CLI", rel: ".kiro/sessions"},
}

func agentDatabases(e Env, st agentStore) []proto.CacheItem {
	home := e.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	base, shown := home, "~/"
	if st.data {
		if x := os.Getenv("XDG_DATA_HOME"); x != "" {
			base, shown = x, x+"/"
		} else {
			base, shown = filepath.Join(home, ".local", "share"), "~/.local/share/"
		}
	}
	dir := filepath.Join(base, filepath.FromSlash(st.rel))
	one := func(name, rel string, n int64, ext string) proto.CacheItem {
		return proto.CacheItem{Path: shown + st.rel + rel, Name: st.agent + ": " + name, Bytes: n, Note: ext}
	}
	if !st.dbs && !st.sqlite {
		if n := Size(dir); n > 0 {
			return []proto.CacheItem{one(filepath.Base(st.rel), "", n, "conversations")}
		}
		return nil
	}
	ext := ".db"
	if st.sqlite {
		ext = ".sqlite"
	}
	list, _ := os.ReadDir(dir)
	var out []proto.CacheItem
	for _, d := range list {
		if d.IsDir() || !strings.HasSuffix(d.Name(), ext) {
			continue
		}
		var n int64
		for _, suffix := range []string{"", "-wal", "-shm"} {
			if info, err := os.Stat(filepath.Join(dir, d.Name()+suffix)); err == nil {
				n += info.Size()
			}
		}
		if n > 0 {
			out = append(out, one(d.Name(), "/"+d.Name(), n, "database"))
		}
	}
	return out
}

func agentStores(e Env) proto.CacheKind {
	var items []proto.CacheItem
	for _, st := range agentStoreList {
		items = append(items, agentDatabases(e, st)...)
	}
	slices.SortFunc(items, func(a, b proto.CacheItem) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.Path, b.Path))
	})
	return proto.CacheKind{ID: "agent-stores", Name: "What agents keep of their own", Info: true, Items: items,
		About: "The databases and conversations the agents on this host keep outside enowX's folder. Shown only: enowX doesn't compact them, as that needs the agent's database to itself and fails the agent's own writes while it runs. Quit the agent first, then compact it with its own tools if it has grown."}
}
