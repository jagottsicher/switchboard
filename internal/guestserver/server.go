// Package guestserver is the SSH server through which guests reach the sessions shared with
// them (`switchboard serve --ssh`).
//
// It is a server of its own, on its own port and with its own host key; the system sshd is not
// involved, and guests get no shell. Each guest session runs the overview of package tui in a
// pseudo terminal of its own, showing this machine as package guests lets the guest see it.
//
// A guest is known by a public key alone, and the server only offers what the overview needs:
// public key authentication, session channels with a terminal, and window size changes.
// Commands, subsystems such as sftp, port forwarding and agent forwarding are refused.
package guestserver

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/creack/pty"
	"github.com/muesli/termenv"
	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/conffile"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/safetext"
	"github.com/jagottsicher/switchboard/internal/tui"
)

// Limits of the server. Swappable for tests.
var (
	// handshakeTimeout is how long a connection may take to authenticate.
	handshakeTimeout = 10 * time.Second
	// maxPending limits the connections that have not authenticated yet. When it is reached, the
	// oldest of them is dropped for the new one, so that connections which never authenticate
	// cannot keep guests out.
	maxPending = 16
	// maxConns limits the authenticated connections at the same time.
	maxConns = 64
	// maxSessions limits the guest sessions of one connection.
	maxSessions = 4
	// keepaliveEvery is how often the server checks that a guest's client is still there.
	keepaliveEvery = 15 * time.Second
	// enforceEvery is how often changes of guests.toml are applied to connected guests.
	enforceEvery = time.Second
)

// Options configure a server.
type Options struct {
	// HostKey is the path of the host key; it is created on first start.
	HostKey string
	// GuestsFile is the path of guests.toml.
	GuestsFile string
	// StateDir is the state directory, for the audit log and the presence files.
	StateDir string
	// Local is this machine.
	Local host.Host
	// Name is the name of this machine shown to guests.
	Name string
	// Log receives what the server reports for its operator.
	Log *log.Logger
	// Chat is the chat of this machine, offered to guests; nil offers none.
	Chat *chat.Store
	// Owner is the name of the owner in the chat. A guest of the same name gets no chat, so
	// that nobody can write under the owner's name.
	Owner string
}

// Server is the SSH server for guests.
type Server struct {
	opts    Options
	signer  ssh.Signer
	watcher *guests.Watcher
	audit   *guests.Log
	config  *ssh.ServerConfig

	slots chan struct{}

	mu       sync.Mutex
	conns    map[net.Conn]bool
	pending  []net.Conn          // connections that have not authenticated yet, oldest first
	attempts map[string][]string // fingerprints offered per connection during authentication
	nextConn int
	closed   bool
}

// New returns a server, creating the host key if it does not exist yet.
func New(opts Options) (*Server, error) {
	if opts.Log == nil {
		opts.Log = log.New(io.Discard, "", 0)
	}
	signer, err := LoadHostKey(opts.HostKey)
	if err != nil {
		return nil, err
	}
	s := &Server{
		opts:     opts,
		signer:   signer,
		watcher:  guests.NewWatcher(opts.GuestsFile),
		audit:    guests.OpenLog(opts.StateDir),
		slots:    make(chan struct{}, maxConns),
		conns:    map[net.Conn]bool{},
		attempts: map[string][]string{},
	}
	if _, err := s.watcher.Current(); err != nil {
		return nil, err
	}
	s.audit.OnError = func(err error) { opts.Log.Print(err) }
	s.config = &ssh.ServerConfig{
		PublicKeyCallback: s.publicKey,
		MaxAuthTries:      6,
		ServerVersion:     "SSH-2.0-switchboard",
	}
	s.config.AddHostKey(signer)
	// Every guest has a terminal that shows 256 colors; the styles of the overview are rendered
	// for that, whatever the terminal of this process is.
	lipgloss.SetColorProfile(termenv.ANSI256)
	lipgloss.SetHasDarkBackground(true)
	return s, nil
}

// Fingerprint returns the SHA256 fingerprint of the host key, which guests see when they first
// connect.
func (s *Server) Fingerprint() string { return ssh.FingerprintSHA256(s.signer.PublicKey()) }

