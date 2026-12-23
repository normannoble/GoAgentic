package dash

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Messages to a live agent session (`goagentic send`). A message goes to the
// agent's live Herdr pane or T3 thread when that session is idle. When it is
// busy, or the agent has no live session, the message is held in the agent's
// scheduled-run inbox as an UNPROCESSED entry, so it is never lost and the
// agent's next session drains it (startup step 16). A flush, run from a timer
// or by the next send, delivers one pointer message to the session once it
// goes idle, listing what waited; the full text stays in the inbox.
//
// The session is found by name on every call, from the live pane or thread
// list; no id is ever remembered.

// msgTime is the inbox heading's time format.
const msgTime = "2006-01-02 15:04"

// heldHeadRe matches a held message's heading:
// "## 2026-12-23 08:50 — message from Cora (goagentic send, held: busy) — UNPROCESSED".
// Delivering rewrites "held…" to "delivered …", so a message is announced once.
var heldHeadRe = regexp.MustCompile(`^(#{2,3}\s+)(\d{4}-\d{2}-\d{2} \d{2}:\d{2}) — message from (.+?) \(goagentic send, held(?:: [^)]*)?\) — UNPROCESSED\s*$`)

// maxMessage bounds one message; anything longer belongs in a request file
// (reference/peer.md).
const maxMessage = 8000

// SendOutcome is what Send did with a message.
type SendOutcome struct {
	// Sent: delivered to the live session Where. Otherwise held, for Reason.
	Sent   bool
	Where  string
	Reason string
}

// Delivery is one flush: Count held messages announced to Agent's session.
type Delivery struct {
	Agent string
	Count int
	Where string
}

type heldMessage struct {
	At, From, First string
}

// Send delivers text to a's live session if it is idle, else holds it in a's
// inbox. from names the sender ("" when unknown). Held messages that can go
// now are flushed first, so messages arrive in order.
func Send(ws *Workspace, a *Agent, from, text string, now time.Time) (SendOutcome, error) {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r", ""))
	if text == "" {
		return SendOutcome{}, errors.New("the message is empty")
	}
	if len(text) > maxMessage {
		return SendOutcome{}, fmt.Errorf("the message is over %d characters: write a request file instead (/agents:ask)", maxMessage)
	}
	unlock, err := lockSend(ws.Root)
	if err != nil {
		return SendOutcome{}, err
	}
	defer unlock()
	if !ws.Live {
		return SendOutcome{}, errors.New("cannot tell whether " + a.Name + " is live: neither Herdr nor T3 Code answered")
	}
	// An agent just told about held messages is about to be busy with them,
	// and the snapshot does not know yet: this message waits behind them.
	woken := false
	for _, d := range flushHeld(ws, now) {
		woken = woken || strings.EqualFold(d.Agent, a.Name)
	}

	p := liveSession(ws, a)
	reason := ""
	switch {
	case p == nil:
		reason = "no live session"
	case paneBusy(p) || woken:
		reason = "busy"
	case len(heldIn(a)) > 0:
		reason = "earlier messages are still waiting"
	default:
		err := livePrompt(p.PaneID, liveMessage(from, text, now))
		if err == nil {
			return SendOutcome{Sent: true, Where: sessionWhere(p)}, nil
		}
		reason = "send failed: " + firstLine(err.Error(), 80)
	}
	if err := holdMessage(a, from, text, reason, now); err != nil {
		return SendOutcome{}, err
	}
	return SendOutcome{Reason: reason}, nil
}

