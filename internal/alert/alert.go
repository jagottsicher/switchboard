// Package alert tells the user when an agent starts to wait for input or finishes its turn: with
// a desktop notification, a push message through ntfy, or a command of the user's choice.
//
// The hooks notice the change, but they must return at once and must never write to the agent's
// output. So they start a detached process, `switchboard notifications deliver`, which waits for
// the configured delay, checks that the agent is still waiting or done, and only then sends the
// alert. A dialog that is answered within the delay therefore alerts no one.
package alert

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/detect"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Swappable for tests.
var (
	sleep      = time.Sleep
	readScreen = mux.Visible
	httpClient = &http.Client{Timeout: 10 * time.Second}
	hostname   = os.Hostname
	goos       = runtime.GOOS
	// runCmd runs a command with a timeout and returns its combined output on failure.
	runCmd = func(timeout time.Duration, env []string, name string, args ...string) error {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Env = append(os.Environ(), env...)
		// The command runs in a process group of its own, so that the timeout ends everything it
		// started, such as both sides of a pipeline, and not only the shell.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
		cmd.WaitDelay = time.Second
		if out, err := cmd.CombinedOutput(); err != nil {
			if msg := strings.TrimSpace(string(out)); msg != "" {
				return fmt.Errorf("%w: %s", err, msg)
			}
			return err
		}
		return nil
	}
	// spawn starts the binary itself with args, detached from the caller: in a session of its
	// own and with standard input and output on the null device, so that the agent does not wait
	// for it.
	spawn = func(args []string) error {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		cmd := exec.Command(exe, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			return err
		}
		return cmd.Process.Release()
	}
)

// Invited is the kind of an alert about an invitation to a team of another host.
const Invited = "invited"

// Alert is one message to the user.
type Alert struct {
	Kind    string // config.AlertWaiting, config.AlertDone or Invited
	Session string // screen session ID
	Host    string // name of the machine the agent runs on
	Message string // what the agent asks or reported last
	Dir     string // working directory of the agent
}

// name returns the session name without the PID.
func (a Alert) name() string {
	if _, name, ok := strings.Cut(a.Session, "."); ok && name != "" {
		return name
	}
	return a.Session
}

// Title is the headline of the alert, such as "api on build01 is waiting".
func (a Alert) Title() string {
	who := a.name()
	if a.Host != "" {
		who += " on " + a.Host
	}
	if a.Kind == config.AlertDone {
		return who + " is done"
	}
	if a.Kind == Invited {
		return who + " is invited to a team"
	}
	return who + " is waiting"
}

// Body is the text of the alert: the agent's message, or else its directory.
func (a Alert) Body() string {
	switch {
	case a.Message != "":
		return a.Message
	case a.Dir != "":
		return a.Dir
	}
	return a.Session
}

// Kind decides whether a status report alerts. prev is the status before the report, rec the
// record after it and event the hook event, or "notify". It returns config.AlertWaiting when an
// agent starts to wait, config.AlertDone when it finishes its turn, and "" otherwise. Repeated
// reports of the same state, such as the permission notification that follows a permission
// request, do not alert again.
func Kind(prev state.Status, rec state.Record, event string) string {
	switch {
	case rec.Status == state.StatusWaiting && prev != state.StatusWaiting:
		return config.AlertWaiting
	case rec.Status == state.StatusIdle && (prev == state.StatusWorking || prev == state.StatusWaiting) &&
		TurnEnded(event):
		return config.AlertDone
	}
	return ""
}

// TurnEnded reports whether event is an agent's report that it finished its turn. An interrupt
// by the user is not: the user is there already.
func TurnEnded(event string) bool {
	switch event {
	case "Stop", "StopFailure", "AfterAgent", "notify":
		return true
	}
	return false
}

// expected returns the status that an alert of kind needs.
func expected(kind string) state.Status {
	if kind == config.AlertDone {
		return state.StatusIdle
	}
	return state.StatusWaiting
}

