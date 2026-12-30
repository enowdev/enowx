package daemon

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/enowx/enowx/proto"
)

// A canvas another host's sync brings reaches the apps as the notes do, the list and
// the canvas itself, without the app restarting (#70); the teams' sync isn't asked to
// run for it, as it isn't the user's edit.
func TestSyncedCanvasesReachTheApps(t *testing.T) {
	srv := startServer(t)
	var mu sync.Mutex
	var lists [][]proto.CanvasInfo
	var changes []proto.CanvasChange
	connect(t, srv, func(ev proto.Event) {
		mu.Lock()
		defer mu.Unlock()
		switch ev.Name {
		case proto.EventCanvasesChanged:
			var list []proto.CanvasInfo
			if json.Unmarshal(ev.Data, &list) == nil {
				lists = append(lists, list)
			}
		case proto.EventCanvasChanged:
			var ch proto.CanvasChange
			if json.Unmarshal(ev.Data, &ch) == nil {
				changes = append(changes, ch)
			}
		}
	})

	// Its files are there, as the sync wrote them.
	st, _ := srv.canvasesIn("")
	cv, err := st.Create(proto.CanvasCreateParams{Title: "From the server", Frames: []proto.CanvasFrame{{Name: "Desktop", HTML: "<p>hi</p>"}}})
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	lists, changes = nil, nil // what creating it sent
	mu.Unlock()

	srv.syncApplied([]string{"notes/a.md"}, "vps")
	srv.syncApplied([]string{"canvas/" + cv.ID + "/canvas.json", "canvas/" + cv.ID + "/assets/a.png"}, "vps")
	waitFor(t, "the list and the canvas", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(lists) > 0 && len(changes) > 0
	})
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(lists) != 1 || len(lists[0]) != 1 || lists[0][0].ID != cv.ID {
		t.Errorf("the list: %+v", lists)
	}
	if len(changes) != 1 || changes[0].Canvas.ID != cv.ID || changes[0].Op != proto.CanvasOpSynced {
		t.Errorf("the canvas: %+v", changes)
	}
}
