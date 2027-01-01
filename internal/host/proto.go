package host

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/jagottsicher/switchboard/internal/alert"
	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/herdr"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// ProtocolVersion changes whenever requests or responses change incompatibly. Client and server
// must speak the same version.
const ProtocolVersion = 1

// maxLine is the longest line accepted in either direction. A hardcopy with scrollback can be
// large. Variable so that tests can lower it.
var maxLine = 64 << 20

// hello is the first line the server writes.
type hello struct {
	Switchboard string `json:"switchboard"` // always "switchboard"
	Protocol    int    `json:"protocol"`
	Version     string `json:"version"`
	// User is the user the server runs as. Servers before it was added leave it out.
	User string `json:"user,omitempty"`
	// Mode is ModeRelayOnly for a server that only serves the relay, empty otherwise.
	Mode string `json:"mode,omitempty"`
}

// Operations.
const (
	opList     = "list"
	opFind     = "find"
	opHardcopy = "hardcopy"
	opSnapshot = "snapshot"
	// The operations of a relay that carries messages between the agents of different hosts.
	opTalkOutbox    = "talk_outbox"
	opTalkAck       = "talk_ack"
	opTalkDeliver   = "talk_deliver"
	opTalkDirectory = "talk_directory"
	// Added for invitations to teams.
	opTalkInvitations = "talk_invitations"
	opStuff           = "stuff"
	opReadDialog      = "read_dialog"
	opSendChoice      = "send_choice"
	// Added after protocol 1 was released; older servers do not know them.
	opStart    = "start"
	opHistory  = "history"
	opSendText = "send_text"
	// Added after protocol 1 shipped with start; older servers do not know them either.
	opStartShell  = "start_shell"
	opCompleteDir = "complete_dir"
	opToggleMouse = "toggle_mouse"
	// Added for restoring sessions after a restart.
	opRestorable    = "restorable"
	opRestore       = "restore"
	opRestoreForget = "restore_forget"
	// Added for uploading a local file into a session's working directory.
	opPutFile = "put_file"
	// Added so the overview can show which session was last attached to by hand.
	opMarkUsed = "mark_used"
	// Added for starting agents again in their sessions.
	opRestartPlan = "restart_plan"
	opRestart     = "restart"
	// Added for choosing between screen and tmux and between the agents of the host. A server that
	// does not know start_in must not start the session elsewhere, so it is not a field of start.
	opStartOptions = "start_options"
	opStartIn      = "start_in"
)

// UploadFile is a file to write into a session's working directory, for opPutFile.
type UploadFile struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
}

