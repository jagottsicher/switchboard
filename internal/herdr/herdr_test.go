package herdr

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeCore answers like a core, with what answer returns for a method. What a framed attach sends first
// is paint, in pieces of five bytes.
func fakeCore(t *testing.T, socket, paint string, answer func(method string, params map[string]any) (any, *Error)) {
	t.Helper()
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	serve := func(nc net.Conn) {
		defer nc.Close()
		c := &conn{Conn: nc, r: bufio.NewReader(nc)}
		for {
			var data []byte
			var err error
			if c.framed {
				var f frame
				if f, err = c.read(); err == nil && f.channel != 0 {
					if f.kind == frameClose {
						c.write(f.channel, frameClose, nil)
					}
					continue
				}
				data = f.data
			} else {
				data, err = c.r.ReadBytes('\n')
			}
			if err != nil {
				return
			}
			var req struct {
				ID     int            `json:"id"`
				Method string         `json:"method"`
				Params map[string]any `json:"params"`
			}
			json.Unmarshal(data, &req)
			reply := map[string]any{"jsonrpc": "2.0", "id": req.ID}
			result, e := answer(req.Method, req.Params)
			if req.Method == "hello" && result == nil && e == nil {
				result = map[string]any{"generation": 1}
			}
			if e != nil {
				reply["error"] = e
			} else {
				reply["result"] = result
			}
			out, _ := json.Marshal(reply)
			if c.framed {
				c.write(0, frameData, out)
			} else {
				nc.Write(append(out, '\n'))
			}
			if req.Method == "hello" {
				c.framed = req.Params["framed"] == true
			}
			if req.Method == "terminal.attach" {
				c.write(7, frameResize, binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(nil, 12), 3))
				for p := []byte(paint); len(p) > 0; p = p[min(5, len(p)):] {
					c.write(7, frameData, p[:min(5, len(p))])
				}
			}
		}
	}
	go func() {
		for {
			nc, err := l.Accept()
			if err != nil {
				return
			}
			go serve(nc)
		}
	}()
}

// alone gives the test directories without the cores of the user, and returns the one for sockets.
func alone(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "sbh") // the path of a socket is limited
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	dir = resolved(filepath.Join(dir, "x"))
	dir = filepath.Dir(dir)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Setenv("HC_SOCKET", "")
	t.Setenv("HC_TERMINAL_SOCKET", "")
	silent.Clear()
	run := filepath.Join(dir, "herdr-core")
	os.Mkdir(run, 0o700)
	return run
}

func TestList(t *testing.T) {
	run := alone(t)
	if list, err := List(); err != nil || len(list) != 0 {
		t.Fatalf("without a core: %v, %v", list, err)
	}
	terminals := []map[string]any{
		{"address": "t1", "state": "live", "pid": 101, "labels": map[string]string{label: "api"}, "keep": true,
			"status": map[string]any{"state": "blocked", "kind": "permission", "app": "codex", "msg": "May I?"}},
		{"address": "t2", "state": "live", "pid": 102, "labels": map[string]string{}},
		{"address": "t3", "state": "finished", "pid": 103, "labels": map[string]string{label: "old"}},
		{"address": "t4", "state": "live", "pid": nil, "labels": map[string]string{label: "lost"}},
		{"address": "box/t1", "state": "live", "pid": 105, "labels": map[string]string{label: "far"}},
	}
	fakeCore(t, filepath.Join(run, "default.sock"), "", func(method string, _ map[string]any) (any, *Error) {
		if method == "terminal.list" {
			return map[string]any{"terminals": terminals}, nil
		}
		return nil, nil
	})
	list, err := List()
	if err != nil || len(list) != 1 {
		t.Fatalf("List() = %+v, %v", list, err)
	}
	s := list[0]
	if s.ID != "101.api" || s.Backend != Backend || s.Where != "t1" || !s.Keep || s.Reported == nil || s.Reported.State != "blocked" || s.Reported.Message != "May I?" {
		t.Errorf("session: %+v %+v", s, s.Reported)
	}
	if s.Place() != "herdr-core t1" {
		t.Errorf("place: %q", s.Place())
	}
	if _, ok, err := Find("101.before-a-rename"); !ok || err != nil {
		t.Errorf("Find: %v, %v", ok, err)
	}
}

