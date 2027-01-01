// Package herdr reads and controls terminals of herdr-core that run agents, the way package tmux does
// for panes of tmux. A terminal takes the place of a session: its ID is "<pid>.<name>" as well, with
// the PID of the program that herdr-core started in it.
//
// It talks to the socket of a core that runs. The command hc would start a core if there is none, and
// with it bring back terminals, only because somebody looked at a list.
//
// Only terminals with the label switchboard.name count. One is labeled when switchboard starts an
// agent in it, when an agent in it reports, or when its program tells its status to herdr-core or is
// recognized on its screen.
package herdr

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// generation is the version of the protocol this package speaks.
const generation = 1

var (
	// callTimeout bounds a call, listTimeout the list: a core asks the machines that were added to it
	// for theirs, for up to three seconds.
	callTimeout = 10 * time.Second
	listTimeout = 4 * time.Second
	// sendTimeout bounds typing. herdr-core waits while a person types into the same terminal.
	sendTimeout = 15 * time.Second
)

// ErrNoAnswer says that a core does not answer although its programs run on, so that nothing is known
// about them. It is so for some seconds while a core is updated.
var ErrNoAnswer = errors.New("herdr-core did not answer")

// errNotRunning says that there is no core at a socket.
var errNotRunning = errors.New("herdr-core is not running")

// Error is what a core answers instead of a result.
type Error struct {
	Message string `json:"message"`
	Data    struct {
		Kind string `json:"kind"`
		Hint string `json:"hint"`
	} `json:"data"`
}

func (e *Error) Error() string { return "herdr-core: " + e.Message }

// isKind reports whether err is an answer of a core of the given kind.
func isKind(err error, kind string) bool {
	var e *Error
	return errors.As(err, &e) && e.Data.Kind == kind
}

// Frames of a connection in framed mode: the number of the channel, the kind and the length.
const (
	frameData   = 0
	frameCredit = 1
	frameClose  = 2
	frameResize = 3
	frameHead   = 9
	maxFrame    = 16 << 20
)

// conn is a connection to a core.
type conn struct {
	net.Conn
	r      *bufio.Reader
	framed bool
	id     int
	queue  []frame // what arrived for other channels while a call waited for its answer
}

type frame struct {
	channel uint32
	kind    byte
	data    []byte
}

