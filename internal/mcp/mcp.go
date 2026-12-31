// Package mcp is a small server for the Model Context Protocol over standard input and output,
// enough for a server that offers tools: one JSON-RPC 2.0 message per line, the initialize
// handshake, ping, tools/list, tools/call, and cancellation of running calls.
//
// It speaks the protocol revisions with the initialize handshake (2024-11-05 to 2025-11-25),
// which the agents use. A client that first asks with server/discover, the request of the
// 2026-07-28 revision, gets "method not found" at once and falls back to initialize.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
)

// Versions are the protocol revisions the server speaks, oldest first.
var Versions = []string{"2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25"}

// JSON-RPC error codes.
const (
	codeParse          = -32700
	codeInvalidRequest = -32600
	codeNoMethod       = -32601
	codeInvalidParams  = -32602
	codeInternal       = -32603
)

// Annotations describe how a tool behaves, for the client to decide about confirmations.
type Annotations struct {
	Title           string `json:"title,omitempty"`
	ReadOnlyHint    bool   `json:"readOnlyHint"`
	DestructiveHint bool   `json:"destructiveHint"`
	IdempotentHint  bool   `json:"idempotentHint"`
	OpenWorldHint   bool   `json:"openWorldHint"`
}

// Result is what a tool returns: text for the model. There is no structured data next to it on
// purpose: Claude Code then shows the model only that data and drops the text, with all it explains,
// and proxies that shorten requests replace long strings in JSON by placeholders.
type Result struct {
	Text string
}

// ToolError is an error the model should see as the result of the call, so that it can react,
// unlike a protocol error.
type ToolError struct{ Msg string }

func (e ToolError) Error() string { return e.Msg }

// Errorf returns a ToolError.
func Errorf(format string, args ...any) error { return ToolError{Msg: fmt.Sprintf(format, args...)} }

// Tool is one tool of the server.
type Tool struct {
	Name        string          `json:"name"`
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Annotations Annotations     `json:"annotations"`
	// Handler runs the call. Its context ends when the client cancels the call or goes away.
	Handler func(ctx context.Context, args json.RawMessage) (Result, error) `json:"-"`
}

// Server is an MCP server with tools.
type Server struct {
	Name, Version string
	// Instructions tell the model what the server is for.
	Instructions string
	Tools        []Tool
	// Log, if set, receives problems; standard output is reserved for the protocol.
	Log func(format string, args ...any)
}

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// maxLine is the longest message the server reads.
const maxLine = 8 << 20