// LoadHostKey reads the ed25519 host key at path, or creates it there with mode 0600.
func LoadHostKey(path string) (ssh.Signer, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		data, err = createHostKey(path)
	}
	if err != nil {
		return nil, err
	}
	// Whoever can read the key can pose as this server; whoever owns it can replace it.
	if info, err := os.Stat(path); err == nil {
		switch {
		case info.Mode().Perm()&0o077 != 0:
			return nil, fmt.Errorf("%s may be read by other users; run chmod 600 on it", path)
		case !conffile.OwnedByUser(info):
			return nil, fmt.Errorf("%s belongs to another user; remove it, and a new key is made", path)
		}
	}
	signer, err := ssh.ParsePrivateKey(data)
	if err != nil {
		return nil, fmt.Errorf("reading the host key %s: %w", path, err)
	}
	return signer, nil
}

func createHostKey(path string) ([]byte, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	block, err := ssh.MarshalPrivateKey(priv, "switchboard host key")
	if err != nil {
		return nil, err
	}
	data := pem.EncodeToMemory(block)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return nil, err
	}
	return data, f.Close()
}

// publicKey lets in the owners of keys in guests.toml. The guest is passed on in the
// permissions, which the server reads after the handshake: the callback also runs for keys a
// client only offers without proving that it holds them.
func (s *Server) publicKey(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
	fp := ssh.FingerprintSHA256(key)
	s.mu.Lock()
	addr := meta.RemoteAddr().String()
	if a := s.attempts[addr]; len(a) < 8 && !slices.Contains(a, fp) {
		s.attempts[addr] = append(a, fp)
	}
	s.mu.Unlock()
	f, err := s.watcher.Current()
	if err != nil {
		return nil, errors.New("guests are not available")
	}
	name, ok := f.GuestForKey(fp)
	if !ok {
		return nil, errors.New("unknown key")
	}
	return &ssh.Permissions{Extensions: map[string]string{"guest": name, "key": fp}}, nil
}

// Serve accepts connections on l until ctx is done or l fails.
func (s *Server) Serve(ctx context.Context, l net.Listener) error {
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	s.audit.Add(guests.Entry{Event: guests.EventServer, Addr: l.Addr().String(), Detail: "started"})
	defer s.audit.Add(guests.Entry{Event: guests.EventServer, Addr: l.Addr().String(), Detail: "stopped"})
	var wg sync.WaitGroup
	defer wg.Wait()
	defer s.closeAll()
	backoff := time.Duration(0)
	for {
		conn, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			// Running out of file descriptors and the like pass; the server goes on.
			backoff = min(max(2*backoff, 5*time.Millisecond), time.Second)
			s.opts.Log.Printf("accepting a connection: %v; trying again in %v", err, backoff)
			time.Sleep(backoff)
			continue
		}
		backoff = 0
		if !s.track(conn) {
			conn.Close()
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer s.untrack(conn)
			defer func() {
				if r := recover(); r != nil {
					s.opts.Log.Printf("%s: internal error: %v", conn.RemoteAddr(), r)
				}
			}()
			s.handle(ctx, conn)
		}()
	}
}

// track registers a new connection as pending authentication, dropping the oldest pending one
// if there are too many.
func (s *Server) track(c net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	if len(s.pending) >= maxPending {
		oldest := s.pending[0]
		s.pending = s.pending[1:]
		s.opts.Log.Printf("%s: too many connections waiting to authenticate, dropped", oldest.RemoteAddr())
		oldest.Close()
	}
	s.pending = append(s.pending, c)
	s.conns[c] = true
	return true
}

