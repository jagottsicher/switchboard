package host

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Swappable for tests.
var (
	releaseBase    = "https://github.com/jagottsicher/switchboard/releases/download"
	downloadClient = &http.Client{Timeout: 2 * time.Minute}
	executable     = os.Executable
	localPlatform  = Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
	// outputTimeout is how long a short command for the installation may take, connecting
	// included. A command that hangs on the host must not hang the installation.
	outputTimeout = 2 * time.Minute
)

// DefaultInstallPath is where Install puts the binary unless the host has an explicit path.
const DefaultInstallPath = "~/.local/bin/switchboard"

// Run runs command on the host through ssh, outside the connection for requests. With
// interactive, ssh gets a terminal, so that the command can ask questions.
func (r *Remote) Run(stdin io.Reader, stdout, stderr io.Writer, interactive bool, command string) error {
	return r.run(context.Background(), stdin, stdout, stderr, interactive, command)
}

func (r *Remote) run(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, interactive bool, command string) error {
	args := append(r.sshArgs(interactive), command)
	cmd := exec.CommandContext(ctx, sshCommand, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	// A background ssh master (ControlPersist), or another process left behind on the host,
	// must not keep Run from returning by holding the output open after the command ended.
	cmd.WaitDelay = 2 * time.Second
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		// The command itself ended without an error.
		err = nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 255 {
		return ErrOffline
	}
	return err
}

// output runs command on the host and returns its trimmed output.
func (r *Remote) output(command string) (string, error) {
	var out, errOut bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), outputTimeout)
	defer cancel()
	if err := r.run(ctx, nil, &out, &errOut, false, command); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("%s: %q did not end within %s", r.name, command, outputTimeout)
		}
		if msg := strings.TrimSpace(errOut.String()); msg != "" {
			return "", fmt.Errorf("%w: %s", err, msg)
		}
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

// Platform is an operating system and architecture as Go names them, with the ARM version for
// 32-bit ARM.
type Platform struct {
	OS, Arch, Arm string
}

func (p Platform) String() string {
	s := p.OS + "/" + p.Arch
	if p.Arm != "" {
		s += "v" + p.Arm
	}
	return s
}

// ParseUname turns the output of `uname -sm` into a platform.
func ParseUname(out string) (Platform, error) {
	f := strings.Fields(out)
	if len(f) != 2 {
		return Platform{}, fmt.Errorf("unexpected output of uname -sm: %q", out)
	}
	var p Platform
	switch strings.ToLower(f[0]) {
	case "linux":
		p.OS = "linux"
	case "darwin":
		p.OS = "darwin"
	case "freebsd":
		p.OS = "freebsd"
	case "openbsd":
		p.OS = "openbsd"
	case "netbsd":
		p.OS = "netbsd"
	default:
		return Platform{}, fmt.Errorf("switchboard is not built for %s", f[0])
	}
	switch m := strings.ToLower(f[1]); {
	case m == "x86_64" || m == "amd64":
		p.Arch = "amd64"
	case m == "aarch64" || m == "arm64":
		p.Arch = "arm64"
	case strings.HasPrefix(m, "armv7") || m == "earmv7hf":
		p.Arch, p.Arm = "arm", "7"
	case strings.HasPrefix(m, "armv6"):
		p.Arch, p.Arm = "arm", "6"
	default:
		return Platform{}, fmt.Errorf("switchboard is not built for the %s architecture", f[1])
	}
	return p, nil
}

// releaseVersion matches the version of a release build, as GoReleaser or go install set it.
var releaseVersion = regexp.MustCompile(`^v?(\d+\.\d+\.\d+)$`)

// archiveName returns the name of the release archive for p, as .goreleaser.yaml names it.
func archiveName(version string, p Platform) string {
	name := fmt.Sprintf("switchboard_%s_%s_%s", version, p.OS, p.Arch)
	if p.Arm != "" {
		name += "v" + p.Arm
	}
	return name + ".tar.gz"
}

// releaseBinary downloads the release archive of version for p, checks it against the checksum
// file of the release and returns the binary in it.
func releaseBinary(version string, p Platform) ([]byte, error) {
	m := releaseVersion.FindStringSubmatch(version)
	if m == nil {
		return nil, fmt.Errorf("this switchboard (%s) is not a release, so there is no download for %s; "+
			"install a release here or install switchboard on the host yourself", version, p)
	}
	num := m[1]
	base := releaseBase + "/v" + num + "/"
	archive := archiveName(num, p)
	sums, err := download(base + "checksums.txt")
	if err != nil {
		return nil, err
	}
	want := ""
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[1] == archive {
			want = f[0]
		}
	}
	if want == "" {
		return nil, fmt.Errorf("release v%s has no archive for %s", num, p)
	}
	data, err := download(base + archive)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != want {
		return nil, fmt.Errorf("%s does not match its checksum; nothing was installed", archive)
	}
	return binaryFromArchive(data)
}

