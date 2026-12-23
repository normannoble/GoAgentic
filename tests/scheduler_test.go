package tests

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The scheduler's scripts run against a throwaway workspace, with fake
// goagentic, crontab and launchctl commands first on PATH, so no timer is
// installed and no session is started.

type schedulerEnv struct {
	t         *testing.T
	workspace string
	bin       string // fake commands
	home      string
	calls     string // log of every fake command call
}

func newSchedulerEnv(t *testing.T) *schedulerEnv {
	t.Helper()
	for _, tool := range []string{"bash", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not available")
		}
	}
	e := &schedulerEnv{t: t, workspace: t.TempDir(), bin: t.TempDir(), home: t.TempDir()}
	e.calls = filepath.Join(e.bin, "calls.log")
	scheduler := filepath.Join(e.workspace, "agents", "scheduler")
	if err := os.MkdirAll(filepath.Join(scheduler, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(repositoryRoot(t), "template", "agents", "scheduler")
	for _, name := range []string{"tick.sh", "gate.py", "setup.sh", "install-launchd.sh", "prompt.md", "policies.md"} {
		data, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0o644)
		if strings.HasSuffix(name, ".sh") {
			mode = 0o755
		}
		if err := os.WriteFile(filepath.Join(scheduler, name), data, mode); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e *schedulerEnv) write(rel, content string) {
	e.t.Helper()
	path := filepath.Join(e.workspace, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

func (e *schedulerEnv) read(rel string) string {
	e.t.Helper()
	data, _ := os.ReadFile(filepath.Join(e.workspace, rel))
	return string(data)
}

// fake installs an executable named name in the fake bin.
func (e *schedulerEnv) fake(name, script string) {
	e.t.Helper()
	if err := os.WriteFile(filepath.Join(e.bin, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		e.t.Fatal(err)
	}
}

func (e *schedulerEnv) run(script string, args ...string) (string, error) {
	cmd := exec.Command("bash", append([]string{filepath.Join(e.workspace, "agents", "scheduler", script)}, args...)...)
	cmd.Dir = e.workspace
	cmd.Env = []string{"HOME=" + e.home, "PATH=" + e.bin + ":/usr/bin:/bin", "TZ=UTC", "LC_ALL=C"}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (e *schedulerEnv) gate(args ...string) string {
	e.t.Helper()
	cmd := exec.Command("python3", append([]string{filepath.Join(e.workspace, "agents", "scheduler", "gate.py"), filepath.Join(e.workspace, "agents", "scheduled-tasks.md")}, args...)...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "TZ=UTC"}
	out, err := cmd.Output()
	if err != nil {
		e.t.Fatalf("gate %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

func (e *schedulerEnv) cronLog() string {
	return e.read("agents/scheduler/logs/cron.log")
}

type regTask struct {
	id, agent, exec, ceiling, schedule, last string
}

func register(tasks ...regTask) string {
	var b strings.Builder
	b.WriteString("---\ntitle: Scheduled Tasks\n---\n\n# Scheduled Tasks\n\n## Tasks\n")
	for _, k := range tasks {
		last := k.last
		if last == "" {
			last = "never"
		}
		fmt.Fprintf(&b, "\n### %s\n- **Schedule:** `%s`\n- **Agent:** %s\n- **Execution:** %s\n- **Autonomy ceiling:** %s\n- **Task:** Brief | me on the day.\n- **Enabled:** true\n- **Last run:** %s\n- **Created:** 2026-12-01\n", k.id, k.schedule, k.agent, k.exec, k.ceiling, last)
	}
	return b.String()
}

// minutesAgo is a cron schedule for a time n minutes before now, every day;
// the test skips when that falls on the previous day.
func minutesAgo(t *testing.T, n int) string {
	t.Helper()
	now := time.Now().UTC()
	if now.Hour()*60+now.Minute() < n {
		t.Skip("too close to midnight UTC for a same-day schedule")
	}
	at := now.Add(-time.Duration(n) * time.Minute)
	return fmt.Sprintf("%d %d * * *", at.Minute(), at.Hour())
}

func TestGateKeepsSessionTasksApartFromHeadlessOnes(t *testing.T) {
	e := newSchedulerEnv(t)
	due := minutesAgo(t, 5)
	e.write("agents/scheduled-tasks.md", register(
		regTask{id: "iris-day", agent: "Iris", exec: "session", ceiling: "L3", schedule: due},
		regTask{id: "digest", agent: "Cora", exec: "direct", ceiling: "L4", schedule: due},
		regTask{id: "too-late", agent: "Otto", exec: "session", ceiling: "L3", schedule: minutesAgo(t, 200)},
		regTask{id: "read-only", agent: "Pip", exec: "session", ceiling: "L2", schedule: due},
		regTask{id: "later", agent: "Nova", exec: "session", ceiling: "L3", schedule: "59 23 * * *"},
	))
	if got := e.gate(); got != "digest" {
		t.Errorf("headless due = %q, want only digest", got)
	}
	// The task text keeps its | and tabs and newlines never reach the line format.
	if got, want := e.gate("--sessions"), "iris-day|Iris|L3|Brief | me on the day."; got != want {
		t.Errorf("sessions due = %q, want %q", got, want)
	}
}

func TestGateRunsAWeekdayTaskEveryWeekday(t *testing.T) {
	e := newSchedulerEnv(t)
	now := time.Now().UTC()
	if now.Weekday() == time.Monday {
		t.Skip("needs an earlier day in the same ISO week")
	}
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02T15:04+00:00")
	e.write("agents/scheduled-tasks.md", register(
		regTask{id: "daily-ish", agent: "Iris", exec: "session", ceiling: "L3", schedule: strings.Replace(minutesAgo(t, 5), "* * *", "* * 0-6", 1), last: yesterday},
		regTask{id: "weekly", agent: "Iris", exec: "direct", ceiling: "L4", schedule: strings.Replace(minutesAgo(t, 5), "* * *", "* * "+fmt.Sprint(int(now.Weekday())), 1), last: yesterday},
	))
	if got := e.gate("--sessions"); !strings.HasPrefix(got, "daily-ish|") {
		t.Errorf("a task on every day of the week ran yesterday and must run today, due = %q", got)
	}
	if got := e.gate(); got != "" {
		t.Errorf("a task on one weekday still runs once a week, and it ran this week: due = %q", got)
	}
}

func TestGateStampsOnlyTheNamedTask(t *testing.T) {
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register(
		regTask{id: "a", agent: "Iris", exec: "session", ceiling: "L3", schedule: "0 7 * * *"},
		regTask{id: "ab", agent: "Cora", exec: "session", ceiling: "L3", schedule: "45 8 * * *"},
	))
	e.gate("--stamp", "a")
	got := e.read("agents/scheduled-tasks.md")
	blocks := strings.Split(got, "### ")
	if !strings.Contains(blocks[1], "- **Last run:** 20") || strings.Contains(blocks[1], "never") {
		t.Errorf("task a not stamped:\n%s", blocks[1])
	}
	if !strings.Contains(blocks[2], "- **Last run:** never") {
		t.Errorf("task ab must be untouched:\n%s", blocks[2])
	}
	// The stamp reads back as a time, so the task is no longer due today.
	e.write("agents/scheduled-tasks.md", strings.Replace(got, "0 7 * * *", minutesAgo(t, 5), 1))
	e.gate("--stamp", "a")
	for _, line := range strings.Split(e.gate("--sessions"), "\n") {
		if strings.HasPrefix(line, "a|") {
			t.Errorf("a stamped task came due again: %q", line)
		}
	}
}

func fakeGoagentic(e *schedulerEnv, exit int, say string) {
	e.fake("goagentic", fmt.Sprintf("echo \"$@\" >> %q\necho %q\nexit %d\n", e.calls, say, exit))
}

func TestTickStartsASessionAndStampsIt(t *testing.T) {
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register(
		regTask{id: "iris-day", agent: "Iris", exec: "session", ceiling: "L3", schedule: minutesAgo(t, 5)},
	))
	fakeGoagentic(e, 0, "Iris started in T3 Code")

	if out, err := e.run("tick.sh", "--dry-run"); err != nil || strings.TrimSpace(out) != "session due: iris-day (Iris)" {
		t.Fatalf("dry run = %q, %v", out, err)
	}
	if _, err := os.Stat(e.calls); err == nil {
		t.Fatal("a dry run must not start anything")
	}

	if out, err := e.run("tick.sh"); err != nil {
		t.Fatalf("tick: %v\n%s", err, out)
	}
	calls, _ := os.ReadFile(e.calls)
	want := "session Iris Brief | me on the day. (Autonomy ceiling until the principal speaks: L3.) --root " + e.workspace + "\n"
	if string(calls) != want {
		t.Errorf("goagentic calls:\n got %q\nwant %q", calls, want)
	}
	if log := e.cronLog(); !strings.Contains(log, "session: iris-day (Iris): Iris started in T3 Code") {
		t.Errorf("log lacks the start:\n%s", log)
	}
	if reg := e.read("agents/scheduled-tasks.md"); strings.Contains(reg, "never") {
		t.Errorf("Last run was not stamped:\n%s", reg)
	}

	// The next tick finds nothing due, and starts nothing.
	if _, err := e.run("tick.sh"); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(e.calls); string(again) != want {
		t.Errorf("a stamped task started again:\n%s", again)
	}
	if log := e.cronLog(); !strings.Contains(log, "gate: no tasks due") {
		t.Errorf("log:\n%s", log)
	}
}

func TestTickRetriesAFailedStart(t *testing.T) {
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register(
		regTask{id: "iris-day", agent: "Iris", exec: "session", ceiling: "L3", schedule: minutesAgo(t, 5)},
	))
	fakeGoagentic(e, 1, "Error: neither Herdr nor T3 Code answered")
	if out, err := e.run("tick.sh"); err != nil {
		t.Fatalf("a failed start must not fail the tick: %v\n%s", err, out)
	}
	if log := e.cronLog(); !strings.Contains(log, "session: iris-day (Iris) failed: Error: neither Herdr nor T3 Code answered") {
		t.Errorf("log lacks the failure:\n%s", log)
	}
	if reg := e.read("agents/scheduled-tasks.md"); !strings.Contains(reg, "- **Last run:** never") {
		t.Errorf("a failed start must leave Last run alone, so the next tick retries:\n%s", reg)
	}
}

func TestTickWithoutTheCLILogsIt(t *testing.T) {
	for _, dir := range []string{"/usr/local/bin", "/opt/homebrew/bin"} {
		if _, err := os.Stat(filepath.Join(dir, "goagentic")); err == nil {
			t.Skip("goagentic is installed in " + dir + ", where tick.sh looks")
		}
	}
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register(
		regTask{id: "iris-day", agent: "Iris", exec: "session", ceiling: "L3", schedule: minutesAgo(t, 5)},
	))
	if _, err := e.run("tick.sh"); err != nil {
		t.Fatal(err)
	}
	if log := e.cronLog(); !strings.Contains(log, "goagentic CLI was not found") {
		t.Errorf("log:\n%s", log)
	}
}

func TestTickFlushesHeldMessagesOnlyWhenThereAreSome(t *testing.T) {
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register())
	fakeGoagentic(e, 0, "")
	if _, err := e.run("tick.sh"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(e.calls); err == nil {
		t.Fatal("an idle tick with nothing held must not start goagentic")
	}
	e.write("agents/iris/memory/scheduled/inbox.md", "# Scheduled-run inbox — Iris\n\n## 2026-12-23 08:50 — message from Cora (goagentic send, held: busy) — UNPROCESSED\n\n> hi\n")
	if _, err := e.run("tick.sh"); err != nil {
		t.Fatal(err)
	}
	if calls, _ := os.ReadFile(e.calls); string(calls) != "send --flush --root "+e.workspace+"\n" {
		t.Errorf("goagentic calls = %q", calls)
	}
}

func TestTickSkipsWhileAnotherTickRuns(t *testing.T) {
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register(
		regTask{id: "iris-day", agent: "Iris", exec: "session", ceiling: "L3", schedule: minutesAgo(t, 5)},
	))
	fakeGoagentic(e, 0, "ok")
	lock := filepath.Join(e.workspace, "agents", "scheduler", "logs", ".tick.lock")
	if err := os.MkdirAll(lock, 0o755); err != nil {
		t.Fatal(err)
	}
	holder := exec.Command("sleep", "30")
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Process.Kill(); _, _ = holder.Process.Wait() }()
	if err := os.WriteFile(filepath.Join(lock, "pid"), []byte(fmt.Sprint(holder.Process.Pid)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.run("tick.sh"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(e.calls); err == nil {
		t.Error("a tick ran while another still held the lock")
	}
	if !strings.Contains(e.cronLog(), "previous tick still running") {
		t.Errorf("log:\n%s", e.cronLog())
	}

	// A lock left by a tick that died is cleared.
	_ = holder.Process.Kill()
	_, _ = holder.Process.Wait()
	if _, err := e.run("tick.sh"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(e.calls); err != nil {
		t.Errorf("a stale lock blocked the tick: %v\n%s", err, e.cronLog())
	}
	if _, err := os.Stat(lock); err == nil {
		t.Error("the tick left its lock behind")
	}
}

// fakeCrontab keeps the crontab in a file, as crontab -l and crontab - do.
func fakeCrontab(e *schedulerEnv) string {
	store := filepath.Join(e.bin, "crontab.txt")
	e.fake("crontab", fmt.Sprintf(`if [ "$1" = "-l" ]; then [ -f %[1]q ] && cat %[1]q || { echo "no crontab" >&2; exit 1; }; else cat > %[1]q; fi
`, store))
	return store
}

func TestSetupInstallsCronAtTheChosenCadence(t *testing.T) {
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register())
	store := fakeCrontab(e)
	entries := func() []string {
		data, _ := os.ReadFile(store)
		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}

	if out, err := e.run("setup.sh"); err != nil {
		t.Fatalf("setup: %v\n%s", err, out)
	}
	if got := entries(); len(got) != 1 || !strings.HasPrefix(got[0], "7 * * * * ") {
		t.Errorf("default is hourly at :07, got %q", got)
	}
	// Run again without --every: left alone.
	if out, _ := e.run("setup.sh"); !strings.Contains(out, "Already installed") {
		t.Errorf("rerun: %s", out)
	}
	// A new cadence replaces the entry rather than adding one.
	if out, err := e.run("setup.sh", "--every", "15"); err != nil || !strings.Contains(out, "every 15 minutes") {
		t.Fatalf("--every 15: %v\n%s", err, out)
	}
	if got := entries(); len(got) != 1 || !strings.HasPrefix(got[0], "*/15 * * * * ") {
		t.Errorf("want one */15 entry, got %q", got)
	}
	if out, err := e.run("setup.sh", "--every", "7"); err == nil || !strings.Contains(out, "--every takes") {
		t.Errorf("--every 7 must be refused: %v\n%s", err, out)
	}
	if got := entries(); len(got) != 1 {
		t.Errorf("a refused cadence changed the crontab: %q", got)
	}
}

func TestLaunchdInstallerWritesTheCadence(t *testing.T) {
	e := newSchedulerEnv(t)
	e.write("agents/scheduled-tasks.md", register())
	e.fake("launchctl", "exit 0\n")
	plist := func() string {
		matches, _ := filepath.Glob(filepath.Join(e.home, "Library", "LaunchAgents", "*.plist"))
		if len(matches) != 1 {
			t.Fatalf("want one plist, got %v", matches)
		}
		data, _ := os.ReadFile(matches[0])
		return string(data)
	}
	if out, err := e.run("install-launchd.sh"); err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	if p := plist(); !strings.Contains(p, "<integer>7</integer>") || strings.Contains(p, "<array>\n        <dict>") {
		t.Errorf("default plist is one :07 slot:\n%s", p)
	}
	if out, err := e.run("install-launchd.sh", "--every", "15"); err != nil {
		t.Fatalf("--every 15: %v\n%s", err, out)
	}
	p := plist()
	for _, m := range []string{"0", "15", "30", "45"} {
		if !strings.Contains(p, "<key>Minute</key><integer>"+m+"</integer>") {
			t.Errorf("plist lacks minute %s:\n%s", m, p)
		}
	}
	if strings.Contains(p, "<integer>7</integer>") {
		t.Errorf("a 15 minute plist must not keep the :07 slot:\n%s", p)
	}
}