// authenticated moves a connection from the pending ones to the guests, if there is room.
func (s *Server) authenticated(c net.Conn) bool {
	s.unpend(c)
	select {
	case s.slots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *Server) unpend(c net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.pending {
		if p == c {
			s.pending = append(s.pending[:i:i], s.pending[i+1:]...)
			return
		}
	}
}

func (s *Server) untrack(c net.Conn) {
	c.Close()
	s.unpend(c)
	s.mu.Lock()
	delete(s.conns, c)
	s.mu.Unlock()
}

func (s *Server) closeAll() {
	s.mu.Lock()
	s.closed = true
	for c := range s.conns {
		c.Close()
	}
	s.mu.Unlock()
}

// conn is an authenticated connection of a guest.
type conn struct {
	guest, key, addr string
	ssh              *ssh.ServerConn
}

func (s *Server) handle(ctx context.Context, nc net.Conn) {
	addr := nc.RemoteAddr().String()
	nc.SetDeadline(time.Now().Add(handshakeTimeout))
	sconn, chans, reqs, err := ssh.NewServerConn(nc, s.config)
	s.mu.Lock()
	keys := s.attempts[addr]
	delete(s.attempts, addr)
	s.mu.Unlock()
	if err != nil {
		s.rejected(addr, keys, err)
		return
	}
	if !s.authenticated(nc) {
		s.opts.Log.Printf("%s: too many guests connected, closed", addr)
		sconn.Close()
		return
	}
	defer func() { <-s.slots }()
	nc.SetDeadline(time.Time{})
	defer sconn.Close()
	c := &conn{guest: sconn.Permissions.Extensions["guest"], key: sconn.Permissions.Extensions["key"], addr: addr, ssh: sconn}
	if c.guest == "" || c.key == "" {
		return
	}
	s.audit.Add(guests.Entry{Event: guests.EventConnect, Guest: c.guest, Key: c.key, Addr: addr,
		Detail: "client " + shorten(string(sconn.ClientVersion()))})
	s.opts.Log.Printf("%s connected from %s", c.guest, addr)
	start := time.Now()
	defer func() {
		s.audit.Add(guests.Entry{Event: guests.EventDisconnect, Guest: c.guest, Key: c.key, Addr: addr,
			Detail: time.Since(start).Round(time.Second).String()})
		s.opts.Log.Printf("%s disconnected (%s)", c.guest, addr)
	}()

	// Global requests such as port forwarding are all refused.
	go ssh.DiscardRequests(reqs)
	stopKeepalive := make(chan struct{})
	defer close(stopKeepalive)
	go s.keepalive(sconn, keepaliveEvery, stopKeepalive)

	// A connection without a running overview, such as ssh -N or a client between two sessions,
	// is checked here; the overviews check themselves and tell the guest why they end.
	var active atomic.Int32
	watchDone := make(chan struct{})
	defer close(watchDone)
	go s.watchConn(c, &active, enforceEvery, watchDone)

	sem := make(chan struct{}, maxSessions)
	var wg sync.WaitGroup
	defer wg.Wait()
	for nch := range chans {
		if nch.ChannelType() != "session" {
			s.refused(c, "channel "+nch.ChannelType())
			nch.Reject(ssh.Prohibited, "this server only offers the Switchboard overview")
			continue
		}
		select {
		case sem <- struct{}{}:
		default:
			nch.Reject(ssh.ResourceShortage, "too many sessions on this connection")
			continue
		}
		ch, chReqs, err := nch.Accept()
		if err != nil {
			<-sem
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					s.opts.Log.Printf("%s: internal error: %v", c.guest, r)
				}
			}()
			active.Add(1)
			defer active.Add(-1)
			s.session(ctx, c, ch, chReqs)
		}()
	}
}

// watchConn closes the connection of a guest who was removed, or whose key was, while no
// overview of the connection runs.
func (s *Server) watchConn(c *conn, active *atomic.Int32, every time.Duration, done <-chan struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
		}
		f, err := s.watcher.Current()
		if err == nil {
			if name, ok := f.GuestForKey(c.key); ok && name == c.guest {
				continue
			}
			err = guests.ErrGone
		}
		if active.Load() > 0 {
			continue
		}
		s.audit.Add(guests.Entry{Event: guests.EventRevoked, Guest: c.guest, Key: c.key, Addr: c.addr, Detail: err.Error()})
		c.ssh.Close()
		return
	}
}

