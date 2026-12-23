package dash

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// A scheduled day session: the scheduler's `session` mode starts the agent
// the way the principal would (an interactive session in a Herdr tab or a
// T3 thread, running /agents:start <Name> scheduled <task>) at a set time,
// instead of running a headless one-shot. See template/agents/scheduler/.

// SessionStart is what StartSession did.
type SessionStart struct {
	// Started is false when the agent already had a live session.
	Started bool
	Message string
}

// liveSession is the agent's own live session in ws: a running pane or
// thread under the workspace root that is not a peer or task session. An
// idle one is preferred, so a message lands where it is read at once.
func liveSession(ws *Workspace, a *Agent) *LivePane {
	root := filepath.Clean(ws.Root)
	name := strings.ToLower(a.Name)
	var found *LivePane
	for i := range ws.Panes {
		p := &ws.Panes[i]
		cwd := filepath.Clean(p.CWD)
		if cwd != root && !strings.HasPrefix(cwd, root+string(filepath.Separator)) {
			continue
		}
		if !p.Running || !paneIsAgent(p, name) || !sessionPane(p) {
			continue
		}
		if !paneBusy(p) {
			return p
		}
		if found == nil {
			found = p
		}
	}
	return found
}

// paneBusy says a session should not be typed into: it is working, waiting
// on an approval, or its state is not known.
func paneBusy(p *LivePane) bool {
	return p.Status != "idle" && p.Status != "done"
}

func sessionWhere(p *LivePane) string {
	if p.Label != "" {
		return p.Label
	}
	return p.PaneID
}

// sessionTitle is a scheduled T3 thread's title: "<Name> - DD-MM".
func sessionTitle(a *Agent, now time.Time) string {
	return a.Name + " - " + now.Format("02-01")
}

// StartSession opens the agent's day session with task as its first
// instruction, unless it already has a live one. It starts in T3 Code or in
// Herdr by the same choice as the dashboard's Start button, and leaves the
// principal's view where it is. ws must be a scan with the live sessions.
func StartSession(ws *Workspace, a *Agent, task string, now time.Time) (SessionStart, error) {
	if !ws.Live {
		return SessionStart{}, errors.New("cannot tell whether " + a.Name + " is live: neither Herdr nor T3 Code answered")
	}
	if p := liveSession(ws, a); p != nil {
		return SessionStart{Message: fmt.Sprintf("%s already has a live session (%s)", a.Name, sessionWhere(p))}, nil
	}
	task = strings.Join(strings.Fields(task), " ")
	t3, space := startsInT3(ws)
	var (
		msg string
		err error
	)
	if useHc(ws) {
		// The Herdr app: a new tab in the workspace's Space, as its Start
		// button opens one, without moving the principal's view.
		msg, _, err = startInApp(ws, a, "", task)
	} else if t3 {
		msg, err = t3LaunchTitled(ws, a, sessionTitle(a, now), scheduledStart(harnessOf(ws, a), a.Name, task))
	} else {
		msg, err = launchTask(ws, a, space, true, task)
	}
	if err != nil {
		return SessionStart{}, err
	}
	return SessionStart{Started: true, Message: strings.ToUpper(msg[:1]) + msg[1:]}, nil
}
