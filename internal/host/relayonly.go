package host

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// ModeRelayOnly is the mode a server reports in its hello line when it serves only the relay of
// messages between the agents of different hosts, see ServeOptions.
const ModeRelayOnly = "relay-only"

// ErrRelayOnly means that the server only serves the relay, so it refused a request to look at
// or control a session.
var ErrRelayOnly = errors.New("this host only serves the relay of messages between agents")

// ServeOptions restrict what Serve answers.
type ServeOptions struct {
	// RelayOnly answers only what the relay needs: a reduced list of the agents and the talk
	// operations. Everything that shows or controls a session is refused. It is meant as the
	// forced command of an ssh key in authorized_keys, so that another person's relay can carry
	// messages without a shell on this machine.
	RelayOnly bool
	// Sessions, if set, limits what the relay sees and can deliver to: only agents whose screen
	// session matches one of the patterns, as the members of a team do (a name pattern such as
	// "api*", or a whole screen ID).
	Sessions []string
}

// relayOps are the operations a relay-only server answers. Everything else, including
// operations added later, is refused.
var relayOps = map[string]bool{
	opList: true, opTalkOutbox: true, opTalkAck: true, opTalkDeliver: true, opTalkDirectory: true,
	opTalkInvitations: true,
}

// allows reports whether the session with the given screen ID may be seen by the relay.
func (o ServeOptions) allows(id string) bool {
	if len(o.Sessions) == 0 {
		return true
	}
	for _, p := range o.Sessions {
		if conffile.Matches(p, id) {
			return true
		}
	}
	return false
}

// ValidSessionPatterns checks the patterns of ServeOptions.Sessions.
func ValidSessionPatterns(patterns []string) error {
	for _, p := range patterns {
		if err := talk.ValidMember(p); err != nil || strings.Contains(p, ":") {
			return fmt.Errorf("invalid session pattern %q: use a screen session name pattern such as api or web-*", p)
		}
	}
	return nil
}

// relayList returns the agents of infos that o allows, with only what the relay uses: the
// session, its status and message, and the agent's directory. The values are built anew, so that
// fields added to sessions.Info later never reach the relay by accident.
func relayList(infos []sessions.Info, o ServeOptions) []sessions.Info {
	out := []sessions.Info{}
	for _, s := range infos {
		if !s.IsAgent() || !o.allows(s.ID) {
			continue
		}
		r := sessions.Info{Status: s.Status, Message: s.Message}
		r.ID, r.Name, r.State = s.ID, s.Name, s.State
		rec := &state.Record{Agent: true}
		if s.Agent != nil {
			rec.Cwd = s.Agent.Cwd
		}
		r.Agent = rec
		out = append(out, r)
	}
	return out
}

// handleRelayOnly answers req for a relay-only server.
func handleRelayOnly(h Host, req request, o ServeOptions) response {
	if !relayOps[req.Op] {
		return response{ID: req.ID, Error: fmt.Sprintf("%s: %s is not allowed", ErrRelayOnly, req.Op), Code: "relay_only"}
	}
	if req.Op == opTalkDeliver && req.Outgoing != nil && !o.allows(req.Outgoing.Message.To.Session) {
		err := fmt.Errorf("%w: session %s does not take messages from the relay here", talk.ErrRefused,
			req.Outgoing.Message.To.Session)
		return response{ID: req.ID, Error: err.Error(), Code: errorCode(err)}
	}
	if req.Op == opTalkInvitations {
		decisions, err := syncInvitations(req, func(name string) bool { return o.allows("0." + name) })
		if err != nil {
			return response{ID: req.ID, Error: err.Error(), Code: errorCode(err)}
		}
		return response{ID: req.ID, Decisions: decisions}
	}
	if req.Op == opTalkOutbox && len(o.Sessions) > 0 {
		return relayOutbox(h, req, o)
	}
	if req.Op == opTalkAck && len(o.Sessions) > 0 {
		// The relay may only remove what it was shown.
		req.IDs = allowedIDs(req.IDs, o)
	}
	resp := handle(h, req)
	if req.Op == opList && resp.Error == "" {
		resp.Infos, resp.Warn = relayList(resp.Infos, o), ""
	}
	return resp
}

// allowedIDs returns the IDs of ids whose messages come from sessions that o allows.
func allowedIDs(ids []string, o ServeOptions) []string {
	stateStore, err := state.Open("")
	if err != nil {
		return nil
	}
	store, err := talk.Open(stateStore.Dir())
	if err != nil {
		return nil
	}
	var out []string
	for _, id := range ids {
		if from, ok := store.OutboxSender(id); ok && from != "" && o.allows(from) {
			out = append(out, id)
		}
	}
	return out
}

// relayOutbox answers talk_outbox with only the messages of sessions that o allows. Messages of
// other sessions, and of shells, which belong to no session, stay in the outbox; pages that hold
// only such messages are skipped, so that the relay still gets to the messages behind them.
func relayOutbox(h Host, req request, o ServeOptions) response {
	for {
		resp := handle(h, req)
		if resp.Error != "" {
			return resp
		}
		kept := resp.Outbox[:0]
		for _, m := range resp.Outbox {
			if m.Message.From.Session != "" && o.allows(m.Message.From.Session) {
				kept = append(kept, m)
			}
		}
		if len(kept) > 0 || !resp.More || len(resp.Outbox) == 0 {
			resp.Outbox = kept
			if len(kept) == 0 {
				resp.More = false
			}
			return resp
		}
		req.After = resp.Outbox[len(resp.Outbox)-1].Message.ID
	}
}
