package hook

import (
	"bytes"
	"testing"

	"github.com/jagottsicher/switchboard/internal/state"
)

// FuzzHandle feeds arbitrary payloads to the hook: it must never panic, whatever an agent sends.
func FuzzHandle(f *testing.F) {
	f.Add([]byte(`{"hook_event_name":"PermissionRequest","tool_name":"Bash"}`))
	f.Add([]byte(`{"hook_event_name":"Notification","notification_type":"permission_prompt","message":"x"}`))
	f.Add([]byte(`{"hook_event_name":"Stop"}`))
	f.Add([]byte(`not json`))
	f.Fuzz(func(t *testing.T, payload []byte) {
		store, err := state.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		env := map[string]string{"STY": "1.fuzz", "WINDOW": "0"}
		Handle(store, bytes.NewReader(payload), func(k string) string { return env[k] })
	})
}
