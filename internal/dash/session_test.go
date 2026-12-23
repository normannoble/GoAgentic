package dash

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var sessionDay = time.Date(2026, 12, 23, 8, 45, 0, 0, time.Local)

func TestScheduledStartCommand(t *testing.T) {
	cases := map[string]string{
		"claude":   "/agents:start iris scheduled Brief me.",
		"codex":    "$agents-start iris scheduled Brief me.",
		"opencode": "/agents-start iris scheduled Brief me.",
	}
	for harness, want := range cases {
		if got := scheduledStart(harness, "iris", "Brief me."); got != want {
			t.Errorf("%s: %q, want %q", harness, got, want)
		}
	}
	if got := scheduledStart("claude", "iris", ""); got != "/agents:start iris scheduled" {
		t.Errorf("no task: %q", got)
	}
}

func TestLaunchPlanCarriesTheTask(t *testing.T) {
	ws := &Workspace{Root: "/ws"}
	_, steps := launchPlanTask(ws, &Agent{Name: "Iris"}, "w3", true, "Brief me.")
	if got := strings.Join(steps[0].Args, " "); got != "tab create --cwd /ws --label Iris --no-focus --workspace w3" {
		t.Errorf("tab = %s", got)
	}
	if got := strings.Join(steps[1].Args, " "); got != "agent start iris --kind claude --pane  -- /agents:start iris scheduled Brief me." {
		t.Errorf("start = %s", got)
	}
	// Without a task the plan is the dashboard's, unchanged.
	_, plain := launchPlan(ws, &Agent{Name: "Iris"}, "w3", true)
	if got := strings.Join(plain[1].Args, " "); got != "agent start iris --kind claude --pane  -- /agents:start iris" {
		t.Errorf("plain start = %s", got)
	}
}

func TestSessionTitle(t *testing.T) {
	if got := sessionTitle(&Agent{Name: "Iris"}, sessionDay); got != "Iris - 23-12" {
		t.Errorf("title = %q", got)
	}
}

// noHerdr makes Herdr unavailable, so the workspace runs in T3 Code.
func noHerdr(t *testing.T) {
	t.Helper()
	fake := filepath.Join(t.TempDir(), "herdr")
	write(t, fake, "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(fake, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERDR_BIN_PATH", fake)
}

func TestStartSessionInT3(t *testing.T) {
	noHerdr(t)
	log := fakeT3(t, "")
	ws, a := sendFixture(t)
	res, err := StartSession(ws, a, "Brief me\n on the  day.", sessionDay)
	if err != nil || !res.Started || res.Message != "Iris started in T3 Code" {
		t.Fatalf("start = %+v, %v", res, err)
	}
	want := "thread start --title Iris - 23-12 " + ws.Root + " /agents:start Iris scheduled Brief me on the day."
	if got := fakeArgs(t, log); got != want {
		t.Errorf("t3 calls:\n got %q\nwant %q", got, want)
	}
}

func TestStartSessionSkipsALiveAgent(t *testing.T) {
	noHerdr(t)
	for name, pane := range map[string]LivePane{
		"idle":    irisThread("idle"),
		"working": irisThread("working"),
		"herdr":   {Name: "iris", PaneID: "w1:p2", Label: "Iris - Chief", Status: "idle"},
	} {
		t.Run(name, func(t *testing.T) {
			log := fakeT3(t, "")
			ws, a := sendFixture(t, pane)
			res, err := StartSession(ws, a, "Brief me.", sessionDay)
			if err != nil || res.Started || !strings.Contains(res.Message, "already has a live session") {
				t.Fatalf("start = %+v, %v", res, err)
			}
			if _, err := os.Stat(log); err == nil {
				t.Errorf("a live agent must not be started again: %s", fakeArgs(t, log))
			}
		})
	}
}

func TestStartSessionIgnoresPeersAndStoppedPanes(t *testing.T) {
	noHerdr(t)
	log := fakeT3(t, "")
	stopped := LivePane{Name: "iris", PaneID: "w1:p2", Label: "Iris - Chief"}
	ws, a := sendFixture(t, LivePane{Name: "iris-peer", PaneID: "t3:p", Label: "Iris - Peer", Status: "working"}, stopped)
	ws.Panes[1].Running = false
	if res, err := StartSession(ws, a, "Brief me.", sessionDay); err != nil || !res.Started {
		t.Fatalf("a peer thread and a dead pane are not a live session: %+v, %v", res, err)
	}
	if !strings.Contains(fakeArgs(t, log), "thread start") {
		t.Error("t3 was not called")
	}
}

func TestStartSessionRefusesWhatItCannotCheckOrStart(t *testing.T) {
	noHerdr(t)
	fakeT3(t, "")
	ws, a := sendFixture(t)
	ws.Live = false
	if _, err := StartSession(ws, a, "x", sessionDay); err == nil || !strings.Contains(err.Error(), "cannot tell") {
		t.Errorf("unknown liveness must not start a second copy: %v", err)
	}
	ws.Live = true
	a.Harness = "codex"
	if _, err := StartSession(ws, a, "x", sessionDay); err == nil || !strings.Contains(err.Error(), "codex") {
		t.Errorf("a codex agent must not start in a Claude thread: %v", err)
	}
}

func TestStartSessionInHerdr(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "calls.log")
	fake := filepath.Join(dir, "herdr")
	write(t, fake, `#!/bin/sh
echo "$@" >> "`+logPath+`"
case "$1 $2" in
"pane list") echo '{"id":"x","result":{"panes":[]}}' ;;
"tab create") echo '{"id":"x","result":{"type":"tab_created","root_pane":{"pane_id":"w1:p9"},"tab":{"tab_id":"w1:t4"}}}' ;;
"agent start") echo '{"id":"x","result":{}}' ;;
esac
`)
	if err := os.Chmod(fake, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERDR_BIN_PATH", fake)
	t.Setenv("HERDR_WORKSPACE_ID", "w1")
	t.Setenv("T3CODE_CLI_PATH", "")
	saved := lookPath
	t.Cleanup(func() { lookPath = saved })
	lookPath = func(string) (string, error) { return "", exec.ErrNotFound }

	ws, a := sendFixture(t)
	res, err := StartSession(ws, a, "Brief me.", sessionDay)
	if err != nil || !res.Started || res.Message != "Started Iris (claude) in a new tab" {
		t.Fatalf("start = %+v, %v", res, err)
	}
	calls, _ := os.ReadFile(logPath)
	want := "pane list\ntab create --cwd " + ws.Root + " --label Iris --no-focus --workspace w1\n" +
		"agent start iris --kind claude --pane w1:p9 -- /agents:start iris scheduled Brief me.\n"
	if string(calls) != want {
		t.Errorf("calls:\n%s\nwant:\n%s", calls, want)
	}
}

// A scheduled day session in the Herdr app opens its tab with the scheduled
// start command, so the router sees the `scheduled` word and the task.
func TestHcStartArgsScheduled(t *testing.T) {
	ws := &Workspace{Root: "/ws"}
	a := &Agent{Name: "Cora", Title: "CRM"}
	args := strings.Join(hcStartArgs(ws, a, "spc1", "cora", "Morning run"), " ")
	if !strings.Contains(args, "/agents:start cora scheduled Morning run") {
		t.Fatalf("scheduled start missing: %s", args)
	}
	plain := strings.Join(hcStartArgs(ws, a, "spc1", "cora", ""), " ")
	if strings.Contains(plain, "scheduled") {
		t.Fatalf("plain start carries scheduled: %s", plain)
	}
}