// rejected records a connection that did not authenticate. Connections that never offered a
// key, such as port scans, only go to the operator's log.
func (s *Server) rejected(addr string, keys []string, err error) {
	s.opts.Log.Printf("%s: not let in: %v", addr, err)
	if len(keys) > 0 {
		s.audit.Add(guests.Entry{Event: guests.EventRejected, Addr: addr, Detail: "keys " + strings.Join(keys, ", ")})
	}
}

func (s *Server) refused(c *conn, what string) {
	s.audit.Add(guests.Entry{Event: guests.EventRefused, Guest: c.guest, Key: c.key, Addr: c.addr, Detail: what})
}

// keepalive closes the connection when the client stops answering, so that guests whose
// network went away do not stay listed as connected.
func (s *Server) keepalive(sconn *ssh.ServerConn, every time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		done := make(chan error, 1)
		go func() {
			_, _, err := sconn.SendRequest("keepalive@openssh.com", true, nil)
			done <- err
		}()
		select {
		case err := <-done:
			if err != nil {
				sconn.Close()
				return
			}
		case <-time.After(3 * every):
			sconn.Close()
			return
		}
	}
}

// validTerm matches terminal names that are safe to put into the environment.
var validTerm = regexp.MustCompile(`^[A-Za-z0-9._+-]{1,64}$`)

type winsize struct{ cols, rows int }

// session serves one session channel: it waits for a terminal and a shell request and runs the
// overview for the guest until the guest quits or leaves.
func (s *Server) session(ctx context.Context, c *conn, ch ssh.Channel, reqs <-chan *ssh.Request) {
	defer ch.Close()
	var (
		term    string
		size    winsize
		hasPty  bool
		running *guestSession
		exited  = make(chan struct{})
	)
	finish := func(msg string, status uint32) {
		if msg != "" {
			io.WriteString(ch.Stderr(), msg+"\r\n")
		}
		ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{status}))
		ch.Close()
	}
	for req := range reqs {
		switch req.Type {
		case "pty-req":
			var p struct {
				Term          string
				Cols, Rows    uint32
				Width, Height uint32
				Modes         string
			}
			if running != nil || ssh.Unmarshal(req.Payload, &p) != nil {
				req.Reply(false, nil)
				continue
			}
			term, size, hasPty = p.Term, clampSize(p.Cols, p.Rows), true
			if !validTerm.MatchString(term) {
				term = "xterm-256color"
			}
			req.Reply(true, nil)
		case "window-change":
			var p struct{ Cols, Rows, Width, Height uint32 }
			if ssh.Unmarshal(req.Payload, &p) == nil {
				size = clampSize(p.Cols, p.Rows)
				if running != nil {
					running.resize(size)
				}
			}
			if req.WantReply {
				req.Reply(true, nil)
			}
		case "shell":
			if running != nil {
				req.Reply(false, nil)
				continue
			}
			req.Reply(true, nil)
			if !hasPty {
				s.refused(c, "session without a terminal")
				finish("switchboard: this server shows the overview and needs a terminal; connect with ssh -t.", 1)
				continue
			}
			gs, err := s.start(c, ch, term, size)
			if err != nil {
				s.opts.Log.Printf("%s: starting the overview: %v", c.guest, err)
				finish("switchboard: the overview could not be started.", 1)
				continue
			}
			running = gs
			go func() {
				defer close(exited)
				msg, status, gone := gs.wait(ctx)
				finish(msg, status)
				if gone {
					// The guest was removed: the message is out, now the whole connection ends.
					c.ssh.Close()
				}
			}()
		case "exec":
			var p struct{ Command string }
			ssh.Unmarshal(req.Payload, &p)
			s.refused(c, "command "+shorten(p.Command))
			req.Reply(true, nil)
			finish("switchboard: this server only shows the overview; connect without a command.", 1)
		case "subsystem":
			var p struct{ Name string }
			ssh.Unmarshal(req.Payload, &p)
			s.refused(c, "subsystem "+shorten(p.Name))
			req.Reply(false, nil)
		default:
			// env, x11-req, auth-agent-req@openssh.com, signal and anything else.
			if req.WantReply {
				req.Reply(false, nil)
			}
		}
	}
	// The channel is gone. The overview ends too, and the server waits for that, so that no guest
	// session outlives the server.
	if running != nil {
		running.stop()
		select {
		case <-exited:
		case <-time.After(10 * time.Second):
			s.opts.Log.Printf("%s: the overview did not end", c.guest)
		}
	}
}

