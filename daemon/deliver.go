package daemon

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/enowx/enowx/core/session"
	"github.com/enowx/enowx/proto"
)

// The Chat's messages are deliveries (SessionInputParams.Key): a lost answer
// makes its Retry ask again with the same key, which must not paste twice, and
// an agent that starts asking something while a paste settles must not have
// Enter pressed into its question. What is checked around the paste is
// best-effort: the screen can still change between the check and the Enter.

// deliveriesKept is how many keys a session's program keeps, the latest.
const deliveriesKept = 64

// errHeld refuses a delivery while an earlier one's text may still sit unsent
// in the agent's input box: an Enter would send both.
var errHeld = errors.New("a message typed earlier wasn't sent and may still be in the agent's input box: send or clear it in the terminal, then send this again")

// deliveryLedger keeps each session program's deliveries. Its mutex guards
// its maps only: typing happens outside it.
type deliveryLedger struct {
	mu   sync.Mutex
	runs map[string]*deliveryRun // by session ID
}

// deliveryRun is the deliveries to one program of a session: a program
// started again (began drops the run) or another *session.Session gets a
// fresh one.
type deliveryRun struct {
	sess  *session.Session
	keys  map[string]*delivery
	order []string
	held  time.Time // when a paste was left unsent; zero for none
}

// delivery is one key's: done closes once err holds its result.
type delivery struct {
	done chan struct{}
	err  error
}

// claim finds key's delivery to sess, first when it is new and the caller
// types it. While a paste is held, a new key is refused.
func (l *deliveryLedger) claim(sess *session.Session, key string) (d *delivery, first bool, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.runs == nil {
		l.runs = map[string]*deliveryRun{}
	}
	run := l.runs[sess.ID()]
	if run == nil || run.sess != sess {
		run = &deliveryRun{sess: sess, keys: map[string]*delivery{}}
		l.runs[sess.ID()] = run
	}
	if d := run.keys[key]; d != nil {
		return d, false, nil
	}
	if !run.held.IsZero() {
		// Typing into the session since (the user in its terminal, a send)
		// dealt with what was left there.
		if !sess.Mark().Input.After(run.held) {
			return nil, false, errHeld
		}
		run.held = time.Time{}
	}
	d = &delivery{done: make(chan struct{})}
	run.keys[key] = d
	run.order = append(run.order, key)
	if len(run.order) > deliveriesKept {
		delete(run.keys, run.order[0])
		run.order = run.order[1:]
	}
	return d, true, nil
}

// forget drops key's delivery to sess, which typed nothing: asked again, it
// is tried again.
func (l *deliveryLedger) forget(sess *session.Session, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if run := l.runs[sess.ID()]; run != nil && run.sess == sess {
		delete(run.keys, key)
	}
}

// hold marks sess's input box as holding a paste left unsent.
func (l *deliveryLedger) hold(sess *session.Session) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if run := l.runs[sess.ID()]; run != nil && run.sess == sess {
		run.held = time.Now()
	}
}

// drop forgets session id's deliveries, as its program is new.
func (l *deliveryLedger) drop(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.runs, id)
}

// deliver is input for a keyed p: typed once, its Enter held back when the
// agent asked something as it settled.
func (s *Server) deliver(sess *session.Session, p proto.SessionInputParams) error {
	d, first, err := s.deliveries.claim(sess, p.Key)
	if err != nil {
		return err
	}
	if !first {
		<-d.done
		return d.err
	}
	typed := false
	typed, d.err = s.deliverOnce(sess, p)
	if !typed {
		s.deliveries.forget(sess, p.Key)
	}
	close(d.done)
	return d.err
}

// deliverOnce types p into sess and presses Enter, saying whether it typed
// anything.
func (s *Server) deliverOnce(sess *session.Session, p proto.SessionInputParams) (typed bool, err error) {
	before := sess.Mark()
	if before.State == proto.StateWaiting {
		return false, fmt.Errorf("session %s is asking something: answer it in the terminal, then send this again", p.ID)
	}
	text := p.Text
	if p.Paste {
		text = pasteStart + text + pasteEnd
	}
	s.sessions.Input(sess, []byte(text))
	if text != "" {
		time.Sleep(pasteSettle)
	}
	after := sess.Mark()
	switch {
	case s.agentGone(p.ID) || sess.Info().Exited:
		s.deliveries.hold(sess)
		return true, fmt.Errorf("session %s: its agent ended as this was typed, so it wasn't sent", p.ID)
	case after.Asks != before.Asks || after.State == proto.StateWaiting:
		s.deliveries.hold(sess)
		return true, fmt.Errorf("session %s started asking something as this was typed, so it wasn't sent: it is in the agent's input box, to send or clear in the terminal", p.ID)
	}
	s.sessions.Input(sess, []byte("\r"))
	return true, nil
}
