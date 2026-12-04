package host

import (
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"time"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/restore"
	"github.com/jagottsicher/switchboard/internal/screen"
	"github.com/jagottsicher/switchboard/internal/sessions"
	"github.com/jagottsicher/switchboard/internal/state"
	"github.com/jagottsicher/switchboard/internal/talk"
)

// Local is this machine.
type Local struct {
	// Self is the screen session switchboard runs in ($STY), if any. Its screen is not read.
	Self string
}

// NewLocal returns this machine, with Self taken from $STY.
func NewLocal() Local { return Local{Self: os.Getenv("STY")} }

func (Local) Name() string { return "" }

// User returns the user switchboard runs as on this machine.
func (Local) User() string { return CurrentUser() }

// CurrentUser returns the name of the user this process runs as, or "" if it cannot be found.
func CurrentUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return os.Getenv("USER")
}

func (l Local) List() ([]sessions.Info, error, error) {
	store, err := state.Open("")
	if err != nil {
		return nil, nil, err
	}
	listed := time.Now()
	infos, warn, err := sessions.Collect(store, sessions.Options{Prune: true, Detect: true, Self: l.Self})
	if err == nil {
		// The mailboxes of ended sessions go with their records.
		if ts, terr := talk.Open(store.Dir()); terr == nil {
			alive := map[string]bool{}
			for _, s := range infos {
				alive[s.ID] = true
			}
			ts.Prune(alive, listed)
		}
		// Remember what runs, to start it again after a restart.
		if rerr := restore.Observe(store.Dir(), infos); rerr != nil {
			state.LogError(store.Dir(), "restore: "+rerr.Error())
		}
	}
	return infos, warn, err
}

func (Local) Find(query string) (screen.Session, int, error) {
	s, err := screen.Find(query)
	if err != nil {
		return s, 0, err
	}
	if store, err := state.Open(""); err == nil {
		if rec, ok, _ := store.Get(s.ID); ok && rec.Window != "" {
			if w, err := strconv.Atoi(rec.Window); err == nil {
				return s, w, nil
			}
		}
	}
	return s, 0, nil
}

func (Local) Hardcopy(id string, window int, scrollback bool) ([]string, error) {
	if scrollback {
		return screen.Hardcopy(id, window)
	}
	return screen.Visible(id, window)
}

func (Local) Snapshot(id string, window int) ([]string, error) {
	return screen.Snapshot(id, window)
}

func (Local) Stuff(id string, window int, text string, enter bool) error {
	return screen.Stuff(id, window, text, enter)
}

func (Local) ToggleMouse(id string, window int) (bool, error) {
	return screen.ToggleMouse(id, window)
}

func (Local) ReadDialog(id string, window int) (answer.Dialog, error) {
	return answer.Read(id, window)
}

func (Local) SendChoice(id string, window, n int, label, fingerprint string) error {
	return answer.Send(id, window, n, label, fingerprint)
}

func (Local) SendText(id string, window, n int, label, fingerprint, text string) error {
	return answer.SendText(id, window, n, label, fingerprint, text)
}

func (Local) Start(dir, command string, size Size) (screen.Session, error) {
	return startAgent(dir, command, size)
}

func (Local) StartShell(dir string, size Size) (screen.Session, error) {
	return startShell(dir, size)
}

func (Local) CompleteDir(prefix string) ([]string, error) {
	return completeDir(prefix)
}

// maxHistory is how many events History returns.
const maxHistory = 2000

func (Local) History(id string) ([]state.Event, error) {
	store, err := state.Open("")
	if err != nil {
		return nil, err
	}
	return store.Events(id, maxHistory)
}

func (Local) AttachCmd(id string) *exec.Cmd {
	args := screen.AttachArgs(id)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = screen.AttachEnv()
	return cmd
}

func (Local) Close() error { return nil }
