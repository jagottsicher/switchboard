package tui

import (
	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
)

type (
	tickMsg     struct{}
	sessionsMsg struct {
		host      string
		user      string // the user switchboard runs as on the host, if it reports one
		infos     []sessions.Info
		warn, err error
		// access is what a guest may do with each session, read with the list so that drawing
		// the overview reads no files; nil for the owner.
		access map[string]guests.Access
	}
	peekStartMsg struct{ seq int }
	peekMsg      struct {
		id    string
		seq   int
		lines []string
		// colored is the visible screen with its colors, when it could be read.
		colored []string
		err     error
	}
	sentMsg struct {
		id    string
		text  string
		notes []string
		err   error
	}
	mouseMsg struct {
		key string
		on  bool
		err error
		// claude marks a Claude Code agent that may switch mouse tracking on again.
		claude bool
	}
	startedMsg struct {
		host  string
		dir   string
		shell bool
		s     screen.Session
		err   error
	}
	completedMsg struct {
		prefix string // the input the directories complete
		dirs   []string
		err    error
	}
	attachedMsg struct {
		id string // the display key (see sessions.Info.Key), for status messages
		// host and sessionID address the session for MarkUsed, separately from id, which may
		// be prefixed with the host name.
		host, sessionID string
		err             error
	}
	dialogMsg struct {
		id  string
		n   int
		seq int
		d   answer.Dialog
		err error
	}
	answeredMsg struct {
		id    string
		n     int
		label string
		text  string
		err   error
	}
	putFiledMsg struct {
		id   string
		name string
		path string
		err  error
	}
	// noUploadMsg means a paste in the list named no local file worth uploading: nothing to do,
	// the same as today's silent drop of a paste updateList does not otherwise recognise.
	noUploadMsg struct{}
)
