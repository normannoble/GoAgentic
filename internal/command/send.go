package command

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/normannoble/GoAgentic/internal/dash"
)

// scanLive reads the workspace at root with its live Herdr panes and T3
// threads, which is what send and session need to find a running agent.
func scanLive(root string) (*dash.Workspace, error) {
	return dash.Scan(root, dash.Options{Herdr: dash.HerdrPanes, T3: dash.T3Threads, Hc: dash.HcTerminals})
}

func findAgent(ws *dash.Workspace, name string) (*dash.Agent, error) {
	for _, a := range ws.Agents {
		if strings.EqualFold(a.Name, name) {
			return a, nil
		}
	}
	return nil, fmt.Errorf("no active agent %q in %s", name, ws.Root)
}

func newSendCommand() *cobra.Command {
	var root, from string
	var flush bool
	cmd := &cobra.Command{
		Use:   "send <Agent> <message>",
		Short: "Message an agent's live session; hold it in the agent's inbox while it is busy.",
		Long: `Deliver a message to the agent's live session, a Herdr pane or a T3 Code
thread, found by name on every call (never by a remembered id).

If the session is busy, or the agent has no live session, the message is held
in the agent's scheduled-run inbox (agents/<Name>/memory/scheduled/inbox.md)
as an UNPROCESSED entry: nothing is lost, and the agent drains it at its next
start. Held messages are announced to the session, as one message listing
what waited, once it goes idle: run 'goagentic send --flush' from a timer, or
send again.

Pass the sender's name with --from. A message names its sender and carries
that sender's authority only, never the principal's. Use "-" as the message
to read it from standard input.`,
		Args: func(_ *cobra.Command, args []string) error {
			if flush {
				if len(args) != 0 {
					return &exitError{cause: fmt.Errorf("--flush takes no arguments"), code: 2}
				}
				return nil
			}
			if len(args) != 2 {
				return &exitError{cause: fmt.Errorf("want an agent and a message: goagentic send <Agent> \"<message>\""), code: 2}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			wsRoot, err := dashRoot(root)
			if err != nil {
				return err
			}
			ws, err := scanLive(wsRoot)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			now := time.Now()
			if flush {
				done, err := dash.Flush(ws, now)
				for _, d := range done {
					fmt.Fprintf(out, "Told %s about %d held message%s (%s)\n", d.Agent, d.Count, pluralS(d.Count), d.Where)
				}
				return err
			}
			a, err := findAgent(ws, args[0])
			if err != nil {
				return err
			}
			text := args[1]
			if text == "-" {
				b, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				text = string(b)
			}
			res, err := dash.Send(ws, a, from, text, now)
			if err != nil {
				return err
			}
			if res.Sent {
				fmt.Fprintf(out, "Sent to %s (%s)\n", a.Name, res.Where)
			} else {
				fmt.Fprintf(out, "Held for %s (%s), in inbox\n", a.Name, res.Reason)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", "", "Workspace directory (default: search upward from the current directory).")
	cmd.Flags().StringVar(&from, "from", "", "The sender's name, shown to the agent. Without it the message names no sender.")
	cmd.Flags().BoolVar(&flush, "flush", false, "Tell every idle agent about the messages held for it, then exit. For a timer.")
	return cmd
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func newSessionCommand() *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   "session <Agent> [task]",
		Short: "Start an agent's day session, as the scheduler's session mode does.",
		Long: `Start an interactive session for the agent, in Herdr or T3 Code (the same
choice as the dashboard's Start button), running
/agents:start <Name> scheduled <task>. In T3 Code the thread is titled
"<Name> - DD-MM". Nothing happens if the agent already has a live session.

The scheduler (agents/scheduler/tick.sh) calls this for tasks whose
Execution is "session".`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			wsRoot, err := dashRoot(root)
			if err != nil {
				return err
			}
			ws, err := scanLive(wsRoot)
			if err != nil {
				return err
			}
			a, err := findAgent(ws, args[0])
			if err != nil {
				return err
			}
			res, err := dash.StartSession(ws, a, strings.Join(args[1:], " "), time.Now())
			if err != nil {
				return err
			}
			if res.Started {
				fmt.Fprintln(cmd.OutOrStdout(), res.Message)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "Skipped: %s\n", res.Message)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", "", "Workspace directory (default: search upward from the current directory).")
	return cmd
}