// Serve answers the client on in and out until in ends or ctx is done. Calls that are still
// running then are cancelled and awaited.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		writeMu sync.Mutex
		calls   sync.WaitGroup
		mu      sync.Mutex
		running = map[string]context.CancelFunc{}
	)
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	send := func(r response) {
		r.JSONRPC = "2.0"
		writeMu.Lock()
		defer writeMu.Unlock()
		if err := enc.Encode(r); err != nil && s.Log != nil {
			s.Log("writing a response: %v", err)
		}
	}
	fail := func(id json.RawMessage, code int, msg string) {
		if id == nil {
			id = json.RawMessage("null")
		}
		send(response{ID: id, Error: &rpcError{Code: code, Message: msg}})
	}
	defer calls.Wait()
	defer cancel()

	// A line that is too long is skipped and answered with an error; it must not end the server,
	// or the agent loses all tools for the rest of its session.
	type input struct {
		line    []byte
		tooLong bool
	}
	lines := make(chan input)
	var readErr error
	go func() {
		defer close(lines)
		r := bufio.NewReaderSize(in, 64<<10)
		for {
			line, tooLong, err := readLine(r, maxLine)
			if len(line) > 0 || tooLong {
				select {
				case lines <- input{line, tooLong}:
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					readErr = err
				}
				return
			}
		}
	}()
	for {
		var line []byte
		select {
		case <-ctx.Done():
			return nil
		case l, ok := <-lines:
			if !ok {
				return readErr
			}
			if l.tooLong {
				fail(nil, codeInvalidRequest, fmt.Sprintf("message longer than %d MB", maxLine>>20))
				continue
			}
			line = l.line
		}
		if len(line) == 0 {
			continue
		}
		if line[0] == '[' {
			fail(nil, codeInvalidRequest, "batches are not supported")
			continue
		}
		var m message
		if err := json.Unmarshal(line, &m); err != nil {
			fail(nil, codeParse, "invalid JSON")
			continue
		}
		if m.Method == "" {
			// A response to a request of ours; the server sends none.
			continue
		}
		isRequest := len(m.ID) > 0 && string(m.ID) != "null"
		if !isRequest && (m.Method == "initialize" || m.Method == "tools/list" || m.Method == "tools/call") {
			// A notification gets no answer, so these have nothing to do.
			continue
		}
		switch m.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			json.Unmarshal(m.Params, &p)
			version := Versions[len(Versions)-1]
			if slices.Contains(Versions, p.ProtocolVersion) {
				version = p.ProtocolVersion
			}
			send(response{ID: m.ID, Result: map[string]any{
				"protocolVersion": version,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": s.Name, "version": s.Version},
				"instructions":    s.Instructions,
			}})
		case "ping":
			if isRequest {
				send(response{ID: m.ID, Result: map[string]any{}})
			}
		case "tools/list":
			send(response{ID: m.ID, Result: map[string]any{"tools": s.Tools}})
		case "tools/call":
			var p struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			}
			if err := json.Unmarshal(m.Params, &p); err != nil {
				fail(m.ID, codeInvalidParams, "invalid parameters")
				continue
			}
			i := slices.IndexFunc(s.Tools, func(t Tool) bool { return t.Name == p.Name })
			if i < 0 {
				fail(m.ID, codeInvalidParams, fmt.Sprintf("unknown tool %q", p.Name))
				continue
			}
			if len(p.Arguments) == 0 || string(p.Arguments) == "null" {
				p.Arguments = json.RawMessage("{}")
			}
			key := string(m.ID)
			mu.Lock()
			_, busy := running[key]
			mu.Unlock()
			if busy {
				// Cancelling by this id would be ambiguous.
				fail(m.ID, codeInvalidRequest, "a request with this id is still running")
				continue
			}
			callCtx, callCancel := context.WithCancel(ctx)
			mu.Lock()
			running[key] = callCancel
			mu.Unlock()
			calls.Add(1)
			go func(tool Tool, id json.RawMessage, args json.RawMessage) {
				defer calls.Done()
				defer func() {
					mu.Lock()
					delete(running, key)
					mu.Unlock()
					callCancel()
				}()
				res, err := s.call(callCtx, tool, args)
				if callCtx.Err() != nil {
					// Cancelled by the client, which expects no response, or the server is
					// shutting down because the client went away.
					return
				}
				if err != nil {
					var te ToolError
					if errors.As(err, &te) {
						send(response{ID: id, Result: toolResult(Result{Text: te.Msg}, true)})
						return
					}
					fail(id, codeInternal, err.Error())
					return
				}
				send(response{ID: id, Result: toolResult(res, false)})
			}(s.Tools[i], m.ID, p.Arguments)
		case "notifications/cancelled":
			var p struct {
				RequestID json.RawMessage `json:"requestId"`
			}
			if json.Unmarshal(m.Params, &p) == nil {
				mu.Lock()
				if c, ok := running[string(p.RequestID)]; ok {
					c()
				}
				mu.Unlock()
			}
		default:
			if isRequest {
				fail(m.ID, codeNoMethod, fmt.Sprintf("method %q is not supported", m.Method))
			}
			// Other notifications, such as notifications/initialized, need no answer.
		}
	}
}

// call runs a tool and turns a panic into an error, so that one tool cannot end the server.
// readLine reads one line without its line break. A line longer than max is read to its end and
// dropped, and tooLong is set.
func readLine(r *bufio.Reader, max int) (line []byte, tooLong bool, err error) {
	for {
		part, err := r.ReadSlice('\n')
		if !tooLong {
			if len(line)+len(part) > max+1 {
				tooLong, line = true, nil
			} else {
				line = append(line, part...)
			}
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if tooLong {
			return nil, true, err
		}
		return bytes.TrimRight(line, "\r\n"), false, err
	}
}

func (s *Server) call(ctx context.Context, tool Tool, args json.RawMessage) (res Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("internal error in %s: %v", tool.Name, r)
		}
	}()
	return tool.Handler(ctx, args)
}

func toolResult(r Result, isError bool) map[string]any {
	out := map[string]any{"content": []map[string]any{{"type": "text", "text": r.Text}}}
	if isError {
		out["isError"] = true
	}
	return out
}

// Schema builds an input schema for an object with the given properties; required names the
// properties that must be given.
func Schema(props map[string]any, required ...string) json.RawMessage {
	if props == nil {
		// A JSON Schema needs an object here; clients drop tools with null properties.
		props = map[string]any{}
	}
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	data, _ := json.Marshal(s)
	return data
}