// While a core is updated, its socket is gone or refuses, but what holds its programs still listens.
func TestCoreAway(t *testing.T) {
	run := alone(t)
	l, err := net.Listen("unix", filepath.Join(run, "default.holder.1.sock"))
	if err != nil {
		t.Fatal(err)
	}
	said := make(chan int, 8)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			b, _ := io.ReadAll(c)
			said <- len(b)
		}
	}()
	if _, err := List(); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("with a holder: %v", err)
	}
	if n := <-said; n != 0 {
		t.Errorf("the holder was told %d bytes", n)
	}
	l.Close()
	if _, err := List(); err != nil {
		t.Errorf("without one: %v", err)
	}
}

func TestOtherGeneration(t *testing.T) {
	run := alone(t)
	fakeCore(t, filepath.Join(run, "default.sock"), "", func(string, map[string]any) (any, *Error) {
		return map[string]any{"generation": 2}, nil
	})
	if _, err := List(); !errors.Is(err, ErrNoAnswer) || !strings.Contains(err.Error(), "generation 2") {
		t.Errorf("%v", err)
	}
}

func TestScreen(t *testing.T) {
	run := alone(t)
	clear := "\x1b[H\x1b[2J"
	socket := filepath.Join(run, "s.sock")
	fakeCore(t, socket, clear+"old 1\r\nold \x1b[31m2\x1b[0m\r\n\n\n\n"+clear+"\x1b[32mgrün\x1b[0m\r\n> x\x1b[?2004h\x1b[?9001l",
		func(method string, _ map[string]any) (any, *Error) {
			return map[string]any{"generation": 1, "channel": 7, "resize_notifications": true}, nil
		})
	term := Terminal{Socket: socket, Address: "t1", Cols: 80, Rows: 24}
	if got, err := term.Snapshot(); err != nil || len(got) != 3 || !strings.Contains(got[0], "\x1b[38;5;2m") {
		t.Errorf("Snapshot() = %q, %v", got, err)
	}
	if got, err := term.Visible(); err != nil || !slices.Equal(got, []string{"grün", "> x", ""}) {
		t.Errorf("Visible() = %q, %v", got, err)
	}
	if got, err := term.Hardcopy(); err != nil || !slices.Equal(got, []string{"old 1", "old 2", "grün", "> x", ""}) {
		t.Errorf("Hardcopy() = %q, %v", got, err)
	}
	p, _ := term.look(0)
	if !p.mode("2004") || p.mode("1") {
		t.Error("the modes are wrong")
	}
}

func TestKeys(t *testing.T) {
	for in, want := range map[string][]string{
		"1": {"1"}, "\x1b[B\r": {"down", "enter"}, "\x1b": {"esc"}, "\x03": {"ctrl+c"}, "\x1b[Z": {"shift+tab"}, "y\t": {"y", "tab"},
		"A": nil, "ü": nil, "\x1b[15~": nil, "a long text": nil,
	} {
		if got := keys(in); !slices.Equal(got, want) {
			t.Errorf("keys(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestType(t *testing.T) {
	orig := call
	t.Cleanup(func() { call = orig })
	var got []string
	var fail error
	call = func(_, method string, params, _ any) error {
		b, _ := json.Marshal(params)
		got = append(got, method+" "+string(b))
		return fail
	}
	term := Terminal{Address: "t1"}
	term.Type("hello\nyou", true, nil)
	term.Type("", true, nil)
	term.Type("2", false, nil)
	term.Type("", false, nil)
	want := []string{`terminal.send {"force":true,"terminal":"t1","text":"hello\nyou"}`, `terminal.keys {"keys":["enter"],"terminal":"t1"}`,
		`terminal.keys {"keys":["2"],"terminal":"t1"}`}
	if !slices.Equal(got, want) {
		t.Errorf("calls:\n%s", strings.Join(got, "\n"))
	}
	fail = os.ErrDeadlineExceeded
	if err := term.Type("x", true, nil); !errors.Is(err, ErrTaken) {
		t.Errorf("held back: %v", err)
	}
}

// A core that hangs is not asked again at once: each look at the list would wait for it.
func TestSilentCore(t *testing.T) {
	run := alone(t)
	old := listTimeout
	listTimeout = 200 * time.Millisecond
	t.Cleanup(func() { listTimeout = old; silent.Clear() })
	l, err := net.Listen("unix", filepath.Join(run, "default.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for n := range 2 {
		start := time.Now()
		if _, err := List(); !errors.Is(err, ErrNoAnswer) {
			t.Errorf("look %d: %v", n, err)
		}
		if d := time.Since(start); n == 1 && d > 100*time.Millisecond {
			t.Errorf("waited %s again", d)
		}
	}
}
