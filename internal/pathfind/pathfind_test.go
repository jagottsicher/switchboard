package pathfind

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeWSL makes the package believe it runs under WSL and translates a Windows path the way
// wslpath -u would, for a test that does not have wslpath or a real WSL install.
func fakeWSL(t *testing.T, root string) {
	t.Helper()
	origIsWSL, origWSLPath := isWSL, wslpath
	isWSL = func() bool { return true }
	wslpath = func(p string) (string, error) {
		// A real wslpath lower-cases the drive letter and turns "C:\a\b" into "/mnt/c/a/b"; this
		// fake only needs to turn the one drive letter the tests use into root, which stands in
		// for the WSL automount point so the test does not depend on where that actually is.
		rest := strings.TrimPrefix(p, `C:\`)
		rest = strings.ReplaceAll(rest, `\`, "/")
		return filepath.Join(root, rest), nil
	}
	t.Cleanup(func() { isWSL, wslpath = origIsWSL, origWSLPath })
}

func write(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestScanPOSIX(t *testing.T) {
	dir := t.TempDir()
	plain := write(t, dir, "screenshot.png")
	spaced := write(t, dir, "My Pictures/foo bar.png")

	cases := []struct {
		name string
		text string
		want string
	}{
		{"bare absolute path", "here: " + plain + " please", plain},
		{"backslash-escaped space", "drop: " + strings.ReplaceAll(spaced, " ", `\ `), spaced},
		{"single-quoted path", "drop: '" + spaced + "'", spaced},
		{"double-quoted path", `drop: "` + spaced + `"`, spaced},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			found := Scan(c.text)
			if len(found) != 1 || found[0].Resolved != c.want {
				t.Fatalf("Scan(%q) = %+v, want one match resolving to %q", c.text, found, c.want)
			}
		})
	}
}

func TestScanHomeTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := write(t, home, "pic.png")
	found := Scan("look at ~/pic.png now")
	if len(found) != 1 || found[0].Resolved != path {
		t.Fatalf("Scan with ~/ = %+v, want one match resolving to %q", found, path)
	}
}

func TestScanWindowsQuoted(t *testing.T) {
	dir := t.TempDir()
	fakeWSL(t, dir)
	resolved := write(t, dir, "Users/Example/OneDrive - Example Org GmbH/Bilder/1234567890123.jpg")

	text := `hier das bild "C:\Users\Example\OneDrive - Example Org GmbH\Bilder\1234567890123.jpg" bitte ansehen`
	found := Scan(text)
	if len(found) != 1 || found[0].Resolved != resolved {
		t.Fatalf("Scan(quoted) = %+v, want one match resolving to %q", found, resolved)
	}
	if !strings.Contains(text, found[0].Match) || !strings.HasPrefix(found[0].Match, `"`) {
		t.Fatalf("Match %q should be the quoted substring", found[0].Match)
	}
}

func TestScanWindowsUnquoted(t *testing.T) {
	dir := t.TempDir()
	fakeWSL(t, dir)
	resolved := write(t, dir, "Users/Example/OneDrive - Example Org GmbH/Bilder/1234567890123.jpg")

	text := `hier das bild C:\Users\Example\OneDrive - Example Org GmbH\Bilder\1234567890123.jpg` +
		` bitte ansehen`
	found := Scan(text)
	if len(found) != 1 || found[0].Resolved != resolved {
		t.Fatalf("Scan(unquoted) = %+v, want one match resolving to %q", found, resolved)
	}
	if strings.Contains(found[0].Match, "bitte") {
		t.Fatalf("Match %q should not have grown past the real path", found[0].Match)
	}
}

func TestScanWindowsWithoutWSLDoesNotMatch(t *testing.T) {
	// No fakeWSL here: WSL_DISTRO_NAME is whatever the test host has, which must not leak in.
	t.Setenv("WSL_DISTRO_NAME", "")
	text := `hier das bild "C:\Users\Example\OneDrive - Example Org GmbH\Bilder\1234567890123.jpg"`
	if found := Scan(text); len(found) != 0 {
		t.Fatalf("Scan without WSL = %+v, want no match", found)
	}
}

func TestScanRejectsDirectoriesAndMissingFiles(t *testing.T) {
	dir := t.TempDir()
	if found := Scan("a directory: " + dir); len(found) != 0 {
		t.Fatalf("Scan(directory) = %+v, want no match", found)
	}
	if found := Scan("missing: /no/such/file-" + fmt.Sprint(os.Getpid())); len(found) != 0 {
		t.Fatalf("Scan(missing) = %+v, want no match", found)
	}
}

func TestScanMultiplePaths(t *testing.T) {
	dir := t.TempDir()
	a := write(t, dir, "a.png")
	b := write(t, dir, "b.png")
	found := Scan("two files: " + a + " and " + b)
	if len(found) != 2 {
		t.Fatalf("Scan(two files) = %+v, want 2 matches", found)
	}
	got := map[string]bool{found[0].Resolved: true, found[1].Resolved: true}
	if !got[a] || !got[b] {
		t.Fatalf("Scan(two files) = %+v, want %q and %q", found, a, b)
	}
}

func TestScanDoesNotDoubleMatchAQuotedSegment(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "a b.png")
	found := Scan(`drop: "` + path + `" thanks`)
	if len(found) != 1 {
		t.Fatalf("Scan(quoted) = %+v, want exactly one match", found)
	}
}

func TestScanNoAnchorNoMatch(t *testing.T) {
	// A relative name that happens to exist in the current directory must not match: only
	// anchored paths (/, ~/, a drive letter, a UNC share) are candidates.
	dir := t.TempDir()
	write(t, dir, "notes.txt")
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })
	if found := Scan("see notes.txt for details"); len(found) != 0 {
		t.Fatalf("Scan(relative name) = %+v, want no match", found)
	}
}
