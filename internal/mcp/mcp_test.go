package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

// client runs a server on pipes and talks to it line by line.
type client struct {
	t    *testing.T
	in   *io.PipeWriter
	out  *bufio.Scanner
	done chan error
}

func start(t *testing.T, s *Server) *client {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	c := &client{t: t, in: inW, out: bufio.NewScanner(outR), done: make(chan error, 1)}
	go func() {
		c.done <- s.Serve(context.Background(), inR, outW)
		outW.Close()
	}()
	t.Cleanup(func() { inW.Close() })
	return c
}

func (c *client) send(line string) {
	c.t.Helper()
	if _, err := io.WriteString(c.in, line+"\n"); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) recv() map[string]any {
	c.t.Helper()
	got := make(chan map[string]any, 1)
	go func() {
		if !c.out.Scan() {
			got <- nil
			return
		}
		var m map[string]any
		json.Unmarshal(c.out.Bytes(), &m)
		got <- m
	}()
	select {
	case m := <-got:
		return m
	case <-time.After(5 * time.Second):
		c.t.Fatal("no response")
		return nil
	}
}

func errCode(m map[string]any) int {
	e, _ := m["error"].(map[string]any)
	f, _ := e["code"].(float64)
	return int(f)
}

func testServer(blocked chan struct{}, cancelled chan struct{}) *Server {
	return &Server{
		Name: "test", Version: "1", Instructions: "be nice",
		Tools: []Tool{
			{Name: "echo", Description: "echo", InputSchema: Schema(map[string]any{"text": map[string]any{"type": "string"}}, "text"),
				Handler: func(_ context.Context, args json.RawMessage) (Result, error) {
					var a struct{ Text string }
					json.Unmarshal(args, &a)
					if a.Text == "fail" {
						return Result{}, Errorf("cannot %s", a.Text)
					}
					if a.Text == "panic" {
						panic("boom")
					}
					return Result{Text: a.Text, Structured: map[string]any{"text": a.Text}}, nil
				}},
			{Name: "block", Description: "waits", InputSchema: Schema(nil),
				Handler: func(ctx context.Context, _ json.RawMessage) (Result, error) {
					close(blocked)
					<-ctx.Done()
					close(cancelled)
					return Result{Text: "late"}, nil
				}},
		},
	}
}

