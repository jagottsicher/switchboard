package hook

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// hookEvent is an agent hook event that switchboard subscribes to.
type hookEvent struct {
	Name string
	// ToolMatcher marks events whose matcher selects tools; switchboard matches all of them.
	ToolMatcher bool
	// Timeout overrides the timeout of the agent for this event, if the agent limits it.
	Timeout int
	// Suffix follows "hook" in the command, such as " wake" for the hook that wakes the agent
	// for messages.
	Suffix string
	// AsyncRewake runs the hook in the background; exit status 2 wakes the agent.
	AsyncRewake bool
}

// Agent describes how one agent takes hooks: which events switchboard subscribes to, where its
// settings live and how the entries look. All of them run the same `switchboard hook` command,
// which reads the event from stdin.
type Agent struct {
	// Name is the name for --agent; Title is how messages call it.
	Name, Title string
	Events      []hookEvent
	// Timeout is the timeout of the hook command in the unit of the agent. The command finishes
	// in milliseconds; the limit only matters if the disk hangs.
	Timeout int
	// StatusLine marks agents that take switchboard's status line command for the usage limits.
	StatusLine bool
	// EntryName is set for agents that show hooks by name.
	EntryName string
	// Settings returns the path of the file that holds the hooks.
	Settings func() (string, error)
	// OwnFile marks agents that read hooks from every file in a directory. switchboard writes a
	// file of its own there, in the format of GitHub Copilot CLI, instead of merging.
	OwnFile bool
	// NoMouse marks agents whose settings get NoMouseEnv in their "env" section, see
	// mergeNoMouse.
	NoMouse bool
}

// NoMouseEnv switches off the mouse support of Claude Code. Its full-screen interface switches
// mouse tracking on and keeps switching it on while it runs, and screen 4 passes the reports of
// modern terminals on in pieces, so every mouse movement ends up as text such as "35;28;55M" in
// the agent's input. Agents that switchboard starts get it anyway; the settings bring it to
// agents started by hand.
const NoMouseEnv = "CLAUDE_CODE_DISABLE_MOUSE"

// WakeTimeout is the timeout in seconds of the hook that waits for messages. It is an hour longer
// than talk.WaitFor, so that the waiter ends by itself and can say so. Claude Code counts it in
// milliseconds in 32 bits, which leaves room for 24 days.
const WakeTimeout = 14*86400 + 3600

// wakeHook returns the hook that waits in the background from event on, and wakes the agent when a
// message arrives from a colleague of its team. It ends by itself when a newer one starts or the
// agent quits.
func wakeHook(event string) hookEvent {
	return hookEvent{Name: event, Suffix: " wake", AsyncRewake: true, Timeout: WakeTimeout}
}

// Events lists the hook events switchboard installs for Claude Code, in the order they are
// written.
var Events = []hookEvent{
	{Name: "SessionStart"},
	wakeHook("SessionStart"), // an agent that was started or resumed is idle before its first turn
	{Name: "UserPromptSubmit"},
	{Name: "PreToolUse", ToolMatcher: true},
	{Name: "PostToolUse", ToolMatcher: true},
	{Name: "PostToolUseFailure", ToolMatcher: true},
	{Name: "PermissionRequest", ToolMatcher: true},
	{Name: "Notification"},
	{Name: "Stop"},
	wakeHook("Stop"),
	{Name: "StopFailure"},
	wakeHook("StopFailure"), // a turn that fails does not fire Stop
	{Name: "SessionEnd"},
}