type request struct {
	ID          int    `json:"id"`
	Op          string `json:"op"`
	Query       string `json:"query,omitempty"`
	Session     string `json:"session,omitempty"`
	Window      int    `json:"window,omitempty"`
	Scrollback  bool   `json:"scrollback,omitempty"`
	Text        string `json:"text,omitempty"`
	Enter       bool   `json:"enter,omitempty"`
	N           int    `json:"n,omitempty"`
	Label       string `json:"label,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	Dir         string `json:"dir,omitempty"`
	Command     string `json:"command,omitempty"`
	// In and Shell belong to start_in, see Starter.
	In    string `json:"in,omitempty"`
	Shell bool   `json:"shell,omitempty"`
	// Tmux tells that the client knows panes of tmux among the sessions of a list.
	Tmux bool `json:"tmux,omitempty"`
	// Herdr tells the same of the terminals of herdr-core.
	Herdr bool `json:"herdr,omitempty"`
	// Size is the size for a new session. Servers before it was added ignore it.
	Size *Size `json:"size,omitempty"`
	// Names are the sessions to restore or forget.
	Names []string `json:"names,omitempty"`
	// Force restarts an agent although something speaks against it, see Restart.Forcible.
	Force bool `json:"force,omitempty"`
	// For the relay of messages between hosts.
	IDs         []string            `json:"ids,omitempty"`
	Outgoing    *talk.Outgoing      `json:"outgoing,omitempty"`
	Directory   *talk.Directory     `json:"directory,omitempty"`
	Invitations *talk.InvitationSet `json:"invitations,omitempty"`
	// After and MaxBytes ask talk_outbox for one page, see talk.Store.OutboxPage. Servers before
	// they were added ignore them and return the whole outbox.
	After    string `json:"after,omitempty"`
	MaxBytes int64  `json:"max_bytes,omitempty"`
	// File is the file to write for opPutFile.
	File *UploadFile `json:"file,omitempty"`
}

func (req request) size() Size {
	if req.Size == nil {
		return Size{}
	}
	return *req.Size
}

type response struct {
	ID      int             `json:"id"`
	Error   string          `json:"error,omitempty"`
	Code    string          `json:"code,omitempty"`
	Infos   []sessions.Info `json:"infos,omitempty"`
	Warn    string          `json:"warn,omitempty"`
	Session *screen.Session `json:"session,omitempty"`
	Window  int             `json:"window,omitempty"`
	Lines   []string        `json:"lines,omitempty"`
	Dialog  *answer.Dialog  `json:"dialog,omitempty"`
	Outbox  []talk.Outgoing `json:"outbox,omitempty"`
	// More says that talk_outbox left messages out of this page.
	More    bool          `json:"more,omitempty"`
	Message *talk.Message `json:"message,omitempty"`
	Events  []state.Event `json:"events,omitempty"`
	Mouse   *bool         `json:"mouse,omitempty"` // mouse tracking after toggle_mouse
	// Restorable and Restored answer restorable and restore.
	Restorable []restore.Entry  `json:"restorable,omitempty"`
	Restored   []restore.Result `json:"restored,omitempty"`
	// Decisions answers talk_invitations.
	Decisions []talk.Decision `json:"decisions,omitempty"`
	// Restarts answers restart_plan and restart.
	Restarts []Restart `json:"restarts,omitempty"`
	// StartOptions answers start_options.
	StartOptions *StartOptions `json:"start_options,omitempty"`
	// Path is the absolute path opPutFile wrote the file to.
	Path string `json:"path,omitempty"`
}

// Error codes for errors that the client must be able to tell apart.
var codes = map[string]error{
	"no_dialog":  answer.ErrNoDialog,
	"no_choices": answer.ErrNoChoices,
	"changed":    answer.ErrChanged,
	"text":       answer.ErrTextNotSent,
	// For the relay; servers before they were added send the error without a code.
	"refused":        talk.ErrRefused,
	"relay_conflict": talk.ErrRelayConflict,
	"relay_only":     ErrRelayOnly,
}

func errorCode(err error) string {
	for code, e := range codes {
		if errors.Is(err, e) {
			return code
		}
	}
	return ""
}

// remoteError is an error reported by the server. It wraps the known error of its code, so
// that errors.Is works on the client as it does locally.
type remoteError struct {
	msg  string
	code error
}

func (e remoteError) Error() string { return e.msg }
func (e remoteError) Unwrap() error { return e.code }

// Serve answers requests from in on out with the sessions of h until in ends. version is the
// version of this binary, reported in the hello line.
func Serve(in io.Reader, out io.Writer, h Host, version string) error {
	return ServeWith(in, out, h, version, ServeOptions{})
}

// ServeWith is Serve with the restrictions of o.
func ServeWith(in io.Reader, out io.Writer, h Host, version string, o ServeOptions) error {
	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	hi := hello{Switchboard: "switchboard", Protocol: ProtocolVersion, Version: version, User: CurrentUser()}
	if o.RelayOnly {
		hi.Mode = ModeRelayOnly
	}
	if err := enc.Encode(hi); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64<<10), maxLine)
	for sc.Scan() {
		var req request
		var resp response
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			resp.Error = fmt.Sprintf("invalid request: %v", err)
		} else if o.RelayOnly {
			resp = handleRelayOnly(h, req, o)
		} else {
			resp = handle(h, req)
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
		if err := w.Flush(); err != nil {
			return err
		}
	}
	return sc.Err()
}

func handle(h Host, req request) response {
	resp := response{ID: req.ID}
	var err error
	switch req.Op {
	case opList:
		var list sessions.Listing
		list, err = h.List()
		resp.Infos = list.Sessions
		// An older client would attach to them with screen, or take all others for tmux.
		resp.Infos = slices.DeleteFunc(resp.Infos, func(s sessions.Info) bool {
			return s.Backend == herdr.Backend && !req.Herdr || s.Backend != "" && !req.Tmux
		})
		if list.Warn != nil {
			resp.Warn = list.Warn.Error()
		}
	case opFind:
		var s screen.Session
		s, resp.Window, err = h.Find(req.Query)
		if err == nil {
			resp.Session = &s
		}
	case opHardcopy:
		resp.Lines, err = h.Hardcopy(req.Session, req.Window, req.Scrollback)
	case opSnapshot:
		resp.Lines, err = h.Snapshot(req.Session, req.Window)
	case opTalkInvitations:
		resp.Decisions, err = syncInvitations(req, nil)
	case opTalkOutbox, opTalkAck, opTalkDeliver, opTalkDirectory:
		err = handleTalk(req, &resp)
	case opStuff:
		err = h.Stuff(req.Session, req.Window, req.Text, req.Enter)
	case opReadDialog:
		var d answer.Dialog
		d, err = h.ReadDialog(req.Session, req.Window)
		if err == nil {
			resp.Dialog = &d
		}
	case opSendChoice:
		err = h.SendChoice(req.Session, req.Window, req.N, req.Label, req.Fingerprint)
	case opSendText:
		err = h.SendText(req.Session, req.Window, req.N, req.Label, req.Fingerprint, req.Text)
	case opHistory:
		resp.Events, err = h.History(req.Session)
	case opStart:
		var s screen.Session
		s, err = h.Start(req.Dir, req.Command, req.size())
		if err == nil {
			resp.Session = &s
		}
	case opStartShell:
		var s screen.Session
		s, err = h.StartShell(req.Dir, req.size())
		if err == nil {
			resp.Session = &s
		}
	case opStartOptions, opStartIn:
		st, ok := h.(Starter)
		if !ok {
			err = fmt.Errorf("unknown operation %q", req.Op)
			break
		}
		if req.Op == opStartOptions {
			var o StartOptions
			if o, err = st.StartOptions(); !req.Herdr {
				o = o.withoutHerdr() // an older client would not list what it starts there
			}
			resp.StartOptions = &o
			break
		}
		var s screen.Session
		s, err = st.StartIn(req.In, req.Dir, req.Command, req.Shell, req.size())
		if err == nil {
			resp.Session = &s
		}
	case opToggleMouse:
		var on bool
		on, err = h.ToggleMouse(req.Session, req.Window)
		if err == nil {
			resp.Mouse = &on
		}
	case opCompleteDir:
		resp.Lines, err = h.CompleteDir(req.Dir)
	case opMarkUsed:
		err = h.MarkUsed(req.Session)
	case opPutFile:
		if req.File == nil {
			err = fmt.Errorf("no file to put")
			break
		}
		resp.Path, err = h.PutFile(req.Session, req.Window, req.File.Name, req.File.Data)
	case opRestorable, opRestore, opRestoreForget:
		r, ok := h.(Restorer)
		if !ok {
			err = fmt.Errorf("restoring sessions is not available here")
			break
		}
		switch req.Op {
		case opRestorable:
			resp.Restorable, err = r.Restorable()
		case opRestore:
			resp.Restored, err = r.Restore(req.Names, req.size())
		default:
			err = r.Forget(req.Names)
		}
	case opRestartPlan, opRestart:
		r, ok := h.(Restarter)
		switch {
		case !ok:
			err = fmt.Errorf("restarting agents is not available here")
		case req.Op == opRestartPlan:
			resp.Restarts, err = r.RestartPlan(req.Names)
		default:
			var one Restart
			one, err = r.Restart(req.Session, req.Force)
			resp.Restarts = []Restart{one}
		}
	default:
		err = fmt.Errorf("unknown operation %q", req.Op)
	}
	if err != nil {
		resp.Error, resp.Code = err.Error(), errorCode(err)
	}
	return resp
}

// tellInvited tells the user of this machine about a new invitation, or new terms of one, on the
// channels of the configuration. Swappable for tests.
var tellInvited = func(r talk.Received) {
	cfg, err := config.LoadNotify()
	if err != nil || !cfg.HookChannels() {
		return
	}
	a := alert.Alert{Kind: alert.Invited, Session: r.Session,
		Message: "Invitation to the team " + r.Name() + ". Read it with: switchboard team review"}
	a.Host, _ = os.Hostname()
	// The channels may be slow, and the relay waits for the answer.
	go func() {
		for _, err := range alert.Errors(alert.Send(cfg, a)) {
			state.LogError("", "alert: "+err.Error())
		}
	}()
}

func syncInvitations(req request, allows func(name string) bool) ([]talk.Decision, error) {
	if req.Invitations == nil {
		return nil, errors.New("no invitations")
	}
	decisions, fresh, err := talk.SyncInvitations(*req.Invitations, allows)
	if len(fresh) > 0 {
		if stateStore, err := state.Open(""); err == nil {
			if store, err := talk.Open(stateStore.Dir()); err == nil && store.AlertInvited(req.Invitations.Relay) {
				tellInvited(fresh[0])
			}
		}
	}
	return decisions, err
}

// handleTalk answers the operations of a relay on this machine's talk store.
func handleTalk(req request, resp *response) error {
	stateStore, err := state.Open("")
	if err != nil {
		return err
	}
	store, err := talk.Open(stateStore.Dir())
	if err != nil {
		return err
	}
	switch req.Op {
	case opTalkOutbox:
		resp.Outbox, resp.More, err = store.OutboxPage(req.After, req.MaxBytes)
	case opTalkAck:
		store.AckOutbox(req.IDs)
	case opTalkDeliver:
		if req.Outgoing == nil {
			return errors.New("no message to deliver")
		}
		var m talk.Message
		m, err = store.Deliver(*req.Outgoing)
		resp.Message = &m
	case opTalkDirectory:
		if req.Directory == nil {
			return errors.New("no directory")
		}
		err = store.SetDirectory(*req.Directory)
	}
	return err
}
