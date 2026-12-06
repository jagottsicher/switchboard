package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/guestserver"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/state"
)

func newServeCmd() *cobra.Command {
	var stdio, sshServer, relayOnly bool
	var listen string
	var relaySessions []string
	cmd := &cobra.Command{
		Use:   "serve --stdio | --ssh [--listen ADDR]",
		Short: "Answer another switchboard (--stdio) or run the SSH server for guests (--ssh)",
		Long: "With --stdio, answers requests of a switchboard on another machine over standard\n" +
			"input and output. The other switchboard starts this through ssh; there is no need to\n" +
			"run it by hand.\n\n" +
			"With --ssh, runs the SSH server through which guests reach the sessions shared with\n" +
			"them, until it is stopped. It listens on the address of --listen, or of listen in the\n" +
			"[guests] section of the configuration, or on " + config.DefaultGuestsListen + ". Its host key is created on\n" +
			"first start. Guests and shares are managed with `switchboard guests` and\n" +
			"`switchboard share`; changes apply at once, also to connected guests.\n\n" +
			"With --stdio --relay-only, answers only what the relay of another machine needs to carry\n" +
			"messages between agents: the agents' names, status, message and directory, and their\n" +
			"mailboxes. It refuses to show, type into, start or attach to sessions. It is meant as the\n" +
			"forced command of an ssh key; `switchboard talk relay-key` writes that line. --sessions\n" +
			"limits it further to agents whose session names match the patterns.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			switch {
			case stdio && sshServer:
				return usageError{errors.New("serve takes either --stdio or --ssh")}
			case (relayOnly || len(relaySessions) > 0) && !stdio:
				return usageError{errors.New("--relay-only and --sessions go with --stdio")}
			case len(relaySessions) > 0 && !relayOnly:
				return usageError{errors.New("--sessions needs --relay-only")}
			case stdio:
				if err := host.ValidSessionPatterns(relaySessions); err != nil {
					return usageError{err}
				}
				err := host.ServeWith(cmd.InOrStdin(), cmd.OutOrStdout(), backgroundLocal(), version,
					host.ServeOptions{RelayOnly: relayOnly, Sessions: relaySessions})
				// A client such as list --host asks once and goes; the sessions it listed are
				// still to be recorded for restore.
				host.WaitObservations(observeWait)
				return err
			case sshServer:
				return serveSSH(cmd, listen)
			}
			return usageError{errors.New("serve needs --stdio or --ssh")}
		},
	}
	cmd.Flags().BoolVar(&stdio, "stdio", false, "talk over standard input and output")
	cmd.Flags().BoolVar(&sshServer, "ssh", false, "run the SSH server for guests")
	cmd.Flags().StringVar(&listen, "listen", "", "address for --ssh, such as :2222 or 100.64.0.1:2222")
	cmd.Flags().BoolVar(&relayOnly, "relay-only", false, "with --stdio, serve only the relay of messages between agents")
	cmd.Flags().StringSliceVar(&relaySessions, "sessions", nil, "with --relay-only, only agents in sessions matching these name patterns")
	return cmd
}

// hostKeyPath returns the path of the host key of the SSH server for guests.
func hostKeyPath() (string, error) {
	cfg, err := config.Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(cfg), "ssh_host_ed25519_key"), nil
}

// machineName returns the short host name of this machine.
func machineName() string {
	name, _ := os.Hostname()
	name, _, _ = strings.Cut(name, ".")
	return name
}

func serveSSH(cmd *cobra.Command, listen string) error {
	if os.Geteuid() == 0 {
		return errors.New("the SSH server for guests must not run as root: " +
			"it gives guests access to the sessions of the user it runs as; run it as that user")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if listen == "" {
		listen = cfg.Guests.ListenAddr()
	}
	store, err := state.Open("")
	if err != nil {
		return err
	}
	stateDir := store.Dir()
	if s, ok := guests.RunningServer(stateDir); ok {
		return fmt.Errorf("the SSH server for guests already runs (PID %d, %s)", s.PID, s.Listen)
	}
	keyPath, err := hostKeyPath()
	if err != nil {
		return err
	}
	guestsPath, err := guests.Path()
	if err != nil {
		return err
	}
	logger := log.New(cmd.ErrOrStderr(), "", log.LstdFlags)
	chatStore, err := chat.Open("")
	if err != nil {
		return err
	}
	chatStore.SetRetention(cfg.Chat.Keep, cfg.Chat.KeepFor())
	srv, err := guestserver.New(guestserver.Options{
		HostKey: keyPath, GuestsFile: guestsPath, StateDir: stateDir,
		Local: backgroundLocal(), Name: machineName(), Log: logger,
		Chat: chatStore, Owner: chat.OwnerName(cfg.Chat.Name),
	})
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	logger.Printf("SSH server for guests listening on %s", ln.Addr())
	logger.Printf("host key %s", srv.Fingerprint())
	if f, err := guests.Load(guestsPath); err == nil && len(f.Guests) == 0 {
		logger.Printf("no guests yet; add one with `switchboard guests add NAME KEYFILE`")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	pid := os.Getpid()
	record := guests.Server{PID: pid, Listen: ln.Addr().String(), Fingerprint: srv.Fingerprint(), Since: time.Now()}
	if err := guests.WriteServer(stateDir, record); err != nil {
		logger.Printf("recording the server: %v", err)
	}
	defer guests.RemoveServer(stateDir, pid)
	go func() {
		t := time.NewTicker(guests.HeartbeatEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				guests.WriteServer(stateDir, record)
			}
		}
	}()
	err = srv.Serve(ctx, ln)
	host.WaitObservations(observeWait)
	logger.Printf("SSH server for guests stopped")
	return err
}

// observeWait is how long serve waits at its end for the recording of the sessions for restore:
// a little longer than ps and lsof may take.
const observeWait = 6 * time.Second

// backgroundLocal is this machine for serve, which lists again and again: it records the sessions
// for restore in the background.
func backgroundLocal() host.Local {
	l := host.NewLocal()
	l.ObserveInBackground = true
	return l
}