// Agents that switchboard can install hooks for. Codex uses event names of Claude Code and its own
// hooks file; Gemini CLI has its own event names, a timeout in milliseconds and the
// hooks in its settings.json.
var (
	ClaudeCode = Agent{Name: "claude", Title: "Claude Code", Events: Events, Timeout: 10, StatusLine: true,
		NoMouse: true, Settings: SettingsPath}
	Codex = Agent{Name: "codex", Title: "Codex", Timeout: 10, Settings: codexPath, Events: []hookEvent{
		{Name: "SessionStart"},
		{Name: "UserPromptSubmit"},
		{Name: "PreToolUse", ToolMatcher: true},
		{Name: "PermissionRequest", ToolMatcher: true},
		{Name: "PostToolUse", ToolMatcher: true},
		{Name: "Stop"},
		// At the end of a turn it is told to read new mail. While idle, it is woken without a hook,
		// see talk/codex.go.
		{Name: "Stop", Suffix: " remind"},
		{Name: "Interrupt", Timeout: 3},
		{Name: "SessionEnd", Timeout: 3},
	}}
	Gemini = Agent{Name: "gemini", Title: "Gemini CLI", Timeout: 10000, EntryName: "switchboard",
		Settings: geminiPath, Events: []hookEvent{
			{Name: "SessionStart"},
			{Name: "BeforeAgent"},
			{Name: "BeforeTool", ToolMatcher: true},
			{Name: "AfterTool", ToolMatcher: true},
			{Name: "Notification"},
			{Name: "AfterAgent"},
			// Gemini CLI cannot be woken while idle; at the end of a turn it is told to read new mail.
			{Name: "AfterAgent", Suffix: " remind"},
			{Name: "SessionEnd"},
		}}
	// Qwen Code takes the hooks of Claude Code in its settings.json, but no hook that wakes it.
	Qwen = Agent{Name: "qwen", Title: "Qwen Code", Timeout: 10, Settings: qwenPath, Events: []hookEvent{
		{Name: "SessionStart"},
		{Name: "UserPromptSubmit"},
		{Name: "PreToolUse", ToolMatcher: true},
		{Name: "PostToolUse", ToolMatcher: true},
		{Name: "PostToolUseFailure", ToolMatcher: true},
		{Name: "PermissionRequest", ToolMatcher: true},
		{Name: "Notification"},
		{Name: "Stop"},
		// Qwen Code cannot be woken while idle; at the end of a turn it is told to read new mail.
		{Name: "Stop", Suffix: " remind"},
		{Name: "StopFailure"},
		{Name: "SessionEnd"},
	}}
	// GitHub Copilot CLI sends the payload of Claude Code for its PascalCase event names; only
	// its notification has no such name. The suffix tells switchboard to answer in its own format.
	Copilot = Agent{Name: "copilot", Title: "GitHub Copilot CLI", Timeout: 10, Settings: copilotPath, OwnFile: true,
		Events: []hookEvent{
			{Name: "SessionStart", Suffix: " copilot"},
			{Name: "UserPromptSubmit", Suffix: " copilot"},
			{Name: "PreToolUse", Suffix: " copilot"},
			{Name: "PostToolUse", Suffix: " copilot"},
			{Name: "PostToolUseFailure", Suffix: " copilot"},
			{Name: "PermissionRequest", Suffix: " copilot"},
			{Name: "notification", Suffix: " copilot"},
			{Name: "Stop", Suffix: " copilot"},
			// Copilot cannot be woken while idle; at the end of a turn it is told to read new mail.
			{Name: "Stop", Suffix: " remind"},
			{Name: "ErrorOccurred", Suffix: " copilot"},
			{Name: "SessionEnd", Suffix: " copilot"},
		}}
	Agents = []Agent{ClaudeCode, Codex, Gemini, Qwen, Copilot}
)

// AgentNamed returns the agent with the given name for --agent.
func AgentNamed(name string) (Agent, error) {
	var names []string
	for _, a := range Agents {
		if a.Name == name {
			return a, nil
		}
		names = append(names, a.Name)
	}
	return Agent{}, fmt.Errorf("unknown agent %q (known: %s, aider)", name, strings.Join(names, ", "))
}

// codexPath returns $CODEX_HOME/hooks.json, by default ~/.codex/hooks.json.
func codexPath() (string, error) {
	if d := os.Getenv("CODEX_HOME"); d != "" {
		return filepath.Join(d, "hooks.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex", "hooks.json"), nil
}

// qwenPath returns ~/.qwen/settings.json.
func qwenPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".qwen", "settings.json"), nil
}

// CopilotHome returns $COPILOT_HOME, by default ~/.copilot.
func CopilotHome() (string, error) {
	if d := os.Getenv("COPILOT_HOME"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".copilot"), nil
}

// copilotPath returns the hooks file of switchboard in the hooks directory of GitHub Copilot CLI.
func copilotPath() (string, error) {
	d, err := CopilotHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "hooks", "switchboard.json"), nil
}

// geminiPath returns ~/.gemini/settings.json.
func geminiPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gemini", "settings.json"), nil
}

