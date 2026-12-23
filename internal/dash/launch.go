package dash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ErrNoHerdr means opening an agent was asked for outside Herdr.
var ErrNoHerdr = errors.New("opening an agent needs Herdr")

// startCommand is the harness-specific way to start an agent (conventions
// § Invocation).
func startCommand(harness, name string) string {
	return frameworkCommand(harness, "start") + " " + name
}

// frameworkCommand is how a framework command (start, wrap, …) is typed in
// the harness.
func frameworkCommand(harness, cmd string) string {
	switch harness {
	case "codex":
		return "$agents-" + cmd
	case "opencode", "pi", "cursor":
		return "/agents-" + cmd
	default: // claude, gemini
		return "/agents:" + cmd
	}
}

// executable is the harness's CLI command, where it differs from its name.
func executable(harness string) string {
	if harness == "cursor" {
		return "cursor-agent"
	}
	return harness
}

// Harnesses are the CLIs an agent can open in (conventions § Invocation), in
// the order the harness menu lists them.
var Harnesses = []string{"claude", "codex", "gemini", "opencode", "pi", "cursor"}

func knownHarness(h string) bool {
	for _, k := range Harnesses {
		if h == k {
			return true
		}
	}
	return false
}

// harnessOf is the CLI an agent runs under: its own context.md harness:,
// else the workspace's, else claude.
func harnessOf(ws *Workspace, a *Agent) string {
	h, _ := HarnessSource(ws, a)
	return h
}

// HarnessSource is the agent's harness and where it comes from: "agent"
// (its context.md), "workspace" (the conventions frontmatter) or "default".
func HarnessSource(ws *Workspace, a *Agent) (harness, source string) {
	if knownHarness(a.Harness) {
		return a.Harness, "agent"
	}
	if knownHarness(ws.Harness) {
		return ws.Harness, "workspace"
	}
	return "claude", "default"
}

// commandFiles are the files whose presence means a harness has the
// framework commands, relative to the workspace root and to HOME
// (harness/install.sh, project and --user scope). Claude has them through the
// plugin, so it needs none.
var commandFiles = map[string][2]string{
	"codex":    {".agents/skills/agents-start/SKILL.md", ".agents/skills/agents-start/SKILL.md"},
	"cursor":   {".agents/skills/agents-start/SKILL.md", ".agents/skills/agents-start/SKILL.md"},
	"gemini":   {".gemini/commands/agents/start.toml", ".gemini/commands/agents/start.toml"},
	"opencode": {".opencode/commands/agents-start.md", ".config/opencode/commands/agents-start.md"},
	"pi":       {".pi/prompts/agents-start.md", ".pi/agent/prompts/agents-start.md"},
}

// lookPath finds a CLI on PATH, else on the user's login-shell PATH; a
// variable so tests can fake it.
var lookPath = func(cli string) (string, error) {
	if path, err := exec.LookPath(cli); err == nil {
		return path, nil
	}
	for _, dir := range filepath.SplitList(shellPath()) {
		path := filepath.Join(dir, cli)
		if info, err := os.Stat(path); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return path, nil
		}
	}
	return "", exec.ErrNotFound
}

// shellPath is the PATH the user's login shell sets up, asked for once.
// Herdr starts the dashboard as a plugin with the system PATH only, while
// the CLIs often live where the shell's startup files put them (nvm,
// ~/.local/bin, Homebrew); Herdr starts agents through that shell, so that
// is where they must be found. Only PATH is taken: a CLI name may be an
// alias or function in the shell, which says nothing about the file. Run
// starts this in the background so the menu does not wait for it.
var shellPath = sync.OnceValue(probeShellPath)

func probeShellPath() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-lic", `printf '\nGOAGENTIC_PATH=%s\n' "$PATH"`)
	// No controlling terminal: an interactive shell must not touch the
	// dashboard's.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, _ := cmd.Output()
	return parseShellPath(out)
}

// parseShellPath finds the PATH line, skipping anything else the shell's
// startup files print.
func parseShellPath(out []byte) string {
	path := ""
	for _, line := range strings.Split(string(out), "\n") {
		if rest, ok := strings.CutPrefix(line, "GOAGENTIC_PATH="); ok {
			path = strings.TrimSpace(rest)
		}
	}
	return path
}

