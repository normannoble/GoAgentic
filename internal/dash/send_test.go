package dash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var sendAt = time.Date(2026, 12, 23, 8, 50, 0, 0, time.Local)

// sendFixture is a workspace with one agent, Iris, and the given live panes.
func sendFixture(t *testing.T, panes ...LivePane) (*Workspace, *Agent) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // the send lock lives there
	root := t.TempDir()
	for i := range panes {
		panes[i].CWD, panes[i].Running = root, true
	}
	a := &Agent{Name: "Iris", Dir: filepath.Join(root, "agents", "iris")}
	return &Workspace{Root: root, Live: true, Panes: panes, Agents: []*Agent{a}}, a
}

func irisThread(status string) LivePane {
	return LivePane{Name: "iris", PaneID: "t3:abc", Label: "Iris - 23-12", Status: status}
}

func readInbox(t *testing.T, a *Agent) string {
	t.Helper()
	b, err := os.ReadFile(inboxPath(a))
	if err != nil {
		return ""
	}
	return string(b)
}

func TestSendDeliversToAnIdleSession(t *testing.T) {
	log := fakeT3(t, "")
	ws, a := sendFixture(t, irisThread("idle"))
	res, err := Send(ws, a, "Cora", "Fixed the gate.\nSee PR 12.", sendAt)
	if err != nil || !res.Sent || res.Where != "Iris - 23-12" {
		t.Fatalf("send = %+v, %v", res, err)
	}
	want := "thread send abc [message from Cora via goagentic send, 2026-12-23 08:50] Fixed the gate. See PR 12."
	if got := fakeArgs(t, log); got != want {
		t.Errorf("t3 calls:\n got %q\nwant %q", got, want)
	}
	if inbox := readInbox(t, a); inbox != "" {
		t.Errorf("a delivered message must not be held:\n%s", inbox)
	}
}

func TestSendWithoutSenderNamesNobody(t *testing.T) {
	log := fakeT3(t, "")
	ws, a := sendFixture(t, irisThread("idle"))
	if _, err := Send(ws, a, "", "hello", sendAt); err != nil {
		t.Fatal(err)
	}
	if got := fakeArgs(t, log); got != "thread send abc [message via goagentic send, 2026-12-23 08:50] hello" {
		t.Errorf("t3 calls: %q", got)
	}
}

func TestSendHoldsWhileBusyOrAbsent(t *testing.T) {
	for name, panes := range map[string][]LivePane{
		"busy":                  {irisThread("working")},
		"blocked":               {irisThread("blocked")},
		"unknown":               {irisThread("")},
		"no session":            nil,
		"peer is not a session": {{Name: "iris-peer", PaneID: "t3:p", Label: "Iris - Peer", Status: "idle"}},
		"stopped pane":          {{Name: "iris", PaneID: "w1:p2", Label: "Iris - Chief", Status: "idle"}},
	} {
		t.Run(name, func(t *testing.T) {
			log := fakeT3(t, "")
			ws, a := sendFixture(t, panes...)
			if name == "stopped pane" {
				ws.Panes[0].Running = false
			}
			res, err := Send(ws, a, "Cora", "# not a heading\nbody", sendAt)
			if err != nil || res.Sent || res.Reason == "" {
				t.Fatalf("send = %+v, %v", res, err)
			}
			if _, err := os.Stat(log); err == nil {
				t.Errorf("a held message must not call t3: %s", fakeArgs(t, log))
			}
			inbox := readInbox(t, a)
			for _, want := range []string{
				"# Scheduled-run inbox — Iris\n",
				"\n## 2026-12-23 08:50 — message from Cora (goagentic send, held: " + res.Reason + ") — UNPROCESSED\n",
				"\n> # not a heading\n> body\n",
			} {
				if !strings.Contains(inbox, want) {
					t.Errorf("inbox lacks %q:\n%s", want, inbox)
				}
			}
			if held := parseHeld(inbox); len(held) != 1 || held[0].From != "Cora" || held[0].First != "# not a heading" {
				t.Errorf("held = %+v", held)
			}
		})
	}
}

func TestSendRefusesEmptyAndHugeMessages(t *testing.T) {
	fakeT3(t, "")
	ws, a := sendFixture(t, irisThread("idle"))
	if _, err := Send(ws, a, "Cora", "  \n ", sendAt); err == nil {
		t.Error("an empty message was accepted")
	}
	if _, err := Send(ws, a, "Cora", strings.Repeat("x", maxMessage+1), sendAt); err == nil {
		t.Error("an oversized message was accepted")
	}
	ws.Live = false
	if _, err := Send(ws, a, "Cora", "hi", sendAt); err == nil || !strings.Contains(err.Error(), "cannot tell") {
		t.Errorf("with neither Herdr nor T3 answering, send must say so, not hold blindly: %v", err)
	}
}