func download(url string) ([]byte, error) {
	resp, err := downloadClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading %s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 256<<20))
}

// binaryFromArchive returns the file "switchboard" from a tar.gz archive.
func binaryFromArchive(data []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, errors.New("the archive has no switchboard binary")
		}
		if err != nil {
			return nil, err
		}
		if path.Base(h.Name) == "switchboard" && h.Typeflag == tar.TypeReg {
			return io.ReadAll(io.LimitReader(tr, 256<<20))
		}
	}
}

// InstallOptions control Install.
type InstallOptions struct {
	// Version is the version of this binary; a release can be downloaded for other platforms.
	Version string
	// Hooks runs `switchboard hooks install` on the host afterwards, with Yes passing --yes.
	Hooks, Yes bool
	// Stdin, Stdout and Stderr are the terminal for progress and for the hooks installation.
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

// Install puts switchboard on the host as target, which may start with "~/": this binary if the
// host has the same platform, or else the release of the same version for its platform. Then it
// sets up the agent hooks there if opts.Hooks is set.
func (r *Remote) Install(target string, opts InstallOptions) error {
	out := opts.Stdout
	uname, err := r.output("uname -sm")
	if err != nil {
		return fmt.Errorf("%s: reading the platform: %w", r.name, err)
	}
	p, err := ParseUname(uname)
	if err != nil {
		return fmt.Errorf("%s: %w", r.name, err)
	}
	var bin []byte
	if p == localPlatform {
		fmt.Fprintf(out, "%s runs %s like this machine; copying this switchboard.\n", r.name, p)
		exe, err := executable()
		if err != nil {
			return err
		}
		if bin, err = os.ReadFile(exe); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(out, "%s runs %s; downloading switchboard %s for it.\n", r.name, p, opts.Version)
		if bin, err = releaseBinary(opts.Version, p); err != nil {
			return err
		}
	}
	// The new binary replaces the old one only once it has arrived completely and runs there, so
	// that a broken upload or a binary the host cannot run leaves the working one in place.
	dir, tmp := path.Dir(target), target+".new"
	write := fmt.Sprintf("mkdir -p %s && cat > %s && chmod 0755 %s && wc -c < %s",
		remoteBinary(dir), remoteBinary(tmp), remoteBinary(tmp), remoteBinary(tmp))
	var size, errOut bytes.Buffer
	if err := r.Run(bytes.NewReader(bin), &size, &errOut, false, write); err != nil {
		return fmt.Errorf("%s: writing %s: %w %s", r.name, tmp, err, strings.TrimSpace(errOut.String()))
	}
	discard := func() { r.output("rm -f " + remoteBinary(tmp)) }
	if n, err := strconv.Atoi(strings.TrimSpace(size.String())); err != nil || n != len(bin) {
		discard()
		return fmt.Errorf("%s: the upload arrived incomplete (%s of %d bytes); %s was left unchanged",
			r.name, strings.TrimSpace(size.String()), len(bin), target)
	}
	if _, err := r.output(remoteBinary(tmp) + " --version"); err != nil {
		discard()
		return fmt.Errorf("%s: the new switchboard does not run there (%w); %s was left unchanged", r.name, err, target)
	}
	if _, err := r.output(fmt.Sprintf("mv -f %s %s", remoteBinary(tmp), remoteBinary(target))); err != nil {
		discard()
		return fmt.Errorf("%s: replacing %s: %w", r.name, target, err)
	}
	got, err := r.output(remoteBinary(target) + " --version")
	if err != nil {
		return fmt.Errorf("%s: the installed switchboard does not run: %w", r.name, err)
	}
	fmt.Fprintf(out, "Installed %s on %s: %s\n", target, r.name, got)
	if !opts.Hooks {
		return nil
	}
	fmt.Fprintf(out, "Setting up the agent hooks on %s:\n", r.name)
	cmd := remoteBinary(target) + " hooks install"
	if opts.Yes {
		cmd += " --yes"
	}
	if err := r.Run(opts.Stdin, out, opts.Stderr, true, cmd); err != nil {
		return fmt.Errorf("%s: hooks install: %w", r.name, err)
	}
	return nil
}