// HarnessAvailable says whether an agent of this workspace can open in the
// harness, and if not, why: the CLI must be installed and the workspace
// must have the framework commands for it.
func HarnessAvailable(ws *Workspace, harness string) (ok bool, reason string) {
	if _, err := lookPath(executable(harness)); err != nil {
		return false, executable(harness) + " not installed"
	}
	files, needs := commandFiles[harness]
	if !needs {
		return true, ""
	}
	home, _ := os.UserHomeDir()
	for _, path := range []string{filepath.Join(ws.Root, files[0]), filepath.Join(home, files[1])} {
		if _, err := os.Stat(path); err == nil {
			return true, ""
		}
	}
	return false, "no framework commands here: run harness/install.sh " + harness
}

// agentModel is the model the agent runs on: its own model:, else the
// workspace's model: when the agent runs the workspace's harness. A model
// name for one CLI means nothing to another.
func agentModel(ws *Workspace, a *Agent) string {
	if a.Model != "" {
		return a.Model
	}
	if wsHarness, _ := HarnessSource(ws, &Agent{}); harnessOf(ws, a) != wsHarness {
		return ""
	}
	return ws.Model
}

// LaunchStep is one Herdr CLI call a launch makes.
type LaunchStep struct {
	Args []string
	// NewPane marks the tab-creation call whose root pane the next step
	// starts the agent in.
	NewPane bool
	// Fallback runs when Args fails: typing the start command into the pane
	// works even where Herdr will not hand the pane to `agent start` (for
	// example a pane that still holds the agent's name after its CLI exited).
	Fallback []string
}

// LaunchPlan says how Enter opens an agent, without doing it: focus a pane
// where the agent is already running, start it again in its leftover shell
// pane, or start it in a new tab of the current Space.
func LaunchPlan(ws *Workspace, a *Agent, herdrWorkspace string) (summary string, steps []LaunchStep) {
	return launchPlan(ws, a, herdrWorkspace, false)
}

// launchPlan is LaunchPlan; background opens the agent without moving the
// principal's Herdr view (the web page's Start button).
func launchPlan(ws *Workspace, a *Agent, herdrWorkspace string, background bool) (summary string, steps []LaunchStep) {
	return launchPlanTask(ws, a, herdrWorkspace, background, "")
}

// scheduledStart is the start command of a scheduled day session: the
// router's `scheduled` word, then the task text (conventions § Session Types).
func scheduledStart(harness, name, task string) string {
	return strings.TrimSpace(startCommand(harness, name) + " scheduled " + task)
}

// launchPlanTask is launchPlan for a scheduled day session when task is set:
// the agent starts with the `scheduled` word and the task text.
func launchPlanTask(ws *Workspace, a *Agent, herdrWorkspace string, background bool, task string) (summary string, steps []LaunchStep) {
	harness := harnessOf(ws, a)
	name := strings.ToLower(a.Name)
	var agentArgs []string
	if m := agentModel(ws, a); m != "" {
		agentArgs = []string{"--model", m}
	}
	if task != "" {
		agentArgs = append(agentArgs, scheduledStart(harness, name, task))
	} else {
		agentArgs = append(agentArgs, startCommand(harness, name))
	}
	start := func(pane string) []string {
		return append([]string{"agent", "start", name, "--kind", harness, "--pane", pane, "--"}, agentArgs...)
	}
	var typed []string
	for _, arg := range agentArgs {
		typed = append(typed, shellQuote(arg))
	}
	switch {
	case a.Live != nil && a.Live.Running:
		return "switched to " + a.Name, []LaunchStep{
			{Args: []string{"agent", "focus", a.Live.PaneID}},
		}
	case a.Live != nil:
		steps = []LaunchStep{
			{Args: start(a.Live.PaneID), Fallback: []string{"pane", "run", a.Live.PaneID,
				executable(harness) + " " + strings.Join(typed, " ")}},
		}
		if !background {
			steps = append(steps, LaunchStep{Args: []string{"agent", "focus", a.Live.PaneID}})
		}
		return "started " + a.Name + " (" + harness + ") in its pane", steps
	default:
		focus := "--focus"
		if background {
			focus = "--no-focus"
		}
		tab := []string{"tab", "create", "--cwd", ws.Root, "--label", a.Name, focus}
		if herdrWorkspace != "" {
			tab = append(tab, "--workspace", herdrWorkspace)
		}
		return "started " + a.Name + " (" + harness + ") in a new tab", []LaunchStep{
			{Args: tab, NewPane: true},
			{Args: start("")},
		}
	}
}

// Launch opens the agent in Herdr (see LaunchPlan) and returns a one-line
// result for the status bar.
func Launch(ws *Workspace, a *Agent) (string, error) {
	if inHcTerminal() || (a.Live != nil && IsHcPane(a.Live.PaneID)) {
		if _, err := hcBin(); err == nil {
			return hcLaunch(ws, a)
		}
	}
	return launch(ws, a, os.Getenv("HERDR_WORKSPACE_ID"), false)
}