// SettingsPath returns the path of the agent's user settings file:
// $CLAUDE_CONFIG_DIR/settings.json if that variable is set, otherwise ~/.claude/settings.json.
func SettingsPath() (string, error) {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return filepath.Join(d, "settings.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "settings.json"), nil
}

// lookPath and executable are swappable for tests.
var (
	lookPath   = exec.LookPath
	executable = os.Executable
)

// Command returns the shell command that the hook settings should run: the absolute path of the
// switchboard binary, shell-quoted, followed by "hook". Paths of temporary builds (go run, test
// binaries) are rejected because they disappear.
func Command() (string, error) {
	path, err := BinaryPath()
	if err != nil {
		return "", err
	}
	return shellQuote(path) + " hook", nil
}

// BinaryPath returns the path of the switchboard binary for the agents' settings: as found in
// the PATH, not with links resolved. Paths of temporary builds are rejected.
func BinaryPath() (string, error) {
	path, err := lookPath("switchboard")
	if err == nil {
		path, err = filepath.Abs(path)
	}
	if err != nil {
		if path, err = executable(); err != nil {
			return "", err
		}
	}
	// The path is written as found, not with links resolved: package managers such as Homebrew
	// link a stable path to a versioned one that an upgrade removes. Only the check for a
	// temporary build looks at the real file.
	real := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		real = resolved
	}
	tmp := filepath.Clean(os.TempDir()) + string(filepath.Separator)
	for _, p := range []string{path, real} {
		if strings.Contains(p, "go-build") || strings.HasPrefix(p, tmp) {
			return "", fmt.Errorf("this is a temporary build of Switchboard (%s); install it first, "+
				"for example with go install, or pass --command", p)
		}
	}
	return path, nil
}

