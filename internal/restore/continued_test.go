package restore

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestConversationContinuedInTheBackground(t *testing.T) {
	const a, b, c = "aaaaaaaa-1111-4111-8111-111111111111", "bbbbbbbb-1111-4111-8111-111111111111", "cccccccc-1111-4111-8111-111111111111"
	dir := t.TempDir()
	write := func(path, text string) {
		t.Helper()
		path = filepath.Join(dir, path)
		os.MkdirAll(filepath.Dir(path), 0o700)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	talk := func(id, text string) { write("projects/x/"+id+".jsonl", text) }
	in := func(id string) string {
		return `{"type":"continued-in","timestamp":"2026-12-30T23:04:52.941Z","sessionId":"x","continuedInSessionId":"` + id + `"}` + "\n"
	}
	said := `{"type":"user","message":{"role":"user","content":"hello"}}` + "\n"
	expect := func(what, id, job string) {
		t.Helper()
		if gotID, gotJob := continued(dir, a); gotID != id || gotJob != job {
			t.Errorf("%s: %s, job %q; want %s, job %q", what, gotID, gotJob, id, job)
		}
	}

	expect("no transcript", a, "")
	talk(a, said)
	expect("never in the background", a, "")
	talk(a, said+`{"type":"assistant","text":"{\"type\":\"continued-in\","}`+"\n")
	expect("only quoted", a, "")
	talk(a, said+in(b)+`{"type":"last-prompt"}`+"\n"+`{"type":"user","isMeta":true}`+"\n")
	talk(b, said)
	expect("the job has ended", b, "")
	write("sessions/1.json", fmt.Sprintf(`{"pid":%d,"sessionId":%q,"kind":"bg"}`, os.Getpid(), b))
	expect("the job runs", b, "bbbbbbbb")
	write("sessions/1.json", fmt.Sprintf(`{"pid":%d,"sessionId":%q,"kind":"interactive"}`, os.Getpid(), b))
	expect("opened in another terminal", b, "")
	talk(b, said+in(c))
	expect("twice", c, "")
	talk(b, said+in(a))
	continued(dir, a) // in a circle, it still ends
	talk(a, said+in(b)+said)
	expect("went on in the terminal", a, "")
}
