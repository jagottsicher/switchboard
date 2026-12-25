// Package host gives the overview and the commands one interface to the screen sessions of this
// machine and of other machines, which are reached over ssh.
//
// A remote machine runs the same binary as `switchboard serve --stdio`. The client starts it
// once through the system ssh and keeps the connection open: it writes one JSON request per line
// and reads one JSON response per line. Nothing but the protocol goes over standard output.
package host

import (
	"os/exec"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
)

// Size is the size of a terminal in columns and lines. The zero Size leaves the size to screen.
type Size struct {
	Cols int `json:"cols,omitempty"`
	Rows int `json:"rows,omitempty"`
}

// Host is a machine with screen sessions.
type Host interface {
	// Name is the configured name of the host, empty for this machine.
	Name() string
	// List returns the sessions with the status of their agents. A problem that leaves the
	// list valid is returned in Listing.Warn.
	List() (sessions.Listing, error)
	// Find resolves a session ID, PID or unique name. window is the window an agent reported,
	// or 0.
	Find(query string) (s screen.Session, window int, err error)
	// Hardcopy reads the screen of a window, with the scrollback if scrollback is set.
	Hardcopy(id string, window int, scrollback bool) ([]string, error)
	// Snapshot reads the visible lines of a window with their colors as SGR sequences.
	Snapshot(id string, window int) ([]string, error)
	// Stuff types text into a window and presses Enter if enter is set.
	Stuff(id string, window int, text string, enter bool) error
	// ToggleMouse switches the mouse tracking of a window off if it is on and on if it is off,
	// and returns the new state. The program in the window receives nothing.
	ToggleMouse(id string, window int) (bool, error)
	// ReadDialog and SendChoice answer a dialog, see package answer.
	ReadDialog(id string, window int) (answer.Dialog, error)
	SendChoice(id string, window, n int, label, fingerprint string) error
	// SendText picks a choice and types text as the answer, see answer.SendText.
	SendText(id string, window, n int, label, fingerprint, text string) error
	// Start starts command, or DefaultStartCommand, as an agent in a new session in dir, which
	// may start with "~/" for the home directory on the host. A size other than zero is the
	// size of the new window, usually that of the caller's terminal.
	Start(dir, command string, size Size) (screen.Session, error)
	// StartShell starts an interactive login shell without an agent in a new session in dir.
	StartShell(dir string, size Size) (screen.Session, error)
	// CompleteDir returns the directories on the host that complete prefix, see completeDir.
	CompleteDir(prefix string) ([]string, error)
	// PutFile writes data as name into the working directory of a session, or the home
	// directory of the user the host runs as if the session's directory is unknown or gone. name
	// is untrusted and is reduced to its base name; an existing file is never overwritten, a
	// numeric suffix is added instead. It returns the absolute path the file was written to.
	PutFile(id string, window int, name string, data []byte) (string, error)
	// History returns the latest events of a session, oldest first.
	History(id string) ([]state.Event, error)
	// AttachCmd returns the command that attaches the caller's terminal to a session and fits
	// the window to that terminal.
	AttachCmd(id string) *exec.Cmd
	// MarkUsed records that the session was just attached to and worked in by hand, whether or
	// not it runs an agent, so the overview can show it as the one last worked on; see
	// state.Store.MarkUsed.
	MarkUsed(id string) error
	// Close ends the connection to the host, if there is one.
	Close() error
}