// shellQuote quotes s for sh if it contains anything but safe characters.
func shellQuote(s string) string {
	safe := s != ""
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/._-+:@%", r)) {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// IsSwitchboardCommand reports whether a hook command runs `switchboard hook` or `swb hook`,
// with any path.
func IsSwitchboardCommand(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	for _, mode := range []string{" wake", " remind", " copilot"} {
		cmd = strings.TrimSuffix(cmd, mode)
	}
	rest, ok := strings.CutSuffix(cmd, " hook")
	if !ok {
		return false
	}
	rest = strings.TrimSpace(rest)
	if hasShellOperator(rest) {
		// A command of the user's that runs switchboard at its end, such as "pre.sh; switchboard
		// hook", is not switchboard's: replacing or removing it would take the user's part too.
		return false
	}
	rest = strings.Trim(rest, `'"`)
	base := filepath.Base(rest)
	return base == "switchboard" || base == "swb"
}

// hasShellOperator reports whether s, a part of a shell command, contains something outside
// quotes that joins commands or substitutes one: ; & | a line break, $( or a backquote.
func hasShellOperator(s string) bool {
	var quote rune
	prev := rune(0)
	for _, r := range s {
		switch {
		case quote == '\'':
			if r == '\'' {
				quote = 0
			}
		case quote == '"':
			if r == '"' && prev != '\\' {
				quote = 0
			}
			if r == '`' || (r == '(' && prev == '$') {
				return true
			}
		case r == '\'' || r == '"':
			quote = r
		case strings.ContainsRune(";&|\n`", r), r == '(' && prev == '$':
			return true
		}
		prev = r
	}
	return false
}

// StatusLineCommand returns the status line command for the switchboard of hookCommand, a command
// that ends in " hook". If then is not empty, the status line command runs it and passes its
// output through.
func StatusLineCommand(hookCommand, then string) string {
	c := strings.TrimSuffix(strings.TrimSpace(hookCommand), " hook") + " statusline"
	if then != "" {
		c += " --then " + shellQuote(then)
	}
	return c
}

// parseStatusLineCommand reports whether cmd is a status line command of switchboard, with any
// path, and returns the command it passes through.
func parseStatusLineCommand(cmd string) (then string, ok bool) {
	cmd = strings.TrimSpace(cmd)
	i := strings.Index(cmd, " statusline")
	if i < 0 {
		return "", false
	}
	prefix := strings.TrimSpace(cmd[:i])
	if hasShellOperator(prefix) {
		return "", false
	}
	base := filepath.Base(strings.Trim(prefix, `'"`))
	if base != "switchboard" && base != "swb" {
		return "", false
	}
	rest := cmd[i+len(" statusline"):]
	if rest == "" {
		return "", true
	}
	arg, found := strings.CutPrefix(rest, " --then ")
	if !found {
		return "", false
	}
	then, ok = shellUnquote(strings.TrimSpace(arg))
	return then, ok
}

// shellUnquote reverses shellQuote.
func shellUnquote(s string) (string, bool) {
	if s == "" {
		return "", false
	}
	if shellQuote(s) == s {
		return s, true
	}
	if len(s) < 2 || s[0] != '\'' || s[len(s)-1] != '\'' {
		return "", false
	}
	out := strings.ReplaceAll(s[1:len(s)-1], `'\''`, "'")
	if shellQuote(out) != s {
		return "", false
	}
	return out, true
}

// hookEntry is one command hook in the settings.
type hookEntry struct {
	Name        string `json:"name,omitempty"`
	Type        string `json:"type"`
	Command     string `json:"command"`
	Timeout     int    `json:"timeout,omitempty"`
	AsyncRewake bool   `json:"asyncRewake,omitempty"`
}

// matcherGroup is one entry in the list of an event.
type matcherGroup struct {
	Matcher string      `json:"matcher,omitempty"`
	Hooks   []hookEntry `json:"hooks"`
}

func (a Agent) ourGroup(ev hookEvent, command string) matcherGroup {
	timeout := a.Timeout
	if ev.Timeout != 0 {
		timeout = ev.Timeout
	}
	g := matcherGroup{Hooks: []hookEntry{{Name: a.EntryName, Type: "command", Command: command + ev.Suffix,
		Timeout: timeout, AsyncRewake: ev.AsyncRewake}}}
	if ev.ToolMatcher {
		g.Matcher = "*"
	}
	return g
}

// copilotEntry is one hook in the format of GitHub Copilot CLI.
type copilotEntry struct {
	Type       string `json:"type"`
	Bash       string `json:"bash"`
	TimeoutSec int    `json:"timeoutSec"`
}

// ownFile returns the hooks file of an agent with OwnFile.
func (a Agent) ownFile(command string) ([]byte, error) {
	hooks := object{}
	lists := map[string][]copilotEntry{}
	var names []string
	for _, ev := range a.Events {
		if _, ok := lists[ev.Name]; !ok {
			names = append(names, ev.Name)
		}
		timeout := a.Timeout
		if ev.Timeout != 0 {
			timeout = ev.Timeout
		}
		lists[ev.Name] = append(lists[ev.Name], copilotEntry{Type: "command", Bash: command + ev.Suffix, TimeoutSec: timeout})
	}
	for _, name := range names {
		raw, err := marshalJSON(lists[name])
		if err != nil {
			return nil, err
		}
		hooks = hooks.set(name, raw)
	}
	raw, err := hooks.marshal()
	if err != nil {
		return nil, err
	}
	return indent(object{{Key: "version", Value: json.RawMessage("1")}, {Key: "hooks", Value: raw}})
}

// Snippet returns the settings fragment with all switchboard hooks for Claude Code.
func Snippet(command string) ([]byte, error) { return ClaudeCode.Snippet(command) }

// Snippet returns the settings fragment with all switchboard hooks for the agent, for
// `hooks print`.
func (a Agent) Snippet(command string) ([]byte, error) {
	if a.OwnFile {
		return a.ownFile(command)
	}
	hooks := object{}
	groups := map[string][]matcherGroup{}
	var names []string
	for _, ev := range a.Events {
		if _, ok := groups[ev.Name]; !ok {
			names = append(names, ev.Name)
		}
		groups[ev.Name] = append(groups[ev.Name], a.ourGroup(ev, command))
	}
	for _, name := range names {
		raw, err := marshalJSON(groups[name])
		if err != nil {
			return nil, err
		}
		hooks = hooks.set(name, raw)
	}
	hooksRaw, err := hooks.marshal()
	if err != nil {
		return nil, err
	}
	root := object{{Key: "hooks", Value: hooksRaw}}
	if a.StatusLine {
		sl, err := marshalJSON(statusLine{Type: "command", Command: StatusLineCommand(command, "")})
		if err != nil {
			return nil, err
		}
		root = root.set("statusLine", sl)
	}
	if a.NoMouse {
		if root, err = mergeNoMouse(root); err != nil {
			return nil, err
		}
	}
	return indent(root)
}

// mergeNoMouse sets NoMouseEnv to "1" in the "env" section of root, unless the section names
// it already: a value the user chose, such as "0", stays. Removing the hooks leaves the
// variable alone, since it is a setting of its own that the user may want to keep.
func mergeNoMouse(root object) (object, error) {
	env := object{}
	if raw, ok := root.get("env"); ok {
		var err error
		if env, err = parseObject(raw); err != nil {
			return nil, fmt.Errorf(`"env" is not a JSON object: %w`, err)
		}
		if _, ok := env.get(NoMouseEnv); ok {
			return root, nil
		}
	}
	raw, err := env.set(NoMouseEnv, json.RawMessage(`"1"`)).marshal()
	if err != nil {
		return nil, err
	}
	return root.set("env", raw), nil
}

// SetsNoMouse reports whether merging the hooks into settings adds NoMouseEnv to them.
func (a Agent) SetsNoMouse(settings []byte) bool {
	if !a.NoMouse {
		return false
	}
	root := object{}
	if len(bytes.TrimSpace(settings)) > 0 {
		var err error
		if root, err = parseObject(settings); err != nil {
			return false
		}
	}
	if raw, ok := root.get("env"); ok {
		env, err := parseObject(raw)
		if err != nil {
			return false
		}
		_, ok := env.get(NoMouseEnv)
		return !ok
	}
	return true
}

// statusLine is the status line setting as switchboard writes it.
type statusLine struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// mergeStatusLine sets the status line command of switchboard in root, or removes it if remove is
// set. A status line command of the user is kept: switchboard's command runs it and passes its
// output through, and removing switchboard's command puts it back. Other status line settings,
// such as padding, stay as they are.
func mergeStatusLine(root object, hookCommand string, remove bool) (object, error) {
	sl := object{}
	then, ours := "", false
	if raw, ok := root.get("statusLine"); ok {
		var err error
		if sl, err = parseObject(raw); err != nil {
			return nil, fmt.Errorf(`"statusLine" is not a JSON object: %w`, err)
		}
		var cmd string
		if c, ok := sl.get("command"); ok {
			if err := json.Unmarshal(c, &cmd); err != nil {
				return nil, fmt.Errorf("statusLine.command: %w", err)
			}
		}
		if then, ours = parseStatusLineCommand(cmd); !ours {
			then = cmd
		}
	}
	str := func(v string) json.RawMessage {
		raw, _ := marshalJSON(v)
		return raw
	}
	switch {
	case remove && !ours:
		return root, nil
	case remove && then == "":
		return root.del("statusLine"), nil
	case remove:
		sl = sl.set("command", str(then))
	default:
		sl = sl.set("type", str("command")).set("command", str(StatusLineCommand(hookCommand, then)))
	}
	raw, err := sl.marshal()
	if err != nil {
		return nil, err
	}
	return root.set("statusLine", raw), nil
}

// Merge returns settings with all switchboard hooks removed and, unless remove is set, added again
// with command. All other content keeps its order and values. changed reports whether the result
// differs from the input in substance.
func Merge(settings []byte, command string, remove bool) (out []byte, changed bool, err error) {
	return ClaudeCode.Merge(settings, command, remove)
}

// Merge does what the function Merge does, for the agent a.
func (a Agent) Merge(settings []byte, command string, remove bool) (out []byte, changed bool, err error) {
	if a.OwnFile {
		// The file belongs to switchboard alone. Removing leaves a file without hooks.
		if remove {
			out, err = indent(object{{Key: "version", Value: json.RawMessage("1")}, {Key: "hooks", Value: json.RawMessage("{}")}})
		} else {
			out, err = a.ownFile(command)
		}
		if err != nil {
			return nil, false, err
		}
		return out, !sameJSON(settings, out), nil
	}
	root := object{}
	if len(bytes.TrimSpace(settings)) > 0 {
		if root, err = parseObject(settings); err != nil {
			return nil, false, fmt.Errorf("settings file is not a JSON object: %w", err)
		}
	}
	hooks := object{}
	if raw, ok := root.get("hooks"); ok {
		if hooks, err = parseObject(raw); err != nil {
			return nil, false, fmt.Errorf(`"hooks" is not a JSON object: %w`, err)
		}
	}

	// Remove existing switchboard entries from every event.
	var cleaned object
	for _, kv := range hooks {
		raw, err := withoutSwitchboard(kv.Value)
		if err != nil {
			return nil, false, fmt.Errorf("hooks.%s: %w", kv.Key, err)
		}
		if raw != nil {
			cleaned = append(cleaned, member{Key: kv.Key, Value: raw})
		}
	}
	hooks = cleaned

	if !remove {
		for _, ev := range a.Events {
			var groups []json.RawMessage
			if raw, ok := hooks.get(ev.Name); ok {
				if err := json.Unmarshal(raw, &groups); err != nil {
					return nil, false, fmt.Errorf("hooks.%s: %w", ev.Name, err)
				}
			}
			g, err := marshalJSON(a.ourGroup(ev, command))
			if err != nil {
				return nil, false, err
			}
			groups = append(groups, g)
			raw, err := marshalJSON(groups)
			if err != nil {
				return nil, false, err
			}
			hooks = hooks.set(ev.Name, raw)
		}
	}

	if a.StatusLine {
		if root, err = mergeStatusLine(root, command, remove); err != nil {
			return nil, false, err
		}
	}
	if a.NoMouse && !remove {
		if root, err = mergeNoMouse(root); err != nil {
			return nil, false, err
		}
	}
	if len(hooks) == 0 {
		root = root.del("hooks")
	} else {
		raw, err := hooks.marshal()
		if err != nil {
			return nil, false, err
		}
		root = root.set("hooks", raw)
	}
	out, err = indent(root)
	if err != nil {
		return nil, false, err
	}
	return out, !sameJSON(settings, out), nil
}

// withoutSwitchboard removes switchboard commands from the list of one event. It returns nil if
// the list is empty afterwards. Groups that held only switchboard commands are dropped; other
// groups and entries stay untouched.
func withoutSwitchboard(raw json.RawMessage) (json.RawMessage, error) {
	var groups []json.RawMessage
	if err := json.Unmarshal(raw, &groups); err != nil {
		return nil, err
	}
	var kept []json.RawMessage
	for _, g := range groups {
		obj, err := parseObject(g)
		if err != nil {
			kept = append(kept, g)
			continue
		}
		hooksRaw, ok := obj.get("hooks")
		if !ok {
			kept = append(kept, g)
			continue
		}
		var entries []json.RawMessage
		if err := json.Unmarshal(hooksRaw, &entries); err != nil {
			kept = append(kept, g)
			continue
		}
		var keptEntries []json.RawMessage
		for _, e := range entries {
			var h struct {
				Command string `json:"command"`
			}
			if json.Unmarshal(e, &h) == nil && IsSwitchboardCommand(h.Command) {
				continue
			}
			keptEntries = append(keptEntries, e)
		}
		if len(keptEntries) == len(entries) {
			kept = append(kept, g)
			continue
		}
		if len(keptEntries) == 0 {
			continue
		}
		newHooks, err := marshalJSON(keptEntries)
		if err != nil {
			return nil, err
		}
		g, err = obj.set("hooks", newHooks).marshal()
		if err != nil {
			return nil, err
		}
		kept = append(kept, g)
	}
	if len(kept) == 0 {
		return nil, nil
	}
	return marshalJSON(kept)
}

// sameJSON reports whether a and b hold the same JSON value; an empty input counts as {}.
func sameJSON(a, b []byte) bool {
	norm := func(d []byte) (any, error) {
		if len(bytes.TrimSpace(d)) == 0 {
			d = []byte("{}")
		}
		var v any
		err := json.Unmarshal(d, &v)
		return v, err
	}
	va, errA := norm(a)
	vb, errB := norm(b)
	if errA != nil || errB != nil {
		return false
	}
	ja, _ := json.Marshal(va)
	jb, _ := json.Marshal(vb)
	return bytes.Equal(ja, jb)
}

// member is one key-value pair of a JSON object.
type member struct {
	Key   string
	Value json.RawMessage
}

// object is a JSON object that keeps the order of its members.
type object []member

func parseObject(data []byte) (object, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, errors.New("expected an object")
	}
	var obj object
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := tok.(string)
		if !ok {
			return nil, errors.New("expected an object key")
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, err
		}
		obj = append(obj, member{Key: key, Value: val})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, errors.New("unexpected data after the object")
	}
	return obj, nil
}

