package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/answer"
	"github.com/jagottsicher/switchboard/internal/screen"
)

func newAnswerCmd() *cobra.Command {
	var window int
	var text string
	cmd := &cobra.Command{
		Use:   "answer SESSION [CHOICE...]",
		Short: "Pick a choice in the dialog an agent shows",
		Long: "Picks the choice labeled CHOICE in the dialog the agent shows, such as a permission\n" +
			"prompt or a question. CHOICE is the whole label, for example \"No\"; case does not\n" +
			"matter. Numbers are not accepted, because they differ between dialogs. Without CHOICE,\n" +
			"the question and its choices are printed and nothing is sent. The choice goes to the\n" +
			"dialog that is open at that moment; the confirmation names its question.\n\n" +
			"With --text, the text is the answer: for \"Type something.\" it goes into the text\n" +
			"field of the question; after any other choice, such as \"No\", it is typed as the\n" +
			"next prompt once the agent shows its input line. Text is never typed while a dialog\n" +
			"could take it as a choice.",
		Example: "  switchboard answer api\n" +
			"  switchboard answer api No\n" +
			"  switchboard answer api No --text \"Run the tests first\"\n" +
			"  switchboard answer api \"Type something.\" --text \"green tea\"",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			h, s, window, err := target(cmd, args[0], window)
			if err != nil {
				return err
			}
			defer h.Close()
			if s.State == screen.StateDead {
				return fmt.Errorf("%s %s", s.ID, s.Wipe())
			}
			d, err := h.ReadDialog(s.ID, window)
			if err != nil {
				return fmt.Errorf("%s: %w", s.ID, err)
			}
			out := cmd.OutOrStdout()
			if len(args) == 1 {
				if d.Question != "" {
					fmt.Fprintln(out, d.Question)
				}
				for i, o := range d.Options {
					fmt.Fprintf(out, "  %d. %s\n", i+1, o)
				}
				return nil
			}
			n, err := answer.Match(d, strings.Join(args[1:], " "))
			if err != nil {
				return err
			}
			label := d.Options[n-1]
			if text != "" {
				err = h.SendText(s.ID, window, n, label, d.Fingerprint, text)
			} else {
				err = h.SendChoice(s.ID, window, n, label, d.Fingerprint)
			}
			if err != nil {
				return fmt.Errorf("%s: %w", s.ID, err)
			}
			key := s.ID
			if h.Name() != "" {
				key = h.Name() + ":" + s.ID
			}
			fmt.Fprintf(out, "Answered %s: %d. %s\n", key, n, label)
			if text != "" {
				fmt.Fprintf(out, "Text: %s\n", text)
			}
			if d.Question != "" {
				fmt.Fprintf(out, "Question: %s\n", d.Question)
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&window, "window", "w", 0, "window of screen; agents in tmux have one entry each")
	cmd.Flags().StringVarP(&text, "text", "t", "", "answer text for the choice")
	return cmd
}