// Schedule starts the delivery of an alert of kind for rec, if the configuration has a channel
// for it. It returns at once.
func Schedule(cfg config.Notify, kind string, rec state.Record) error {
	if kind == "" || !cfg.HookChannels() || !cfg.Alerts(kind) {
		return nil
	}
	return spawn([]string{"notifications", "deliver",
		"--session", rec.Session, "--window", rec.Window, "--kind", kind,
		"--since", rec.StatusSince.Format(time.RFC3339Nano)})
}

// Deliver waits for the configured delay and sends the alert of kind for session if the agent
// is still in the state that was reported at since. It also reads the screen: an agent can leave
// a dialog without a hook event, for example when the user presses Esc.
func Deliver(store *state.Store, cfg config.Notify, session, window, kind string, since time.Time) error {
	sleep(cfg.DelayDuration())
	rec, ok, err := store.Get(session)
	if err != nil || !ok {
		return err
	}
	if rec.Status != expected(kind) || !rec.StatusSince.Equal(since) {
		return nil
	}
	a := Alert{Kind: kind, Session: session, Message: rec.Message, Dir: rec.Cwd}
	w, _ := strconv.Atoi(window)
	if lines, err := readScreen(session, w); err == nil {
		if r, ok := detect.Detect(lines); ok && r.Status != state.StatusUnknown {
			if r.Status != expected(kind) {
				return nil
			}
			if r.Question != "" {
				a.Message = r.Question
			}
		}
	}
	a.Host, _ = hostname()
	return errors.Join(Errors(Send(cfg, a))...)
}

// Result is the outcome of sending an alert to one channel.
type Result struct {
	Channel string
	Err     error
}

// Errors returns the failures among results, each with its channel.
func Errors(results []Result) []error {
	var errs []error
	for _, r := range results {
		if r.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", r.Channel, r.Err))
		}
	}
	return errs
}

// Send sends a to every channel that cfg sets up.
func Send(cfg config.Notify, a Alert) []Result {
	var results []Result
	if cfg.Desktop {
		results = append(results, Result{"desktop", desktop(a)})
	}
	if cfg.Ntfy != "" {
		results = append(results, Result{"ntfy", ntfy(cfg, a)})
	}
	if cfg.Command != "" {
		results = append(results, Result{"command", command(cfg.Command, a)})
	}
	return results
}

func desktop(a Alert) error {
	if goos == "darwin" {
		return runCmd(10*time.Second, nil, "osascript",
			"-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)",
			"-e", "end run", a.Title(), a.Body())
	}
	return runCmd(10*time.Second, nil, "notify-send", "--app-name=switchboard", "--", a.Title(), a.Body())
}

func ntfy(cfg config.Notify, a Alert) error {
	req, err := http.NewRequest(http.MethodPost, cfg.Ntfy, bytes.NewBufferString(a.Body()))
	if err != nil {
		return err
	}
	// Header values are ASCII; ntfy decodes encoded words for anything else.
	req.Header.Set("Title", mime.BEncoding.Encode("utf-8", a.Title()))
	if a.Kind == config.AlertDone {
		req.Header.Set("Tags", "white_check_mark")
	} else {
		req.Header.Set("Tags", "hourglass_flowing_sand")
		req.Header.Set("Priority", "high")
	}
	if cfg.NtfyToken != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.NtfyToken)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("ntfy answered %s", resp.Status)
	}
	return nil
}

func command(cmd string, a Alert) error {
	return runCmd(30*time.Second, []string{
		"SWITCHBOARD_KIND=" + a.Kind,
		"SWITCHBOARD_SESSION=" + a.Session,
		"SWITCHBOARD_HOST=" + a.Host,
		"SWITCHBOARD_TITLE=" + a.Title(),
		"SWITCHBOARD_MESSAGE=" + a.Body(),
		"SWITCHBOARD_DIR=" + a.Dir,
	}, "sh", "-c", cmd)
}