func shorten(s string) string { return safetext.Clip(safetext.Line(s), 80) }

func clampSize(cols, rows uint32) winsize {
	return winsize{cols: int(min(max(cols, 20), 1000)), rows: int(min(max(rows, 5), 1000))}
}

// guestSession is the overview running for one session channel of a guest.
type guestSession struct {
	server *Server
	conn   *conn
	ch     ssh.Channel
	ptmx   *os.File
	tty    *os.File
	prog   *tea.Program
	host   *guests.Host
	file   string // presence file
	done   chan struct{}
	// sized is signalled when the guest's window changed; size holds the latest size.
	sized chan struct{}

	mu       sync.Mutex
	presence guests.Presence
	stopped  bool
	size     winsize
}

// start runs the overview for a guest in a new pseudo terminal connected to the channel.
func (s *Server) start(c *conn, ch ssh.Channel, term string, size winsize) (*guestSession, error) {
	ptmx, tty, err := pty.Open()
	if err != nil {
		return nil, err
	}
	pty.Setsize(ptmx, &pty.Winsize{Cols: uint16(size.cols), Rows: uint16(size.rows)})
	h := guests.NewHost(s.opts.Local, s.watcher, s.audit, c.guest, c.key, c.addr)
	h.TTY, h.Term = tty, term
	s.mu.Lock()
	s.nextConn++
	n := s.nextConn
	s.mu.Unlock()
	gs := &guestSession{
		server: s, conn: c, ch: ch, ptmx: ptmx, tty: tty, host: h,
		file:  guests.PresenceFile(s.opts.StateDir, os.Getpid(), n),
		done:  make(chan struct{}),
		sized: make(chan struct{}, 1),
		size:  size,
		presence: guests.Presence{
			PID: os.Getpid(), Guest: c.guest, Addr: c.addr, Since: time.Now(),
		},
	}
	model := tui.NewGuest(tui.Guest{Name: c.guest, Server: s.opts.Name, Host: h, Report: gs.report})
	if s.opts.Chat != nil && s.opts.Owner != "" && chat.CleanName(c.guest) != s.opts.Owner {
		model.SetChat(s.opts.Chat, c.guest, chat.RoleGuest, s.opts.Owner)
	}
	guestTTY := ttyFile{File: tty, fd: tty.Fd()}
	gs.prog = tea.NewProgram(model,
		tea.WithInput(guestTTY), tea.WithOutput(guestTTY), tea.WithAltScreen(), tea.WithoutSignalHandler(),
		tea.WithEnvironment([]string{"TERM=" + term}))
	gs.writePresence()
	return gs, nil
}

// ttyFile is the guest's end of the pseudo terminal as the overview uses it. Fd returns the
// descriptor taken once at the start: os.File.Fd must not run while the file is being closed, and
// Bubble Tea calls it from goroutines of its own that may still run when the program has ended.
type ttyFile struct {
	*os.File
	fd uintptr
}

func (t ttyFile) Fd() uintptr { return t.fd }

// report is called by the overview when the guest selects a session or attaches to one.
func (g *guestSession) report(session string, attached bool) {
	g.mu.Lock()
	g.presence.Session, g.presence.Attached = guests.SessionName(session), attached
	g.mu.Unlock()
	go g.writePresence()
}

func (g *guestSession) writePresence() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.stopped {
		guests.WritePresence(g.file, g.presence)
	}
}

