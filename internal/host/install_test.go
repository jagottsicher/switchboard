package host

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestParseUname(t *testing.T) {
	for in, want := range map[string]string{
		"Linux x86_64":    "linux/amd64",
		"Linux aarch64":   "linux/arm64",
		"Linux armv7l":    "linux/armv7",
		"Linux armv6l":    "linux/armv6",
		"Darwin arm64":    "darwin/arm64",
		"FreeBSD amd64":   "freebsd/amd64",
		"OpenBSD amd64":   "openbsd/amd64",
		"NetBSD earmv7hf": "netbsd/armv7",
	} {
		p, err := ParseUname(in)
		if err != nil || p.String() != want {
			t.Errorf("ParseUname(%q) = %v, %v, want %s", in, p, err, want)
		}
	}
	for _, bad := range []string{"", "Linux", "SunOS i86pc", "Linux mips64", "Linux x86_64 extra"} {
		if _, err := ParseUname(bad); err == nil {
			t.Errorf("ParseUname(%q) accepted", bad)
		}
	}
}

func TestInstallCopiesThisBinaryToTheSamePlatform(t *testing.T) {
	fakeSSH(t, "cli")
	target := filepath.Join(t.TempDir(), "bin", "switchboard")
	r := NewRemote("box", "", "")
	var out bytes.Buffer
	err := r.Install(target, InstallOptions{Version: "dev", Hooks: true, Yes: true, Stdout: &out, Stderr: &out})
	if err != nil {
		t.Fatalf("Install() = %v\n%s", err, out.String())
	}
	info, err := os.Stat(target)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("installed file: %v, %v", info, err)
	}
	for _, want := range []string{"like this machine; copying", "switchboard test --version", "switchboard test hooks install --yes"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

// release serves a release with an archive for this machine that holds a shell script as the
// switchboard binary.
func release(t *testing.T, corrupt bool) {
	t.Helper()
	releaseScript(t, corrupt, []byte("#!/bin/sh\necho downloaded \"$@\"\n"))
}

// releaseScript serves a release whose switchboard binary is script.
func releaseScript(t *testing.T, corrupt bool, script []byte) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name string
		data []byte
	}{{"README.md", []byte("readme")}, {"switchboard", script}} {
		tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.data)), Typeflag: tar.TypeReg})
		tw.Write(f.data)
	}
	tw.Close()
	gz.Close()
	archive := buf.Bytes()
	p, err := ParseUname(map[string]string{"linux": "Linux", "darwin": "Darwin", "freebsd": "FreeBSD"}[runtime.GOOS] + " " +
		map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH])
	if err != nil {
		t.Skipf("no release platform for this machine: %v", err)
	}
	name := archiveName("0.1.1", p)
	sum := sha256.Sum256(archive)
	sums := fmt.Sprintf("%s  %s\n", hex.EncodeToString(sum[:]), name)
	if corrupt {
		archive = append(archive, 0)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0.1.1/checksums.txt":
			w.Write([]byte(sums))
		case "/v0.1.1/" + name:
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	oBase, oLocal := releaseBase, localPlatform
	t.Cleanup(func() { releaseBase, localPlatform = oBase, oLocal })
	releaseBase = srv.URL
	localPlatform = Platform{OS: "plan9", Arch: "386"}
}

func TestInstallDownloadsTheReleaseForAnotherPlatform(t *testing.T) {
	fakeSSH(t, "cli")
	release(t, false)
	target := filepath.Join(t.TempDir(), "switchboard")
	var out bytes.Buffer
	if err := NewRemote("box", "", "").Install(target, InstallOptions{Version: "0.1.1", Stdout: &out, Stderr: &out}); err != nil {
		t.Fatalf("Install() = %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "downloading switchboard 0.1.1") || !strings.Contains(out.String(), "downloaded --version") ||
		strings.Contains(out.String(), "hooks") {
		t.Errorf("output:\n%s", out.String())
	}
}

func TestInstallRefusesWhatItCannotVerify(t *testing.T) {
	fakeSSH(t, "cli")
	release(t, true)
	target := filepath.Join(t.TempDir(), "switchboard")
	var out bytes.Buffer
	r := NewRemote("box", "", "")
	if err := r.Install(target, InstallOptions{Version: "v0.1.1", Stdout: &out}); err == nil ||
		!strings.Contains(err.Error(), "does not match its checksum") {
		t.Errorf("corrupt archive: %v", err)
	}
	if err := r.Install(target, InstallOptions{Version: "v0.1.2-0.20261128-abcdef", Stdout: &out}); err == nil ||
		!strings.Contains(err.Error(), "is not a release") {
		t.Errorf("development build: %v", err)
	}
	if err := r.Install(target, InstallOptions{Version: "v0.9.0", Stdout: &out}); err == nil ||
		!strings.Contains(err.Error(), "404") {
		t.Errorf("missing release: %v", err)
	}
	if _, err := os.Stat(target); err == nil {
		t.Error("something was installed")
	}
}

// TestInstallKeepsTheOldBinaryWhenTheNewOneFails covers an upload that breaks off and a binary
// that does not run on the host: the working switchboard there must stay.
func TestInstallKeepsTheOldBinaryWhenTheNewOneFails(t *testing.T) {
	fakeSSH(t, "cli")
	target := filepath.Join(t.TempDir(), "switchboard")
	old := []byte("#!/bin/sh\necho old\n")
	os.WriteFile(target, old, 0o755)

	releaseScript(t, false, []byte("#!/bin/sh\nexit 127\n"))
	var out bytes.Buffer
	err := NewRemote("box", "", "").Install(target, InstallOptions{Version: "0.1.1", Stdout: &out, Stderr: &out})
	if err == nil || !strings.Contains(err.Error(), "does not run there") {
		t.Errorf("binary that does not run: %v", err)
	}
	if data, _ := os.ReadFile(target); !bytes.Equal(data, old) {
		t.Errorf("the old binary was replaced: %q", data)
	}

	release(t, false)
	err = NewRemote("trunc", "", "").Install(target, InstallOptions{Version: "0.1.1", Stdout: &out, Stderr: &out})
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("broken upload: %v", err)
	}
	if data, _ := os.ReadFile(target); !bytes.Equal(data, old) {
		t.Errorf("the old binary was replaced: %q", data)
	}
	if _, err := os.Stat(target + ".new"); err == nil {
		t.Error("the incomplete upload was left behind")
	}
}

// A background process on the host, such as an ssh master, may keep the output pipe open after
// the command ended: Run must still return, and count the command as done.
func TestRunDoesNotWaitForBackgroundProcesses(t *testing.T) {
	fakeSSH(t, "serve")
	r := NewRemote("box", "", self(t))
	var out, errOut bytes.Buffer
	start := time.Now()
	err := r.Run(nil, &out, &errOut, false, "(sleep 30 >&2 &); echo done")
	if err != nil || strings.TrimSpace(out.String()) != "done" {
		t.Errorf("Run() = %v, output %q", err, out.String())
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("Run() took %s", d)
	}
}

func TestOutputGivesUpOnAHangingCommand(t *testing.T) {
	fakeSSH(t, "serve")
	orig := outputTimeout
	t.Cleanup(func() { outputTimeout = orig })
	outputTimeout = 300 * time.Millisecond
	r := NewRemote("box", "", self(t))
	start := time.Now()
	if _, err := r.output("sleep 30"); err == nil {
		t.Error("output() of a hanging command did not fail")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("output() took %s", d)
	}
}
