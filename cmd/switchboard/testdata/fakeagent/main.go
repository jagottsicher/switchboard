// Command fakeagent behaves as much like Claude Code as a restart needs: it keeps a file with its
// conversation, shows an input line, and ends on SIGTERM. Each start adds a line to $FAKE_LOG.
package main

import (
	"fmt"
	"os"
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
	end := make(chan os.Signal, 1)
	signal.Notify(end, syscall.SIGTERM)
	<-end
	os.Remove(file)
	fmt.Print("\r\n")
}