func TestHandshakeAndErrors(t *testing.T) {
	c := start(t, testServer(make(chan struct{}), make(chan struct{})))

	c.send(`{"jsonrpc":"2.0","id":"d","method":"server/discover","params":{}}`)
	if m := c.recv(); errCode(m) != codeNoMethod || m["id"] != "d" {
		t.Errorf("server/discover: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"x","version":"1"}}}`)
	m := c.recv()
	res, _ := m["result"].(map[string]any)
	if res["protocolVersion"] != "2025-06-18" || res["instructions"] != "be nice" {
		t.Errorf("initialize: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2099-01-01"}}`)
	if res, _ := c.recv()["result"].(map[string]any); res["protocolVersion"] != "2025-11-25" {
		t.Errorf("unknown version answered with %v", res["protocolVersion"])
	}
	c.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	c.send(`{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if m := c.recv(); m["id"] != float64(2) || m["error"] != nil {
		t.Errorf("ping: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`)
	tools, _ := c.recv()["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 2 {
		t.Errorf("tools/list: %v", tools)
	}
	c.send(`not json`)
	if m := c.recv(); errCode(m) != codeParse {
		t.Errorf("invalid JSON: %v", m)
	}
	c.send(`[{"jsonrpc":"2.0","id":4,"method":"ping"}]`)
	if m := c.recv(); errCode(m) != codeInvalidRequest {
		t.Errorf("batch: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","id":5,"method":"resources/list"}`)
	if m := c.recv(); errCode(m) != codeNoMethod {
		t.Errorf("unknown method: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"nope"}}`)
	if m := c.recv(); errCode(m) != codeInvalidParams {
		t.Errorf("unknown tool: %v", m)
	}
}

func TestToolCalls(t *testing.T) {
	c := start(t, testServer(make(chan struct{}), make(chan struct{})))
	c.send(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi\nthere"}}}`)
	res, _ := c.recv()["result"].(map[string]any)
	content, _ := res["content"].([]any)
	if len(content) != 1 || content[0].(map[string]any)["text"] != "hi\nthere" || res["isError"] != nil || res["structuredContent"] == nil {
		t.Errorf("echo: %v", res)
	}
	c.send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"text":"fail"}}}`)
	res, _ = c.recv()["result"].(map[string]any)
	if res["isError"] != true || !strings.Contains(res["content"].([]any)[0].(map[string]any)["text"].(string), "cannot fail") {
		t.Errorf("tool error: %v", res)
	}
	c.send(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"panic"}}}`)
	if m := c.recv(); errCode(m) != codeInternal {
		t.Errorf("panic: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","id":4,"method":"ping"}`)
	if m := c.recv(); m["id"] != float64(4) {
		t.Errorf("server did not survive the panic: %v", m)
	}
}

func TestCancellationAndEndOfInput(t *testing.T) {
	blocked, cancelled := make(chan struct{}), make(chan struct{})
	c := start(t, testServer(blocked, cancelled))
	c.send(`{"jsonrpc":"2.0","id":"w","method":"tools/call","params":{"name":"block"}}`)
	<-blocked
	c.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"w","reason":"user"}}`)
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the call was not cancelled")
	}
	// The cancelled call gets no response; the next answer is for the ping.
	c.send(`{"jsonrpc":"2.0","id":7,"method":"ping"}`)
	if m := c.recv(); m["id"] != float64(7) {
		t.Errorf("after cancelling: %v", m)
	}

	blocked2, cancelled2 := make(chan struct{}), make(chan struct{})
	c2 := start(t, testServer(blocked2, cancelled2))
	c2.send(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"block"}}`)
	<-blocked2
	c2.in.Close()
	select {
	case <-cancelled2:
	case <-time.After(5 * time.Second):
		t.Fatal("the end of input did not cancel the call")
	}
	select {
	case <-c2.done:
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return at the end of input")
	}
}

func TestSchemaWithoutPropertiesIsAnObject(t *testing.T) {
	var s map[string]any
	json.Unmarshal(Schema(nil), &s)
	if props, ok := s["properties"].(map[string]any); !ok || len(props) != 0 || s["type"] != "object" {
		t.Errorf("schema %v", s)
	}
}

// Notifications get no answer, even for methods that answer requests (JSON-RPC 2.0, 4.1).
func TestNotificationsGetNoAnswer(t *testing.T) {
	c := start(t, testServer(make(chan struct{}), make(chan struct{})))
	c.send(`{"jsonrpc":"2.0","method":"tools/list"}`)
	c.send(`{"jsonrpc":"2.0","method":"initialize","params":{}}`)
	c.send(`{"jsonrpc":"2.0","id":null,"method":"tools/call","params":{"name":"echo","arguments":{"text":"x"}}}`)
	c.send(`{"jsonrpc":"2.0","id":9,"method":"ping"}`)
	if m := c.recv(); m["id"] != float64(9) {
		t.Errorf("a notification was answered: %v", m)
	}
}

// A second call with the id of one still running is refused, and cancelling still reaches the
// first one.
func TestDuplicateIDIsRefused(t *testing.T) {
	blocked, cancelled := make(chan struct{}), make(chan struct{})
	c := start(t, testServer(blocked, cancelled))
	c.send(`{"jsonrpc":"2.0","id":"w","method":"tools/call","params":{"name":"block"}}`)
	<-blocked
	c.send(`{"jsonrpc":"2.0","id":"w","method":"tools/call","params":{"name":"echo","arguments":{"text":"x"}}}`)
	if m := c.recv(); errCode(m) != codeInvalidRequest || m["id"] != "w" {
		t.Errorf("duplicate id: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"w"}}`)
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the first call can no longer be cancelled")
	}
}

// One line that is too long is refused, and the server goes on: the agent keeps its tools.
func TestTooLongLineIsRefused(t *testing.T) {
	c := start(t, testServer(make(chan struct{}), make(chan struct{})))
	long := `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"x":"` + strings.Repeat("x", maxLine) + `"}}` + "\n"
	go io.WriteString(c.in, long)
	if m := c.recv(); errCode(m) != codeInvalidRequest {
		t.Errorf("too long line: %v", m)
	}
	c.send(`{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if m := c.recv(); m["id"] != float64(2) {
		t.Errorf("after a too long line: %v", m)
	}
}
