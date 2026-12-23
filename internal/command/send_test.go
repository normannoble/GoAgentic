package command

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sendWorkspace is a workspace with one agent, Iris, whose T3 threads are the
// given list, behind a fake t3 CLI that logs its calls. Herdr is down.
func sendWorkspace(t *testing.T, threads string) (root, t3Log string) {
	t.Helper()
	root = dashWorkspace(t)
	if err := os.MkdirAll(filepath.Join(root, "agents", "Iris"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "agents", "Iris", "context.md"), []byte("---\ntitle: Intel\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	t3Log = filepath.Join(bin, "t3.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >> " + t3Log + "\n[ \"$2\" = list ] && cat " + filepath.Join(bin, "threads.json") + "\nexit 0\n"
	for name, content := range map[string]string{"t3": script, "threads.json": threads, "herdr": "#!/bin/sh\nexit 1\n"} {
		mode := os.FileMode(0o755)
		if name == "threads.json" {
			mode = 0o644
		}
		if err := os.WriteFile(filepath.Join(bin, name), []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("T3CODE_CLI_PATH", filepath.Join(bin, "t3"))
	t.Setenv("HERDR_BIN_PATH", filepath.Join(bin, "herdr"))
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	return root, t3Log
}

func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Execute(context.Background(), args, bytes.NewBuffer(nil), &out, &errOut)
	return code, out.String(), errOut.String()
}

const idleIris = `[{"threadId":"abc","title":"Iris - 23-12","status":"completed","settled":false,"providerInstanceId":"claudeAgent"}]`
const busyIris = `[{"threadId":"abc","title":"Iris - 23-12","status":"running","settled":false,"providerInstanceId":"claudeAgent"}]`

func TestSendDeliversOrHolds(t *testing.T) {
	root, log := sendWorkspace(t, idleIris)
	code, out, errOut := runCLI("send", "--root", root, "--from", "Cora", "iris", "The gate passed.")
	if code != 0 || out != "Sent to Iris (Iris - 23-12)\n" {
		t.Fatalf("send = %d %q %q", code, out, errOut)
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "thread\nsend\nabc\n[message from Cora via goagentic send, ") || !strings.Contains(string(calls), "\nThe gate passed.\n") {
		t.Errorf("t3 calls:\n%s", calls)
	}

	root, _ = sendWorkspace(t, busyIris)
	code, out, errOut = runCLI("send", "--root", root, "Iris", "-")
	if code != 1 || !strings.Contains(errOut, "message is empty") {
		t.Errorf("empty stdin = %d %q %q", code, out, errOut)
	}
	var stdout, stderr bytes.Buffer
	if code = Execute(context.Background(), []string{"send", "--root", root, "--from", "Cora", "Iris", "-"}, strings.NewReader("from stdin\n"), &stdout, &stderr); code != 0 || stdout.String() != "Held for Iris (busy), in inbox\n" {
		t.Fatalf("busy send = %d %q %q", code, stdout.String(), stderr.String())
	}
	inbox, _ := os.ReadFile(filepath.Join(root, "agents", "Iris", "memory", "scheduled", "inbox.md"))
	if !strings.Contains(string(inbox), "message from Cora (goagentic send, held: busy) — UNPROCESSED\n\n> from stdin\n") {
		t.Errorf("inbox:\n%s", inbox)
	}
}

func TestSendFlushTellsTheIdleSession(t *testing.T) {
	root, log := sendWorkspace(t, busyIris)
	if code, _, errOut := runCLI("send", "--root", root, "--from", "Cora", "Iris", "later"); code != 0 {
		t.Fatal(errOut)
	}
	if code, out, _ := runCLI("send", "--flush", "--root", root); code != 0 || out != "" {
		t.Fatalf("flush while busy printed %q (exit %d)", out, code)
	}
	// The session went idle.
	if err := os.WriteFile(filepath.Join(filepath.Dir(log), "threads.json"), []byte(idleIris), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI("send", "--flush", "--root", root)
	if code != 0 || out != "Told Iris about 1 held message (Iris - 23-12)\n" {
		t.Fatalf("flush = %d %q %q", code, out, errOut)
	}
	if calls, _ := os.ReadFile(log); !strings.Contains(string(calls), "1 message reached you through goagentic send") {
		t.Errorf("t3 calls:\n%s", calls)
	}
}

func TestSendAndSessionCheckTheirArguments(t *testing.T) {
	root, _ := sendWorkspace(t, idleIris)
	for _, args := range [][]string{
		{"send", "--root", root, "Iris"},
		{"send", "--root", root, "Iris", "a", "b"},
		{"send", "--flush", "--root", root, "Iris"},
		{"session", "--root", root},
	} {
		if code, _, _ := runCLI(args...); code != 2 && code != 1 {
			t.Errorf("%v exited %d, want a usage error", args, code)
		}
	}
	if code, _, errOut := runCLI("send", "--root", root, "Nobody", "hi"); code != 1 || !strings.Contains(errOut, `no active agent "Nobody"`) {
		t.Errorf("unknown agent = %d %q", code, errOut)
	}
	if code, _, errOut := runCLI("session", "--root", root, "Nobody"); code != 1 || !strings.Contains(errOut, `no active agent "Nobody"`) {
		t.Errorf("unknown agent = %d %q", code, errOut)
	}
}

func TestSessionStartsOrSkips(t *testing.T) {
	root, log := sendWorkspace(t, `[]`)
	code, out, errOut := runCLI("session", "--root", root, "Iris", "Brief me", "on the day.")
	if code != 0 || out != "Iris started in T3 Code\n" {
		t.Fatalf("session = %d %q %q", code, out, errOut)
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "thread\nstart\n--title\nIris - ") || !strings.Contains(string(calls), "\n/agents:start Iris scheduled Brief me on the day.\n") {
		t.Errorf("t3 calls:\n%s", calls)
	}

	root, _ = sendWorkspace(t, idleIris)
	code, out, _ = runCLI("session", "--root", root, "Iris", "Brief me")
	if code != 0 || out != "Skipped: Iris already has a live session (Iris - 23-12)\n" {
		t.Errorf("a live agent = %d %q", code, out)
	}
}
