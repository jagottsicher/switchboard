package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/alert"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/state"
)

func newNotificationsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notifications",
		Short: "Alerts when an agent waits for you or has finished",
		Long: "switchboard can alert you when an agent starts to wait for input or finishes its turn:\n" +
			"with a desktop notification, a push message through ntfy, or a command of your own.\n" +
			"The [notify] section of the configuration file sets this up on the machine the agent\n" +
			"runs on; bell = true makes the overview ring the terminal bell as well.",
	}
	cmd.AddCommand(newNotificationsTestCmd(), newNotificationsDeliverCmd())
	return cmd
}

func newNotificationsTestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test",
		Short: "Send a test alert to every configured channel",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if !cfg.Notify.HookChannels() {
				path, _ := config.Path()
				return fmt.Errorf("no channel is set up; add desktop, ntfy or command to [notify] in %s", path)
			}
			host, _ := os.Hostname()
			a := alert.Alert{Kind: config.AlertWaiting, Session: "0.switchboard-test", Host: host,
				Message: "This is a test alert from switchboard."}
			results := alert.Send(cfg.Notify, a)
			out := cmd.OutOrStdout()
			for _, r := range results {
				if r.Err != nil {
					fmt.Fprintf(out, "%-8s failed: %v\n", r.Channel, r.Err)
				} else {
					fmt.Fprintf(out, "%-8s sent\n", r.Channel)
				}
			}
			if len(alert.Errors(results)) > 0 {
				return errors.New("some channels failed")
			}
			return nil
		},
	}
}

// newNotificationsDeliverCmd is started by the hooks, detached, to send one alert after the
// delay. It never prints anything; problems go to the hook log.
func newNotificationsDeliverCmd() *cobra.Command {
	var session, window, kind, since string
	cmd := &cobra.Command{
		Use:           "deliver",
		Annotations:   byMachine,
		Short:         "Send one alert after the delay (started by the hooks)",
		Hidden:        true,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		Run: func(cmd *cobra.Command, _ []string) {
			defer func() {
				if v := recover(); v != nil {
					state.LogError("", fmt.Sprintf("alert panic: %v", v))
				}
			}()
			if err := deliver(session, window, kind, since); err != nil {
				state.LogError("", "alert: "+err.Error())
			}
		},
	}
	cmd.Flags().StringVar(&session, "session", "", "screen session ID")
	cmd.Flags().StringVar(&window, "window", "", "screen window")
	cmd.Flags().StringVar(&kind, "kind", "", "waiting or done")
	cmd.Flags().StringVar(&since, "since", "", "time of the status change")
	return cmd
}

func deliver(session, window, kind, since string) error {
	t, err := time.Parse(time.RFC3339Nano, since)
	if err != nil {
		return fmt.Errorf("invalid --since: %w", err)
	}
	if session == "" || (kind != config.AlertWaiting && kind != config.AlertDone) {
		return fmt.Errorf("invalid alert for session %q, kind %q", session, kind)
	}
	notify, err := config.LoadNotify()
	if err != nil {
		return err
	}
	store, err := state.Open("")
	if err != nil {
		return err
	}
	return alert.Deliver(store, notify, session, window, kind, t)
}