// LaunchInBackground opens a stopped agent for the web page: in a new tab
// of the Herdr Space the workspace's panes are in (else the current one),
// leaving the principal's view where it is.
//
// The workspace runs in T3 Code instead when Herdr is not running, or when
// its live sessions are T3 threads and none are Herdr panes; then the agent
// starts in a new T3 thread.
func LaunchInBackground(ws *Workspace, a *Agent) (string, error) {
	if useHc(ws) || (a.Live != nil && IsHcPane(a.Live.PaneID)) {
		return hcLaunch(ws, a)
	}
	t3, space := startsInT3(ws)
	if t3 {
		return t3Launch(ws, a)
	}
	return launch(ws, a, space, true)
}

// startsInT3 is whether a Start for this workspace opens a T3 thread, and
// otherwise the Herdr Space it opens in.
func startsInT3(ws *Workspace) (bool, string) {
	space := os.Getenv("HERDR_WORKSPACE_ID")
	panes, herdrErr := listHerdrPanes(herdrBin())
	inSpace := false
	if herdrErr == nil {
		if id := spaceOf(sidebarRoots(panes), ws.Root); id != "" {
			space, inSpace = id, true
		}
	}
	return useT3(ws, herdrErr == nil, inSpace), space
}

// useT3 picks T3 Code for a launch: t3 is installed, and Herdr is down or
// holds none of this workspace's panes while T3 holds some of its threads.
func useT3(ws *Workspace, herdrUp, herdrHasWorkspace bool) bool {
	if _, err := t3Bin(); err != nil {
		return false
	}
	if !herdrUp {
		return true
	}
	if herdrHasWorkspace {
		return false
	}
	for _, p := range ws.Panes {
		if IsT3Pane(p.PaneID) {
			return true
		}
	}
	return false
}

// spaceOf is the Herdr Space whose panes sit mostly in root; the lowest id
// when there are several.
func spaceOf(roots map[string]string, root string) string {
	same := func(a, b string) bool {
		ra, ea := filepath.EvalSymlinks(a)
		rb, eb := filepath.EvalSymlinks(b)
		return filepath.Clean(a) == filepath.Clean(b) || (ea == nil && eb == nil && ra == rb)
	}
	best := ""
	for id, r := range roots {
		if r != "" && same(r, root) && (best == "" || id < best) {
			best = id
		}
	}
	return best
}

func launch(ws *Workspace, a *Agent, space string, background bool) (string, error) {
	return launchTask(ws, a, space, background, "")
}

func launchTask(ws *Workspace, a *Agent, space string, background bool, task string) (string, error) {
	if os.Getenv("HERDR_ENV") != "1" && os.Getenv("HERDR_BIN_PATH") == "" {
		if _, err := lookPath("herdr"); err != nil {
			return "", ErrNoHerdr
		}
	}
	bin := herdrBin()
	summary, steps := launchPlanTask(ws, a, space, background, task)
	newPane := ""
	for _, step := range steps {
		args := step.Args
		if newPane != "" {
			for i, arg := range args {
				if arg == "--pane" && i+1 < len(args) && args[i+1] == "" {
					args[i+1] = newPane
				}
			}
		}
		out, err := exec.Command(bin, args...).CombinedOutput()
		if err != nil && step.Fallback != nil {
			args = step.Fallback
			out, err = exec.Command(bin, args...).CombinedOutput()
		}
		if err != nil {
			return "", fmt.Errorf("herdr %s %s: %s", args[0], args[1], herdrError(out, err))
		}
		if step.NewPane {
			if newPane = rootPane(out); newPane == "" {
				return "", fmt.Errorf("herdr tab create: no pane id in reply")
			}
		}
	}
	return summary, nil
}

func rootPane(out []byte) string {
	var resp struct {
		Result struct {
			RootPane struct {
				PaneID string `json:"pane_id"`
			} `json:"root_pane"`
		} `json:"result"`
	}
	if json.Unmarshal(out, &resp) != nil {
		return ""
	}
	return resp.Result.RootPane.PaneID
}

// herdrError pulls the message out of a Herdr error reply.
func herdrError(out []byte, err error) string {
	var resp struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(out, &resp) == nil && resp.Error.Message != "" {
		return resp.Error.Message
	}
	if s := strings.TrimSpace(string(out)); s != "" {
		return s
	}
	return err.Error()
}

// shellQuote single-quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