// Flush announces held messages to every agent whose session is idle now.
func Flush(ws *Workspace, now time.Time) ([]Delivery, error) {
	unlock, err := lockSend(ws.Root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if !ws.Live {
		return nil, errors.New("cannot tell who is live: neither Herdr nor T3 Code answered")
	}
	return flushHeld(ws, now), nil
}

func flushHeld(ws *Workspace, now time.Time) []Delivery {
	var done []Delivery
	for _, a := range ws.Agents {
		held := heldIn(a)
		if len(held) == 0 {
			continue
		}
		p := liveSession(ws, a)
		if p == nil || paneBusy(p) {
			continue
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%s reached you through goagentic send while you were busy or away. The full text is in your scheduled-run inbox, marked UNPROCESSED; drain it now:\n", plural(len(held), "message"))
		for _, m := range held {
			fmt.Fprintf(&b, "- %s %s: %s\n", m.At, m.From, m.First)
		}
		if err := livePrompt(p.PaneID, strings.TrimRight(b.String(), "\n")); err != nil {
			continue
		}
		markDelivered(a, now)
		done = append(done, Delivery{Agent: a.Name, Count: len(held), Where: sessionWhere(p)})
	}
	return done
}

// liveMessage is a message as the live session reads it. A sender is named
// by whoever calls send, so the line says only whose name the message
// carries (conventions § Agent-to-agent exchanges, Identity).
func liveMessage(from, text string, now time.Time) string {
	head := "[message via goagentic send, " + now.Format(msgTime) + "]"
	if from != "" {
		head = "[message from " + from + " via goagentic send, " + now.Format(msgTime) + "]"
	}
	return head + "\n" + text
}

// holdMessage appends the message to a's inbox as one UNPROCESSED entry,
// creating the inbox if the agent has none. Every body line is quoted, so a
// message can never start a heading of its own.
func holdMessage(a *Agent, from, text, reason string, now time.Time) error {
	if from == "" {
		from = "unknown sender"
	}
	reason = strings.NewReplacer(")", "", "\n", " ").Replace(reason)
	from = strings.NewReplacer("(", "", ")", "", "—", "-", "\n", " ").Replace(from)
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s — message from %s (goagentic send, held: %s) — UNPROCESSED\n\n", now.Format(msgTime), from, reason)
	for _, line := range strings.Split(text, "\n") {
		b.WriteString(strings.TrimRight("> "+line, " ") + "\n")
	}
	path := inboxPath(a)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	header := ""
	if !fileExists(path) {
		header = "# Scheduled-run inbox — " + a.Name + "\n"
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	// One write, so a tick or another send appending cannot interleave.
	_, err = f.WriteString(header + b.String())
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// heldIn lists the messages held in a's inbox that no session has been told
// about yet.
func heldIn(a *Agent) []heldMessage {
	data, err := os.ReadFile(inboxPath(a))
	if err != nil {
		return nil
	}
	return parseHeld(string(data))
}

func parseHeld(inbox string) []heldMessage {
	var out []heldMessage
	var cur *heldMessage
	for _, line := range strings.Split(inbox, "\n") {
		if strings.HasPrefix(line, "#") {
			cur = nil
			if m := heldHeadRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				out = append(out, heldMessage{At: m[2], From: m[3]})
				cur = &out[len(out)-1]
			}
			continue
		}
		if text, ok := strings.CutPrefix(line, ">"); ok && cur != nil && cur.First == "" {
			cur.First = firstLine(strings.TrimSpace(text), 140)
		}
	}
	return out
}

// markDelivered rewrites a's held headings as delivered. The entries stay
// UNPROCESSED: the agent still drains them, and this keeps a later flush
// from announcing them twice.
func markDelivered(a *Agent, now time.Time) {
	path := inboxPath(a)
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if m := heldHeadRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			lines[i] = fmt.Sprintf("%s%s — message from %s (goagentic send, delivered %s) — UNPROCESSED", m[1], m[2], m[3], now.Format(msgTime))
		}
	}
	tmp := path + ".tmp"
	if os.WriteFile(tmp, []byte(strings.Join(lines, "\n")), 0o644) == nil {
		_ = os.Rename(tmp, path)
	}
}

func firstLine(s string, n int) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	if r := []rune(line); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return line
}

// lockSend serialises sends and flushes on one workspace, so two timers or a
// timer and a send never announce the same message twice. The lock lives in
// the user's cache, not the workspace, so it never shows up as a change.
func lockSend(root string) (func(), error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "goagentic")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(filepath.Clean(root)))
	f, err := os.OpenFile(filepath.Join(dir, "send-"+hex.EncodeToString(sum[:6])+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}
