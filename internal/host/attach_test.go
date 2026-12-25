package host

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/jagottsicher/switchboard/internal/screen"
)

// TestRemoteAttachSurvivesTheRemoteShell: ssh joins the arguments with spaces for the login shell
// of the host, which must see the same words again.
func TestRemoteAttachSurvivesTheRemoteShell(t *testing.T) {
	orig := controlDirFor
	t.Cleanup(func() { controlDirFor = orig })
	controlDirFor = func() (string, error) { return "/run/sb", nil }
	const id = "42.it's $HOME"
	args := NewRemote("box", "box", "").AttachCmd(id).Args
	remote := args[slices.Index(args, "--")+2:]
	for _, shell := range []string{"sh", "bash", "zsh", "fish"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}
		out, err := exec.Command(shell, "-c", `printf '%s\n' `+strings.Join(remote, " ")).Output()
		if want := strings.Join(screen.FitAttachArgs(id), "\n") + "\n"; err != nil || string(out) != want {
			t.Errorf("%s passes on %q, %v, want %q", shell, out, err, want)
		}
	}
}