func TestFlushTellsAnIdleSessionOnce(t *testing.T) {
	log := fakeT3(t, "")
	ws, a := sendFixture(t, irisThread("working"))
	for _, from := range []string{"Cora", "Otto"} {
		if _, err := Send(ws, a, from, "ping from "+from, sendAt); err != nil {
			t.Fatal(err)
		}
	}
	// Still busy: a flush changes nothing.
	if done, err := Flush(ws, sendAt); err != nil || len(done) != 0 {
		t.Fatalf("flush while busy = %+v, %v", done, err)
	}
	// The session goes idle: one message for both.
	ws.Panes[0].Status = "idle"
	done, err := Flush(ws, sendAt.Add(time.Minute))
	if err != nil || len(done) != 1 || done[0].Count != 2 || done[0].Agent != "Iris" {
		t.Fatalf("flush = %+v, %v", done, err)
	}
	got := fakeArgs(t, log)
	for _, want := range []string{"thread send abc 2 messages reached you", "in your scheduled-run inbox, marked UNPROCESSED", "- 2026-12-23 08:50 Cora: ping from Cora", "- 2026-12-23 08:50 Otto: ping from Otto"} {
		if !strings.Contains(got, want) {
			t.Errorf("flush message lacks %q:\n%s", want, got)
		}
	}
	inbox := readInbox(t, a)
	if strings.Contains(inbox, "goagentic send, held") || strings.Count(inbox, "goagentic send, delivered 2026-12-23 08:51") != 2 {
		t.Errorf("both entries should read delivered:\n%s", inbox)
	}
	if strings.Count(inbox, "— UNPROCESSED") != 2 {
		t.Errorf("delivered entries stay UNPROCESSED until the agent drains them:\n%s", inbox)
	}
	// Nothing is announced twice.
	if done, _ := Flush(ws, sendAt.Add(2*time.Minute)); len(done) != 0 {
		t.Errorf("second flush told %+v again", done)
	}
}

func TestFlushWaitsForASessionToExist(t *testing.T) {
	fakeT3(t, "")
	ws, a := sendFixture(t)
	if _, err := Send(ws, a, "Cora", "later", sendAt); err != nil {
		t.Fatal(err)
	}
	if done, _ := Flush(ws, sendAt); len(done) != 0 {
		t.Fatalf("flushed to nobody: %+v", done)
	}
	if held := heldIn(a); len(held) != 1 {
		t.Errorf("message lost: %+v", held)
	}
}

func TestADrainedMessageIsNotAnnounced(t *testing.T) {
	fakeT3(t, "")
	ws, a := sendFixture(t)
	if _, err := Send(ws, a, "Cora", "later", sendAt); err != nil {
		t.Fatal(err)
	}
	// The agent's next session drained it.
	inbox := strings.Replace(readInbox(t, a), "— UNPROCESSED", "— PROCESSED", 1)
	if err := os.WriteFile(inboxPath(a), []byte(inbox), 0o644); err != nil {
		t.Fatal(err)
	}
	ws.Panes = []LivePane{{Name: "iris", PaneID: "t3:abc", Label: "Iris - 23-12", Status: "idle", Running: true, CWD: ws.Root}}
	if done, _ := Flush(ws, sendAt); len(done) != 0 {
		t.Errorf("announced a message the agent already drained: %+v", done)
	}
}

func TestMessagesStayInOrder(t *testing.T) {
	log := fakeT3(t, "")
	ws, a := sendFixture(t, irisThread("working"))
	if _, err := Send(ws, a, "Cora", "first", sendAt); err != nil {
		t.Fatal(err)
	}
	// Idle now. The next send flushes "first" and must not overtake it.
	ws.Panes[0].Status = "idle"
	res, err := Send(ws, a, "Otto", "second", sendAt.Add(time.Minute))
	if err != nil || res.Sent {
		t.Fatalf("second message jumped the queue: %+v, %v", res, err)
	}
	got := fakeArgs(t, log)
	if strings.Count(got, "thread send") != 1 || !strings.Contains(got, "1 message reached you") {
		t.Errorf("want one pointer message for 'first', got %q", got)
	}
	if held := heldIn(a); len(held) != 1 || held[0].From != "Otto" {
		t.Errorf("'second' should be held behind it: %+v", held)
	}
}

func TestHeldHeadingsSurviveOddSenders(t *testing.T) {
	fakeT3(t, "")
	ws, a := sendFixture(t)
	if _, err := Send(ws, a, "Co(ra) — x", "hi", sendAt); err != nil {
		t.Fatal(err)
	}
	if held := heldIn(a); len(held) != 1 {
		t.Errorf("a sender with brackets or dashes broke the heading: %s", readInbox(t, a))
	}
}

func TestSendLeavesAnswersAndTicksAlone(t *testing.T) {
	ws, a := sendFixture(t)
	fakeT3(t, "")
	prior := "# Scheduled-run inbox — Iris\n\n## 2026-12-22 09:07 — watchdog — UNPROCESSED\n\nran.\n"
	if err := os.MkdirAll(filepath.Dir(inboxPath(a)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inboxPath(a), []byte(prior), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Send(ws, a, "Cora", "hi", sendAt); err != nil {
		t.Fatal(err)
	}
	if inbox := readInbox(t, a); !strings.HasPrefix(inbox, prior) || strings.Count(inbox, "# Scheduled-run inbox") != 1 {
		t.Errorf("existing inbox changed or re-headed:\n%s", inbox)
	}
	if held := parseHeld(prior); len(held) != 0 {
		t.Errorf("a tick entry parsed as held: %+v", held)
	}
}

func TestMessagesStayInOrderWhenAFlushFails(t *testing.T) {
	// t3 fails the first send and takes the rest.
	dir := t.TempDir()
	bin := filepath.Join(dir, "t3")
	write(t, bin, "#!/bin/sh\nif [ ! -f "+filepath.Join(dir, "failed")+" ]; then touch "+filepath.Join(dir, "failed")+"; echo down >&2; exit 1; fi\nexit 0\n")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("T3CODE_CLI_PATH", bin)
	ws, a := sendFixture(t, irisThread("working"))
	if _, err := Send(ws, a, "Cora", "first", sendAt); err != nil {
		t.Fatal(err)
	}
	ws.Panes[0].Status = "idle"
	res, err := Send(ws, a, "Otto", "second", sendAt.Add(time.Minute))
	if err != nil || res.Sent || res.Reason != "earlier messages are still waiting" {
		t.Fatalf("second message overtook the one that failed to flush: %+v, %v", res, err)
	}
	if held := heldIn(a); len(held) != 2 {
		t.Errorf("both should be held, got %+v", held)
	}
}
