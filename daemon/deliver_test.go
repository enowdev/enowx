package daemon

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/enowx/enowx/proto"
)

// The Chat's messages go by key: a retry types nothing again, an agent that
// asks something as a paste settles gets no Enter, and nothing more goes in
// until what was left in its input box is dealt with.
func TestChatDeliveryTypesOnceAndHoldsBackEnter(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	fakeAgents(t, "claude")
	srv := startServer(t)
	c := connect(t, srv, nil)
	info, err := c.CreateSession(proto.SessionCreateParams{Agent: "claude", Dir: t.TempDir(), Cols: 100, Rows: 30})
	if err != nil {
		t.Fatal(err)
	}
	sess, err := srv.sessions.Get(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	heard := func(what string) int {
		text, _ := c.Screen(info.ID)
		return strings.Count(text, "heard: "+what)
	}
	settled := func() { time.Sleep(pasteSettle + 300*time.Millisecond) }

	// Once, however often it is asked.
	if res, err := c.Deliver(info.ID, "k1", "one", false); err != nil || !res.Keyed {
		t.Fatalf("delivered: %+v %v", res, err)
	}
	waitScreen(t, c, info.ID, "heard: one")
	if _, err := c.Deliver(info.ID, "k1", "one", false); err != nil {
		t.Fatalf("the retry: %v", err)
	}
	settled()
	if n := heard("one"); n != 1 {
		t.Fatalf("heard one %d times", n)
	}

	// Asked something as it settled, even answered by the Enter's time: not sent.
	// As the paste settles: once its text shows, which a slow host may take longer
	// to start than a fixed wait.
	go func() {
		for !strings.Contains(screenOf(t, srv, info.ID), "two") {
			time.Sleep(2 * time.Millisecond)
		}
		_ = srv.sessions.SetState(sess, proto.StateWaiting)
		time.Sleep(pasteSettle / 4)
		_ = srv.sessions.SetState(sess, proto.StateDone)
	}()
	if _, err := c.Deliver(info.ID, "k2", "two", false); err == nil || !strings.Contains(err.Error(), "asking") {
		t.Fatalf("delivered into a question: %v", err)
	}
	if _, err := c.Deliver(info.ID, "k2", "two", false); err == nil || !strings.Contains(err.Error(), "asking") {
		t.Fatalf("its retry: %v", err) // the same answer, nothing typed again
	}
	if _, err := c.Deliver(info.ID, "k3", "three", false); err == nil || !strings.Contains(err.Error(), errHeld.Error()) {
		t.Fatalf("delivered behind a held paste: %v", err)
	}
	settled()
	if heard("two") != 0 {
		t.Fatal("the held paste was sent")
	}

	// The user clears the input box (Ctrl+U): deliveries go again.
	if err := c.Input(info.ID, "\x15", false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Deliver(info.ID, "k4", "four", false); err != nil {
		t.Fatalf("after the box was cleared: %v", err)
	}
	waitScreen(t, c, info.ID, "heard: four")
	if heard("two") != 0 {
		t.Fatal("what was cleared went with it")
	}

	// Asking already: nothing typed, and a retry once answered goes.
	_ = srv.sessions.SetState(sess, proto.StateWaiting)
	if _, err := c.Deliver(info.ID, "k5", "five", false); err == nil || errors.Is(err, errHeld) {
		t.Fatalf("delivered while asking: %v", err)
	}
	_ = srv.sessions.SetState(sess, proto.StateDone)
	if _, err := c.Deliver(info.ID, "k5", "five", false); err != nil {
		t.Fatalf("the retry once answered: %v", err)
	}
	waitScreen(t, c, info.ID, "heard: five")
}
