package guests

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzParseKey and FuzzLoad check that no key line and no guests.toml makes switchboard panic.
func FuzzParseKey(f *testing.F) {
	f.Add("ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAII+nYLb0WeFb0hYdCN1ahOuu5luH/ZU6cURTr948AXQP anna")
	f.Add(`command="x" ssh-rsa AAAA`)
	f.Fuzz(func(t *testing.T, line string) { ParseKey(line) })
}

func FuzzLoad(f *testing.F) {
	f.Add("[[guest]]\nname = \"anna\"\nkeys = []\n[[share]]\nsession = \"*\"\nguest = \"anna\"\nallow = \"view\"\n")
	f.Fuzz(func(t *testing.T, content string) {
		p := filepath.Join(t.TempDir(), "guests.toml")
		os.WriteFile(p, []byte(content), 0o600)
		if file, err := Load(p); err == nil {
			for _, s := range file.Shares {
				file.Access(s.Guest, "1."+s.Session, "")
			}
		}
	})
}
