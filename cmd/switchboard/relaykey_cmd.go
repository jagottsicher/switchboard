package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/jagottsicher/switchboard/internal/host"
)

func newTalkRelayKeyCmd() *cobra.Command {
	var sessions []string
	var add, yes bool
	cmd := &cobra.Command{
		Use:   "relay-key PUBLIC-KEY-FILE [--sessions PATTERN,...] [--add [--yes]]",
		Short: "Let another machine's relay reach this one with an ssh key that can do nothing else",
		Long: "Writes the line for ~/.ssh/authorized_keys that lets the relay of another machine carry\n" +
			"messages between its agents and the agents here, with the public key in PUBLIC-KEY-FILE\n" +
			"(\"-\" reads it from standard input). The line restricts the key to\n" +
			"`switchboard serve --stdio --relay-only`: no shell, no forwarding, and none of the\n" +
			"operations that show, type into, start or attach to sessions. The other side sees only\n" +
			"the names, status, message and directory of the agents here, and only those --sessions\n" +
			"names if it is given.\n\n" +
			"Run it on the machine that grants access. Use a key made only for this: if the same key\n" +
			"already stands unrestricted in authorized_keys, sshd uses that line and the restriction\n" +
			"has no effect. With --add, the line is added to ~/.ssh/authorized_keys after asking.",
		Example: "  switchboard talk relay-key anna-relay.pub\n" +
			"  switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := host.ValidSessionPatterns(sessions); err != nil {
				return usageError{err}
			}
			var data []byte
			var err error
			if args[0] == "-" {
				data, err = io.ReadAll(io.LimitReader(cmd.InOrStdin(), 64<<10))
			} else {
				data, err = os.ReadFile(args[0])
			}
			if err != nil {
				return err
			}
			bin, err := binaryPath()
			if err != nil {
				return err
			}
			line, key, err := relayKeyLine(data, bin, sessions)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if !add {
				fmt.Fprintln(cmd.ErrOrStderr(), "Add this line to ~/.ssh/authorized_keys:")
				fmt.Fprintln(out, line)
				return nil
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			path := filepath.Join(home, ".ssh", "authorized_keys")
			existing, err := os.ReadFile(path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			switch found := findKey(existing, key); {
			case found == line:
				fmt.Fprintf(out, "%s already has this line.\n", path)
				return nil
			case found != "" && strings.HasPrefix(found, "restrict,command=") && strings.Contains(found, "--relay-only"):
				return fmt.Errorf("%s already has this key for the relay, with other settings:\n  %s\n"+
					"remove that line and run this again, or edit it by hand", path, found)
			case found != "":
				return fmt.Errorf("%s already has this key in another line:\n  %s\nsshd uses the first line "+
					"of a key, so the restriction would have no effect; make a new key for the relay", path, found)
			}
			fmt.Fprintf(out, "Add to %s:\n  %s\n", path, line)
			if !yes {
				fmt.Fprint(out, "Continue? [y/N] ")
				answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
					fmt.Fprintln(out, "Nothing changed.")
					return nil
				}
			}
			if err := appendAuthorizedKey(path, existing, line); err != nil {
				return err
			}
			fmt.Fprintf(out, "Added. Give the other side the ssh alias of this machine and set relay_only = true "+
				"for it in their configuration.\n")
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&sessions, "sessions", nil, "only agents in sessions matching these name patterns")
	cmd.Flags().BoolVar(&add, "add", false, "add the line to ~/.ssh/authorized_keys")
	cmd.Flags().BoolVar(&yes, "yes", false, "with --add, do not ask")
	return cmd
}

// relayKeyLine returns the authorized_keys line that restricts the public key in data to the
// relay, and the key itself in authorized_keys form. Options the input carries are dropped.
func relayKeyLine(data []byte, bin string, sessions []string) (line, key string, err error) {
	pub, comment, _, _, err := ssh.ParseAuthorizedKey(bytes.TrimSpace(data))
	if err != nil {
		return "", "", fmt.Errorf("not an ssh public key: %w", err)
	}
	command := sshQuote(bin) + " serve --stdio --relay-only"
	if len(sessions) > 0 {
		command += " --sessions " + sshQuote(strings.Join(sessions, ","))
	}
	key = strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))
	line = "restrict,command=\"" + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(command) + "\" " + key
	if comment = strings.Map(func(r rune) rune {
		if r < ' ' {
			return -1
		}
		return r
	}, comment); comment != "" {
		line += " " + comment
	}
	return line, key, nil
}

// sshQuote quotes s for the shell sshd runs a forced command with.
func sshQuote(s string) string {
	safe := s != ""
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/._-+:@%,", r)) {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// findKey returns the first line of authorized_keys content that holds key, or "".
func findKey(content []byte, key string) string {
	fields := strings.Fields(key)
	if len(fields) < 2 {
		return ""
	}
	for _, l := range strings.Split(string(content), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(l))
		if err == nil && strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))) == key {
			return l
		}
	}
	return ""
}

// appendAuthorizedKey adds line to the authorized_keys file at path, whose content is existing,
// creating ~/.ssh with mode 0700 and the file with mode 0600 if needed.
func appendAuthorizedKey(path string, existing []byte, line string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	prefix := ""
	if len(existing) > 0 && !bytes.HasSuffix(existing, []byte("\n")) {
		prefix = "\n"
	}
	if _, err := f.WriteString(prefix + line + "\n"); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
