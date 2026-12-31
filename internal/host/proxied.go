package host

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/proxied"
	"github.com/jagottsicher/switchboard/internal/restore"
)

// startConfig is the [start] section of this machine. Swappable for tests.
var startConfig = func() config.Start {
	cfg, err := config.Load()
	if err != nil {
		return config.Start{}
	}
	return cfg.Start
}

// ProxiedURL returns the base URL in a command line of an agent if switchboard has to bring the
// requests there: to a proxy that asks for a token, which config.ProxiedEnv marks, and for Codex to any
// address, because Codex does not read the variable itself. Otherwise it returns "". token tells whether
// that address may have the token: only the one that was marked as the proxy. rest is the command line
// without the two variables.
func ProxiedURL(line string) (url, rest string, token bool) {
	name := config.ProxyEnv(line)
	if name == "" {
		return "", line, false
	}
	url, rest, _ = config.CutLineEnv(line, name)
	mark, rest, marked := config.CutLineEnv(rest, config.ProxiedEnv)
	token = marked && mark == "1" && startConfig().NeedsToken(url)
	if url == "" || (!token && config.Program(line) != "codex") {
		return "", line, false
	}
	return url, rest, token
}

// ThroughProxy returns the command that runs the command line of an agent with the $PATH of this
// process, if switchboard has to bring its requests to a proxy, see ProxiedURL, and otherwise nothing.
func ThroughProxy(line string) ([]string, error) {
	if url, _, _ := ProxiedURL(line); url == "" {
		return nil, nil
	}
	return agentRun(line, os.Getenv("PATH"))
}

// proxiedCommand returns the command that runs run with its requests sent to the proxy at url, see
// package proxied; how are its options for the agent. With token, it fails if that is missing on this
// machine, before a session is started for nothing.
func proxiedCommand(url string, token bool, how, run []string) ([]string, error) {
	if err := config.ValidateProxy(url); err != nil {
		return nil, err
	}
	if !token {
		how = append([]string{proxied.NoToken}, how...)
	} else if _, err := proxied.New(startConfig(), url).ReadToken(); err != nil {
		return nil, err
	}
	exe, err := executable()
	if err != nil {
		return nil, err
	}
	return append(append(append([]string{exe, "proxied", "--url", url}, how...), "--"), run...), nil
}

var codexProfileOption = regexp.MustCompile(`\s(?:-p\s*|--profile(?:\s+|=))([A-Za-z0-9_-]+)(\s|$)`)

// codexThrough prepares the command line of a Codex whose requests go through a proxy: it chooses the
// profile that brings the address, in place of one that the line names, and keeps Codex off the server
// that its sessions share, which could not tell them apart. how are the options for proxiedCommand.
func codexThrough(line string) (how []string, changed string, err error) {
	name, err := proxied.NewCodexProfile()
	if err != nil {
		return nil, "", err
	}
	home, _, _ := config.CutLineEnv(line, "CODEX_HOME")
	if home == "" {
		home = os.Getenv("CODEX_HOME")
	}
	if home == "" {
		home = "~/.codex"
	}
	if home, err = expandHome(home); err != nil {
		return nil, "", err
	}
	how = []string{"--codex", name, "--codex-home", home}
	word := config.ProgramWord(line)
	k := config.ProgramStart(line) + len(word)
	front, args := line[:k], line[k:]
	if m := codexProfileOption.FindStringSubmatchIndex(args); m != nil {
		from := args[m[2]:m[3]]
		// Anything else that looks like the option is part of a prompt.
		if _, err := os.Stat(filepath.Join(home, from+".config.toml")); err == nil {
			how = append(how, "--codex-from", from)
			args = args[:m[0]] + args[m[3]:]
		}
	}
	if !strings.Contains(args+" ", " "+noDaemon+" ") && codexKnowsNoDaemon(word) {
		args = " " + noDaemon + args
	}
	return how, front + " " + restore.Join([]string{"--profile", name}) + args, nil
}