func (o object) get(key string) (json.RawMessage, bool) {
	for _, m := range o {
		if m.Key == key {
			return m.Value, true
		}
	}
	return nil, false
}

func (o object) set(key string, val json.RawMessage) object {
	for i, m := range o {
		if m.Key == key {
			out := append(object(nil), o...)
			out[i].Value = val
			return out
		}
	}
	return append(append(object(nil), o...), member{Key: key, Value: val})
}

func (o object) del(key string) object {
	var out object
	for _, m := range o {
		if m.Key != key {
			out = append(out, m)
		}
	}
	return out
}

func (o object) marshal() (json.RawMessage, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := marshalJSON(m.Key)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(m.Value)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// marshalJSON is json.Marshal without the escaping of <, > and &, so that the user's own commands
// keep their text when switchboard rewrites a settings file.
func marshalJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

func indent(o object) ([]byte, error) {
	raw, err := o.marshal()
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := json.Indent(&b, raw, "", "  "); err != nil {
		return nil, err
	}
	b.WriteByte('\n')
	return b.Bytes(), nil
}

// WriteSettings writes data to the settings file at path. A symlinked file is written through to
// its target, the file mode is kept, and an existing file is first copied to backup (if backup
// is not empty). The write is atomic.
func WriteSettings(path string, data []byte, backup string) error {
	target := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		target = resolved
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	mode := os.FileMode(0o600)
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm()
		if backup != "" {
			old, err := os.ReadFile(target)
			if err != nil {
				return err
			}
			if err := os.WriteFile(backup, old, mode); err != nil {
				return fmt.Errorf("writing backup: %w", err)
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

// MergeAllow adds rule to permissions.allow of a settings file, or removes it with remove, and
// keeps everything else as it is.
func MergeAllow(settings []byte, rule string, remove bool) (out []byte, changed bool, err error) {
	root, err := parseObject(nonEmpty(settings))
	if err != nil {
		return nil, false, err
	}
	perms := object{}
	if raw, ok := root.get("permissions"); ok {
		if perms, err = parseObject(raw); err != nil {
			return nil, false, fmt.Errorf(`"permissions": %w`, err)
		}
	}
	var allow []json.RawMessage
	if raw, ok := perms.get("allow"); ok {
		if err := json.Unmarshal(raw, &allow); err != nil {
			return nil, false, fmt.Errorf(`"permissions.allow": %w`, err)
		}
	}
	quoted, _ := marshalJSON(rule)
	var kept []json.RawMessage
	found := false
	for _, a := range allow {
		var v string
		if json.Unmarshal(a, &v) == nil && v == rule {
			found = true
			if remove {
				continue
			}
		}
		kept = append(kept, a)
	}
	if !found && !remove {
		kept = append(kept, quoted)
	}
	if (found && !remove) || (!found && remove) {
		return settings, false, nil
	}
	if len(kept) == 0 {
		perms = perms.del("allow")
	} else {
		raw, err := marshalJSON(kept)
		if err != nil {
			return nil, false, err
		}
		perms = perms.set("allow", raw)
	}
	if len(perms) == 0 {
		root = root.del("permissions")
	} else {
		raw, err := perms.marshal()
		if err != nil {
			return nil, false, err
		}
		root = root.set("permissions", raw)
	}
	out, err = indent(root)
	return out, err == nil, err
}

// MCPServer is an entry of mcpServers in a JSON settings file.
type MCPServer struct {
	// Type is "local" for GitHub Copilot CLI; the others need none.
	Type    string            `json:"type,omitempty"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
	// Tools lists the tools that GitHub Copilot CLI offers the agent.
	Tools []string `json:"tools,omitempty"`
}

// MergeMCPServer sets mcpServers.NAME of a settings file to server, or removes it with remove.
func MergeMCPServer(settings []byte, name string, server MCPServer, remove bool) (out []byte, changed bool, err error) {
	root, err := parseObject(nonEmpty(settings))
	if err != nil {
		return nil, false, err
	}
	servers := object{}
	if raw, ok := root.get("mcpServers"); ok {
		if servers, err = parseObject(raw); err != nil {
			return nil, false, fmt.Errorf(`"mcpServers": %w`, err)
		}
	}
	if remove {
		if _, ok := servers.get(name); !ok {
			return settings, false, nil
		}
		servers = servers.del(name)
	} else {
		raw, err := marshalJSON(server)
		if err != nil {
			return nil, false, err
		}
		servers = servers.set(name, raw)
	}
	if len(servers) == 0 {
		root = root.del("mcpServers")
	} else {
		raw, err := servers.marshal()
		if err != nil {
			return nil, false, err
		}
		root = root.set("mcpServers", raw)
	}
	out, err = indent(root)
	if err != nil {
		return nil, false, err
	}
	return out, !sameJSON(settings, out), nil
}

func nonEmpty(data []byte) []byte {
	if len(bytes.TrimSpace(data)) == 0 {
		return []byte("{}")
	}
	return data
}