// resize applies a new window size of the guest. The terminal and an attached screen -x take it
// at once. The overview learns it from a goroutine of its own, because it cannot take messages
// while a guest is attached, and the requests of the channel must keep flowing then: the guest's
// keys travel on the same connection.
func (g *guestSession) resize(size winsize) {
	pty.Setsize(g.ptmx, &pty.Winsize{Cols: uint16(size.cols), Rows: uint16(size.rows)})
	g.host.Resized()
	g.mu.Lock()
	g.size = size
	g.mu.Unlock()
	select {
	case g.sized <- struct{}{}:
	default:
	}
}

// forwardSizes tells the overview the latest window size whenever it changed, dropping sizes in
// between that it had no time for.
func (g *guestSession) forwardSizes() {
	for {
		select {
		case <-g.done:
			return
		case <-g.sized:
			g.mu.Lock()
			size := g.size
			g.mu.Unlock()
			// Send returns when the overview has stopped, so this cannot hang.
			g.prog.Send(tea.WindowSizeMsg{Width: size.cols, Height: size.rows})
		}
	}
}

// wait runs the overview and connects it to the channel until the guest quits, the guest's
// client goes away, the guest loses access, or the server stops. It returns a message for the
// guest and the exit status.
func (g *guestSession) wait(ctx context.Context) (msg string, status uint32, gone bool) {
	output := make(chan struct{})
	go func() {
		forward(g.ch, g.ptmx)
		close(output)
	}()
	go func() {
		io.Copy(g.ptmx, g.ch)
		// The guest's client closed its side.
		g.stop()
	}()
	var mu sync.Mutex
	go g.forwardSizes()
	every := enforceEvery
	go func() {
		enforce := time.NewTicker(every)
		heartbeat := time.NewTicker(guests.HeartbeatEvery)
		defer enforce.Stop()
		defer heartbeat.Stop()
		for {
			select {
			case <-g.done:
				return
			case <-ctx.Done():
				mu.Lock()
				msg, status = "switchboard: the server is shutting down.", 1
				mu.Unlock()
				g.stop()
				return
			case <-enforce.C:
				if err := g.host.Enforce(); err != nil {
					mu.Lock()
					msg, status, gone = "switchboard: "+guestMessage(err), 1, errors.Is(err, guests.ErrGone)
					mu.Unlock()
					g.stop()
					return
				}
			case <-heartbeat.C:
				g.writePresence()
			}
		}
	}()
	_, err := g.prog.Run()
	close(g.done)
	// A guest whose connection ended while attached is detached now.
	g.host.Close()
	if err != nil && !g.isStopped() {
		g.server.opts.Log.Printf("%s: overview: %v", g.conn.guest, err)
	}
	// Let the last output, which restores the guest's terminal, reach the guest before the
	// terminal is closed. Once the last user of the terminal's other end is gone, reading this end
	// fails, which ends the copy.
	g.tty.Close()
	select {
	case <-output:
	case <-time.After(time.Second):
	}
	g.stop()
	g.ptmx.Close()
	mu.Lock()
	defer mu.Unlock()
	return msg, status, gone
}

// forward copies from src to dst. When dst fails, because the guest's connection broke off, it goes
// on reading src: a terminal that nobody reads blocks the overview, which could then not end.
func forward(dst io.Writer, src io.Reader) {
	if _, err := io.Copy(dst, src); err != nil {
		io.Copy(io.Discard, src)
	}
}

func guestMessage(err error) string {
	if errors.Is(err, guests.ErrGone) {
		return "you are no longer a guest here."
	}
	return "guest access is not available right now."
}

// stop ends the overview, for instance because the channel was closed. It does not wait.
func (g *guestSession) stop() {
	g.mu.Lock()
	if g.stopped {
		g.mu.Unlock()
		return
	}
	g.stopped = true
	g.mu.Unlock()
	os.Remove(g.file)
	// An attached guest is detached first, because the overview waits for screen -x. Then the
	// overview is asked to quit, which lets it finish reading its input; only if it does not, it is
	// killed. The pseudo terminal is closed once the overview has ended.
	g.host.EndAttach()
	go g.prog.Quit()
	go func() {
		select {
		case <-g.done:
		case <-time.After(2 * time.Second):
			g.host.EndAttach()
			g.prog.Kill()
		}
	}()
}

func (g *guestSession) isStopped() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.stopped
}
