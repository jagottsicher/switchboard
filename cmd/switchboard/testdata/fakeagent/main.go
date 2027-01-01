// Command fakeagent behaves as much like Claude Code as a restart needs: it keeps a file with its
// conversation, shows an input line, and ends on SIGTERM. Each start adds a line to $FAKE_LOG.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

func main() {
	value := func(name, otherwise string) string {
		if k := slices.Index(os.Args, name); k > 0 && k+1 < len(os.Args) {
			return os.Args[k+1]
		}
		return otherwise
	}
	id := value("--resume", "11111111-2222-4333-8444-555555555555")
	mode := map[string]string{"auto": "auto mode on", "manual": "manual mode on"}[value("--permission-mode", os.Getenv("FAKE_MODE"))]
	dir := filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "sessions")
	os.MkdirAll(dir, 0o700)
	file := filepath.Join(dir, fmt.Sprintf("%d.json", os.Getpid()))
	os.WriteFile(file, fmt.Appendf(nil, `{"pid":%d,"sessionId":%q}`, os.Getpid(), id), 0o600)
	// Like the real one, it keeps a conversation only once something was said in it.
	transcript := filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "projects", "x", id+".jsonl")
	os.MkdirAll(filepath.Dir(transcript), 0o700)
	if os.Getenv("FAKE_UNUSED") == "" {
		os.WriteFile(transcript, nil, 0o600)
	}
	if _, err := os.Stat(transcript); err != nil && slices.Contains(os.Args, "--resume") {
		fmt.Println("No conversation found with session ID:", id)
		os.Exit(1)
	}
	wd, _ := os.Getwd()
	if f, err := os.OpenFile(os.Getenv("FAKE_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		fmt.Fprintf(f, "%s|%s|%s\n", strings.Join(os.Args[1:], " "), os.Getenv("FAKE_MARK"), wd)
		f.Close()
	}
	fmt.Printf("\r\n────────\r\n❯\u00a0%s\r\n────────\r\n  %s (shift+tab to cycle)", os.Getenv("FAKE_DRAFT"), mode)
	// With $FAKE_HOOKS, the path of a switchboard, it reports its start and its end like the real one.
	report := func(event, more string) {
		if sb := os.Getenv("FAKE_HOOKS"); sb != "" {
			cmd := exec.Command(sb, "hook")
			cmd.Stdin = strings.NewReader(fmt.Sprintf(`{"hook_event_name":%q,"session_id":%q,"cwd":%q%s}`, event, id, wd, more))
			_ = cmd.Run()
		}
	}
	tell := func(state string) { fmt.Printf("\x1b]7501;state=%s:app=claude-code\x1b\\", state) }
	if s := os.Getenv("FAKE_STATUS"); s != "" {
		tell(s)
	}
	end := make(chan os.Signal, 1)
	signal.Notify(end, syscall.SIGTERM, syscall.SIGHUP)
	report("SessionStart", "")
	reason := make(chan string, 1)
	go func() {
		in := bufio.NewScanner(os.Stdin)
		for in.Scan() {
			if strings.TrimSpace(in.Text()) == "/exit" {
				reason <- "prompt_input_exit"
				return
			}
			// With $FAKE_STATUS, it tells the terminal its status: the one that is typed.
			if state, ok := strings.CutPrefix(strings.TrimSpace(in.Text()), "/status "); ok && os.Getenv("FAKE_STATUS") != "" {
				tell(state)
			}
		}
	}()
	select {
	case <-end:
		report("SessionEnd", `,"reason":"other"`)
	case r := <-reason:
		report("SessionEnd", fmt.Sprintf(`,"reason":%q`, r))
	}
	os.Remove(file)
	fmt.Print("\r\n")
}