type message struct {
	ID     *int            `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *Error          `json:"error"`
}

// dial connects to the core at socket and says hello.
func dial(socket string, framed bool, limit time.Duration) (*conn, error) {
	nc, err := net.DialTimeout("unix", socket, limit)
	if err != nil {
		if holderRuns(socket) {
			return nil, ErrNoAnswer
		}
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ENOTSOCK) {
			return nil, errNotRunning
		}
		return nil, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	c := &conn{Conn: nc, r: bufio.NewReaderSize(nc, 64<<10)}
	nc.SetDeadline(time.Now().Add(limit))
	var hello struct {
		Generation int `json:"generation"`
	}
	if err := c.call("hello", map[string]any{"framed": framed}, &hello); err != nil {
		nc.Close()
		return nil, err
	}
	if hello.Generation != generation {
		nc.Close()
		return nil, fmt.Errorf("%w in a way this version of switchboard knows: it speaks generation %d of its protocol, not %d",
			ErrNoAnswer, hello.Generation, generation)
	}
	c.framed = framed
	return c, nil
}

// holderRuns reports whether a process that holds the programs of the core at socket runs. It closes
// the connection without a word: a holder that is greeted takes the caller for its core.
func holderRuns(socket string) bool {
	holders, _ := filepath.Glob(strings.TrimSuffix(socket, ".sock") + ".holder*.sock")
	return slices.ContainsFunc(holders, func(h string) bool {
		c, err := net.DialTimeout("unix", h, time.Second)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
}

// call calls method and stores its result in out.
func (c *conn) call(method string, params, out any) error {
	c.id++
	data, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": params})
	if err != nil {
		return err
	}
	if c.framed {
		err = c.write(0, frameData, data)
	} else {
		_, err = c.Write(append(data, '\n'))
	}
	for err == nil {
		var line []byte
		if c.framed {
			var f frame
			if f, err = c.read(); err != nil {
				break
			}
			if f.channel != 0 {
				c.queue = append(c.queue, f)
				continue
			}
			line = f.data
		} else if line, err = c.r.ReadBytes('\n'); err != nil {
			break
		}
		var m message
		if err = json.Unmarshal(line, &m); err != nil || m.ID == nil || *m.ID != c.id {
			continue // a notification
		}
		if m.Error != nil {
			return m.Error
		}
		if out == nil {
			return nil
		}
		return json.Unmarshal(m.Result, out)
	}
	return fmt.Errorf("%w to %s: %w", ErrNoAnswer, method, err)
}

// write sends a frame.
func (c *conn) write(channel uint32, kind byte, data []byte) error {
	head := make([]byte, frameHead, frameHead+len(data))
	binary.LittleEndian.PutUint32(head, channel)
	head[4] = kind
	binary.LittleEndian.PutUint32(head[5:], uint32(len(data)))
	_, err := c.Write(append(head, data...))
	return err
}

// read returns the next frame from the connection.
func (c *conn) read() (frame, error) {
	var head [frameHead]byte
	if _, err := io.ReadFull(c.r, head[:]); err != nil {
		return frame{}, err
	}
	n := binary.LittleEndian.Uint32(head[5:])
	if n > maxFrame {
		return frame{}, fmt.Errorf("a frame of %d bytes", n)
	}
	f := frame{channel: binary.LittleEndian.Uint32(head[:]), kind: head[4], data: make([]byte, n)}
	_, err := io.ReadFull(c.r, f.data)
	return f, err
}

// next returns the next frame of channel, and lets the core send as much again.
func (c *conn) next(channel uint32) (frame, error) {
	for {
		var f frame
		if len(c.queue) > 0 {
			f, c.queue = c.queue[0], c.queue[1:]
		} else {
			var err error
			if f, err = c.read(); err != nil {
				return f, err
			}
		}
		if f.channel != channel {
			continue
		}
		if f.kind == frameData {
			if err := c.write(channel, frameCredit, binary.LittleEndian.AppendUint32(nil, uint32(len(f.data)))); err != nil {
				return f, err
			}
		}
		return f, nil
	}
}

// call calls method of the core at socket. Swappable for tests.
var call = func(socket, method string, params, out any) error {
	limit := callTimeout
	switch method {
	case "terminal.list":
		limit = listTimeout
	case "terminal.send", "terminal.keys":
		limit = sendTimeout
	}
	c, err := dial(socket, false, limit)
	if err != nil {
		return err
	}
	// Closing also takes back what still waits to be typed.
	defer c.Close()
	return c.call(method, params, out)
}

// silent holds the cores that did not answer lately and when to ask them again, so that each look at
// the terminals does not wait for them anew.
var silent sync.Map

// Sockets returns the sockets of the cores to look at: those of all sessions of the user, and the one
// this process runs in.
func Sockets() []string {
	var out []string
	for _, v := range []string{"HC_TERMINAL_SOCKET", "HC_SOCKET"} {
		if s := os.Getenv(v); s != "" {
			out = append(out, s)
		}
	}
	for _, dir := range runtimeDirs() {
		found, _ := filepath.Glob(filepath.Join(dir, "*.sock"))
		for _, s := range found {
			if !strings.Contains(filepath.Base(s), ".holder") {
				out = append(out, s)
			}
		}
		// While a core is updated, only the sockets of its holders are there.
		held, _ := filepath.Glob(filepath.Join(dir, "*.holder*.sock"))
		for _, s := range held {
			name, _, _ := strings.Cut(filepath.Base(s), ".holder")
			out = append(out, filepath.Join(dir, name+".sock"))
		}
	}
	// A core writes where it listens into its lock file, also when it was started with other settings.
	locks, _ := filepath.Glob(filepath.Join(stateHome(), "herdr-core", "*", "core.lock"))
	for _, l := range locks {
		if data, err := os.ReadFile(l); err == nil {
			if s := strings.TrimSpace(string(data)); filepath.IsAbs(s) {
				out = append(out, s)
			}
		}
	}
	for i := range out {
		out[i] = resolved(out[i])
	}
	slices.Sort(out)
	return slices.DeleteFunc(slices.Compact(out), func(s string) bool {
		info, err := os.Stat(filepath.Dir(s))
		if err != nil {
			return true
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		return ok && int(st.Uid) != os.Getuid()
	})
}

// resolved follows the links in the directory of a socket, which may itself be gone for a moment: the
// same core must not count twice.
func resolved(socket string) string {
	if dir, err := filepath.EvalSymlinks(filepath.Dir(socket)); err == nil {
		return filepath.Join(dir, filepath.Base(socket))
	}
	return socket
}

func stateHome() string {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state")
}

// runtimeDirs returns where cores put their sockets, the place for a new one first.
func runtimeDirs() (dirs []string) {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return []string{filepath.Join(dir, "herdr-core")}
	}
	if dir := fmt.Sprintf("/run/user/%d", os.Getuid()); isDir(dir) {
		return []string{filepath.Join(dir, "herdr-core")}
	}
	dirs, _ = filepath.Glob(filepath.Join(stateHome(), "herdr-core", "*"))
	return dirs
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
