package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jagottsicher/switchboard/internal/chat"
	"github.com/jagottsicher/switchboard/internal/config"
	"github.com/jagottsicher/switchboard/internal/host"
)

func newChatCmd() *cobra.Command {
	var lines int
	cmd := &cobra.Command{
		Use:   "chat [ROOM]",
		Short: "Read the chat with the guests of this machine",
		Long: "Without ROOM, lists the chat rooms with the number of messages you have not read.\n" +
			"With ROOM, prints its latest messages and marks them read. ROOM is a session (the\n" +
			"room of everyone who may see it) or @NAME (the room of you and the guest NAME).\n\n" +
			"Chat is between people only: nothing in it is typed into a session or read by an\n" +
			"agent. Your name in it is [chat] name in the configuration, or your login name.",
		Example: "  switchboard chat\n" +
			"  switchboard chat billing\n" +
			"  switchboard chat post billing \"Can you look at the failing test?\"\n" +
			"  switchboard chat post @anna \"Thanks!\"",
		Args: cobra.MaximumNArgs(1),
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
			msgs, err := store.Read(room, lines)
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
	cmd.AddCommand(newChatPostCmd(), newChatSendFileCmd(), newChatSaveCmd())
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

// chatStore returns the chat of this machine and the name of its owner in it.
func chatStore() (*chat.Store, string, error) {
	store, err := chat.Open("")
	if err != nil {
		return nil, "", err
	}
	name, err := ownerName()
	return store, name, err
}

// ownerName returns the name of the owner in the chat: [chat] name, or the login name.
func ownerName() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	name := chat.CleanName(cfg.Chat.Name)
	if name == "" {
		name = chat.CleanName(os.Getenv("USER"))
	}
	if name == "" {
		if u, err := user.Current(); err == nil {
			name = chat.CleanName(u.Username)
		}
	}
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
