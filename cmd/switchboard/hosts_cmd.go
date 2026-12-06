package main

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
)

func newHostsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hosts",
		Short: "Check the configured hosts and install switchboard on them",
	}
	cmd.AddCommand(newHostsInstallCmd())
	cmd.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "Connect to every configured host and list its sessions",
		Long: "Connects to every host in the configuration file through ssh, starts switchboard\n" +
			"there and lists its sessions. It reports for each host whether this works.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(cfg.Hosts) == 0 {
				path, _ := config.Path()
				fmt.Fprintf(out, "No hosts configured in %s.\n", path)
				return nil
			}
			hosts := make([]host.Host, len(cfg.Hosts))
			for i, hc := range cfg.Hosts {
				hosts[i] = host.FromConfigHost(hc)
			}
			defer closeAll(hosts)
			results := make([]string, len(hosts))
			failed, offline := false, true
			for i, h := range hosts {
				list, err := h.List()
				infos, warn := list.Sessions, list.Warn
				switch {
				case err != nil:
					results[i], failed = "error: "+strings.TrimPrefix(err.Error(), h.Name()+": "), true
					offline = offline && errors.Is(err, host.ErrOffline)
				case host.IsRelayOnly(h) && cfg.Hosts[i].RelayOnly:
					noun := "agents"
					if len(infos) == 1 {
						noun = "agent"
					}
					results[i] = fmt.Sprintf("ok, relay only, %d %s for the relay", len(infos), noun)
				case warn != nil:
					results[i] = fmt.Sprintf("ok, %d sessions (warning: %v)", len(infos), warn)
				default:
					results[i] = fmt.Sprintf("ok, %d sessions", len(infos))
				}
			}
			tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			for i, h := range cfg.Hosts {
				fmt.Fprintf(tw, "%s\t%s\n", h.Name, results[i])
			}
			tw.Flush()
			switch {
			case failed && offline:
				return fmt.Errorf("some hosts cannot be reached (%w)", host.ErrOffline)
			case failed:
				return errors.New("some hosts do not work, see above")
			}
			return nil
		},
	})
	return cmd
}

func newHostsInstallCmd() *cobra.Command {
	var noHooks, yes bool
	cmd := &cobra.Command{
		Use:   "install HOST [--no-hooks] [--yes]",
		Short: "Install this switchboard and its agent hooks on another machine",
		Long: "Installs switchboard on HOST through ssh: this binary if HOST has the same operating\n" +
			"system and architecture, or else the release of the same version for its platform,\n" +
			"checked against the release checksums. HOST is a host from the configuration file or\n" +
			"any host alias for ssh. The binary goes to the binary path configured for the host if\n" +
			"it is a path, or else to " + host.DefaultInstallPath + ". Then it runs hooks install there,\n" +
			"which asks before it changes the agent's settings.",
		Example: "  switchboard hosts install agents\n" +
			"  switchboard hosts install build01 --yes",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			name := args[0]
			hc, configured := cfg.Host(name)
			if !configured {
				hc = config.Host{Name: name, SSH: name}
			}
			if hc.RelayOnly {
				return fmt.Errorf("host %q is relay_only: its ssh key may only serve the relay, so switchboard "+
					"cannot be installed through it; install it there yourself", name)
			}
			if strings.HasPrefix(hc.SSH, "-") || strings.HasPrefix(name, "-") {
				return fmt.Errorf("host %q must not start with a dash", name)
			}
			target := hc.Binary
			if !strings.Contains(target, "/") {
				target = host.DefaultInstallPath
			}
			r := host.NewRemote(hc.Name, hc.SSH, target)
			defer r.Close()
			out := cmd.OutOrStdout()
			err = r.Install(target, host.InstallOptions{
				Version: version, Hooks: !noHooks, Yes: yes,
				Stdin: cmd.InOrStdin(), Stdout: out, Stderr: cmd.ErrOrStderr(),
			})
			if err != nil {
				return err
			}
			// The host is set up either way; only the configuration here could not be changed,
			// which the message on stderr tells how to do by hand.
			errOut := cmd.ErrOrStderr()
			switch {
			case !configured:
				if cfgPath, werr := config.SetHostBinary(name, hc.SSH, target); werr == nil {
					fmt.Fprintf(out, "\nAdded %s to %s, so its sessions show in the overview.\n", name, cfgPath)
				} else {
					cfgPath, _ := config.Path()
					fmt.Fprintf(errOut, "\nCould not add it to %s (%v); add it yourself:\n\n"+
						"[[host]]\nname = %q\nbinary = %q\n", cfgPath, werr, name, target)
					return partial("the host is set up, but the configuration could not be changed")
				}
			case hc.Binary != target:
				if cfgPath, werr := config.SetHostBinary(name, hc.SSH, target); werr == nil {
					fmt.Fprintf(out, "\nSet binary = %q for %s in %s.\n", target, name, cfgPath)
				} else {
					fmt.Fprintf(errOut, "\nCould not update the configuration (%v); set binary = %q for %s there "+
						"yourself, unless %s is in the PATH of non-interactive ssh sessions on that host.\n",
						werr, target, name, path.Dir(target))
					return partial("the host is set up, but the configuration could not be changed")
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&noHooks, "no-hooks", false, "do not set up the agent hooks on the host")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "set up the hooks without asking")
	return cmd
}
