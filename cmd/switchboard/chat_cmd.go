package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/guests"
	"github.com/jagottsicher/switchboard/internal/host"
	"github.com/jagottsicher/switchboard/internal/mux"
	"github.com/jagottsicher/switchboard/internal/state"
)

func newChatCmd() *cobra.Command {
	var lines int
	cmd := &cobra.Command{
		Use:   "chat [ROOM]",
		Short: "Read the chat with the guests of this machine",
		Long: "Without ROOM, lists the chat rooms with the number of messages you have not read.\n" +
			"With ROOM, prints its latest messages and marks them read. ROOM is a session of\n" +
			"this machine (the room of everyone who may see it) or @NAME (the room of you and the guest NAME).\n\n" +
			"Chat is between people only: nothing in it is typed into a session or read by an\n" +
			"agent. Your name in it is [chat] name in the configuration, or your login name.",
		Example: "  switchboard chat\n" +
			"  switchboard chat billing\n" +
			"  switchboard chat post billing \"Can you look at the failing test?\"\n" +
			"  switchboard chat post @anna \"Thanks!\"",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("unknown command %q for %q; give one ROOM to read it", args[0], cmd.CommandPath())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			store, me, err := chatStore()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(args) == 0 {
				rooms, err := store.Rooms()
				if err != nil {
					return err
				}
				if len(rooms) == 0 {
					fmt.Fprintln(out, "No chat messages yet.")
					return nil
				}
				unread, err := store.Unread(me, rooms)
				for _, room := range rooms {
					line := roomLabel(room, me)
					if n := unread[room]; n > 0 {
						line += fmt.Sprintf("  %d unread", n)
					}
					fmt.Fprintln(out, line)
				}
				return err
			}
			room, err := chatRoom(args[0], me)
			if err != nil {
				return err
			}
			msgs, err := store.ReadFor(me, room, lines)
			if err != nil {
				return err
			}
			if len(msgs) == 0 {
				fmt.Fprintf(out, "No messages in %s yet.\n", roomLabel(room, me))
				return nil
			}
			for _, m := range msgs {
				fmt.Fprint(out, formatChat(m))
			}
			return store.MarkRead(me, room, msgs[len(msgs)-1].ID)
		},
	}
	cmd.Flags().IntVarP(&lines, "lines", "n", 50, "number of messages to print (0 for all)")
	cmd.AddCommand(newChatPostCmd(), newChatSendFileCmd(), newChatSaveCmd(), newChatHideCmd(),
		newChatWipeCmd(), newChatWhoCmd())
	return cmd
}

func newChatPostCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "post ROOM TEXT...",
		Short: "Write a message to a chat room (TEXT \"-\" reads it from stdin)",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, me, err := chatStore()
			if err != nil {
				return err
			}
			room, err := chatRoom(args[0], me)
			if err != nil {
				return err
			}
			text := strings.Join(args[1:], " ")
			if text == "-" {
				data, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), int64(chat.MaxText)+1))
				if err != nil {
					return err
				}
				text = string(data)
			}
			m, err := store.Post(room, me, chat.RoleOwner, text)
			if err != nil {
				return err
			}
			return store.MarkRead(me, room, m.ID)
		},
	}
}

func newChatSendFileCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "send-file ROOM PATH",
		Short: "Share a file in a chat room",
		Long: "Copies the file into the chat of this machine and posts a message that names it.\n" +
			"Only regular files of up to 25 MB are shared; links are not followed. Whoever reads\n" +
			"the room sees the name and size; the owner saves it with chat save.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, me, err := chatStore()
			if err != nil {
				return err
			}
			room, err := chatRoom(args[0], me)
			if err != nil {
				return err
			}
			m, err := store.PostFile(room, me, chat.RoleOwner, args[1])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Shared %s in %s as %s.\n", m.File.Name, roomLabel(room, me), m.ID)
			return store.MarkRead(me, room, m.ID)
		},
	}
}

func newChatSaveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "save ID [DEST]",
		Short: "Save a file shared in the chat",
		Long: "Copies the file shared with the message ID to DEST, or into the current directory.\n" +
			"An existing file is never overwritten. The file is not opened or run.",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, _, err := chatStore()
			if err != nil {
				return err
			}
			dest := ""
			if len(args) == 2 {
				dest = args[1]
			}
			path, err := store.Save(args[0], dest)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Saved %s.\n", path)
			return nil
		},
	}
}

func newChatHideCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hide ROOM",
		Short: "Hide the messages of a chat room from yourself",
		Long: "Hides the messages the room holds now from you; the others still see them. New\n" +
			"messages show as before.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, me, err := chatStore()
			if err != nil {
				return err
			}
			room, err := chatRoom(args[0], me)
			if err != nil {
				return err
			}
			if err := store.Clear(me, room); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Hid the messages of %s from you; the others still see them.\n", roomLabel(room, me))
			return nil
		},
	}
}

func newChatWipeCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "wipe ROOM",
		Short: "Remove the messages and files of a chat room for everyone",
		Long: "Removes every message of the room and the files shared in it, for everyone who reads\n" +
			"it. One message is left that says you wiped the room. It asks first unless --yes is\n" +
			"given, and the guest log records it.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, me, err := chatStore()
			if err != nil {
				return err
			}
			room, err := chatRoom(args[0], me)
			if err != nil {
				return err
			}
			label := roomLabel(room, me)
			if !yes {
				fmt.Fprintf(cmd.OutOrStdout(), "Wipe %s for everyone? [y/N] ", label)
				answer, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if err != nil && strings.TrimSpace(answer) == "" {
					fmt.Fprintln(cmd.OutOrStdout())
					return errors.New("no answer, nothing was wiped; give --yes to wipe without asking")
				}
				if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
					fmt.Fprintln(cmd.OutOrStdout(), "Nothing was wiped.")
					return nil
				}
			}
			if _, err := store.Reset(room, me); err != nil {
				return err
			}
			logChatReset(room, me)
			fmt.Fprintf(cmd.OutOrStdout(), "Wiped %s for everyone.\n", label)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask")
	return cmd
}

func newChatWhoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "who ROOM",
		Short: "List who may read a chat room",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, me, err := chatStore()
			if err != nil {
				return err
			}
			room, err := chatRoom(args[0], me)
			if err != nil {
				return err
			}
			viewers, err := guestViewers()
			if err != nil {
				return err
			}
			for _, name := range chat.Readers(room, me, viewers) {
				if name == me {
					name += " (owner)"
				}
				fmt.Fprintln(cmd.OutOrStdout(), name)
			}
			return nil
		},
	}
}

// guestViewers returns the function that lists the guests who may see a session, read from the
// guests file now.
func guestViewers() (func(session string) []string, error) {
	path, err := guests.Path()
	if err != nil {
		return nil, err
	}
	f, err := guests.Load(path)
	if err != nil {
		return nil, err
	}
	return func(session string) []string { return f.Viewers(session, mux.BackendOf(session)) }, nil
}

// logChatReset records in the guest log that the owner me wiped room for everyone.
func logChatReset(room, me string) {
	if dir, err := state.DefaultDir(); err == nil {
		guests.OpenLog(dir).Add(guests.Entry{Event: guests.EventChatReset, Session: room, Detail: "by " + me})
	}
}

// chatStore returns the chat of this machine, with the retention of the configuration, and the
// name of its owner in it.
func chatStore() (*chat.Store, string, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, "", err
	}
	store, err := chat.Open("")
	if err != nil {
		return nil, "", err
	}
	store.SetRetention(cfg.Chat.Keep, cfg.Chat.KeepFor())
	name, err := ownerName(cfg)
	return store, name, err
}

// ownerName returns the name of the owner in the chat: [chat] name, or the login name.
func ownerName(cfg config.Config) (string, error) {
	name := chat.OwnerName(cfg.Chat.Name)
	if name == "" {
		return "", errors.New("no name for the chat; set [chat] name in the configuration")
	}
	return name, nil
}

// chatRoom turns what the user typed into a room: @NAME is the room of the owner and NAME, a
// room name is taken as it is, and anything else names a session of this machine.
func chatRoom(arg, me string) (string, error) {
	if name, ok := strings.CutPrefix(arg, "@"); ok {
		name = chat.CleanName(name)
		if name == "" || name == me {
			return "", fmt.Errorf("invalid person %q", arg)
		}
		return chat.DirectRoom(me, name), nil
	}
	if chat.ValidRoom(arg) == nil {
		return arg, nil
	}
	h := host.NewLocal()
	defer h.Close()
	s, _, err := h.Find(arg)
	if err != nil {
		return "", err
	}
	return chat.SessionRoom(s.ID), nil
}

// roomLabel returns how a room is shown to me: the session, or @NAME of the other person of a
// direct room.
func roomLabel(room, me string) string {
	if key, ok := chat.Session(room); ok {
		return key
	}
	if a, b, ok := chat.Members(room); ok {
		switch me {
		case a:
			return "@" + b
		case b:
			return "@" + a
		}
		return "@" + a + " @" + b
	}
	return room
}

// formatChat returns a message as lines for the terminal: time, name and text, with further
// lines of the text indented. Guests are marked, so that nobody can pass as the owner.
func formatChat(m chat.Msg) string {
	who := m.From
	if m.Role == chat.RoleGuest {
		who += " (guest)"
	}
	head := fmt.Sprintf("%s %s: ", m.Time.Local().Format("01-02 15:04"), who)
	text := m.Text
	if m.Event == chat.EventReset {
		return fmt.Sprintf("%s %s wiped the chat.\n", m.Time.Local().Format("01-02 15:04"), who)
	}
	if m.File != nil {
		text = fmt.Sprintf("file: %s (%s), save with: switchboard chat save %s", m.File.Name, sizeText(m.File.Size), m.ID)
	}
	lines := strings.Split(text, "\n")
	pad := strings.Repeat(" ", len("01-02 15:04 "))
	var b strings.Builder
	b.WriteString(head + lines[0] + "\n")
	for _, l := range lines[1:] {
		b.WriteString(pad + l + "\n")
	}
	return b.String()
}

// sizeText returns a size in bytes for people.
func sizeText(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d bytes", n)
}
