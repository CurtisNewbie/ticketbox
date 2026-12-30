// Seam: Spawn launcher — tmux CLI output parsing, binary resolution and error classification
// against fake executables and a fake login shell.
package spawn

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestNewWindowArgsUseExactSessionTarget(t *testing.T) {
	req := WindowRequest{
		TmuxBinary: "/bin/tmux",
		Session:    "main",
		WindowName: "myhome-12345678",
		WorkDir:    "/work",
		Env:        []string{"TICKETBOX_SESSION_ID=ses_test", "TICKETBOX_PROMPT=p"},
		Command:    `exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID" --prompt "$TICKETBOX_PROMPT"`,
	}
	got := newWindowArgs(req)
	want := []string{
		"new-window",
		"-P", "-F", "#{window_id}",
		"-t", "=main:",
		"-n", "myhome-12345678",
		"-c", "/work",
		"-e", "TICKETBOX_SESSION_ID=ses_test",
		"-e", "TICKETBOX_PROMPT=p",
		`exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID" --prompt "$TICKETBOX_PROMPT"`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("args = %q, want %q", got, want)
	}
}

func writeFakeExecutable(t *testing.T, name, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake executable %s: %v", name, err)
	}
	return path
}

func fakeLoginShell(t *testing.T, pathValue string) string {
	t.Helper()
	shell := writeFakeExecutable(t, "fake-shell", "#!/bin/sh\nprintf 'profile noise\\n'\nprintf '%s\\n' \"$FAKE_LOGIN_PATH\"\n")
	t.Setenv("SHELL", shell)
	t.Setenv("FAKE_LOGIN_PATH", pathValue)
	return shell
}

func TestParseAgentWindowsParsesPanesFromSixColumnLines(t *testing.T) {
	out := strings.Join([]string{
		"dev\t@1\twindow one\t0\t100\t/dev/ttys001",
		"dev\t@1\twindow one\t1\t101\tttys002",
		"dev\t@2\twindow two\t0\t200\t/dev/ttys003",
		"dev\t@3\twindow three\t1\t300\t/dev/ttys004",
		"dev\t@3\twindow three\t1\t301\t/dev/ttys005",
	}, "\n")
	got, err := parseAgentWindows(out)
	if err != nil {
		t.Fatalf("parseAgentWindows: %v", err)
	}
	want := []AgentWindow{
		{
			Session: "dev", WindowId: "@1", WindowName: "window one", Dead: false,
			Panes: []AgentPane{{Pid: 100, Tty: "/dev/ttys001"}, {Pid: 101, Tty: "ttys002"}},
		},
		{
			Session: "dev", WindowId: "@2", WindowName: "window two", Dead: false,
			Panes: []AgentPane{{Pid: 200, Tty: "/dev/ttys003"}},
		},
		{
			Session: "dev", WindowId: "@3", WindowName: "window three", Dead: true,
			Panes: []AgentPane{{Pid: 300, Tty: "/dev/ttys004"}, {Pid: 301, Tty: "/dev/ttys005"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("windows = %+v, want %+v", got, want)
	}
	for _, bad := range []string{
		"dev\t@1\twindow\t0\tnotapid\t/dev/ttys001",
		"dev\t@1\twindow\t0\t100",
	} {
		if _, err := parseAgentWindows(bad); err == nil {
			t.Fatalf("parseAgentWindows(%q) succeeded, want error", bad)
		}
	}
}

func TestParseAgentProcessesSkipsMalformedLines(t *testing.T) {
	out := strings.Join([]string{
		"  123   1 ttys001 /opt/homebrew/bin/opencode --session ses_abc --prompt hi there\r",
		"  124 100 ?? -zsh",
		"",
		"not a process line",
		"  125 100 ttys002 opencode --session ses_other",
	}, "\n")
	got := parseAgentProcesses(out)
	want := []AgentProcess{
		{Pid: 123, Ppid: 1, Tty: "ttys001", Args: "/opt/homebrew/bin/opencode --session ses_abc --prompt hi there"},
		{Pid: 124, Ppid: 100, Tty: "??", Args: "-zsh"},
		{Pid: 125, Ppid: 100, Tty: "ttys002", Args: "opencode --session ses_other"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("processes = %+v, want %+v", got, want)
	}
}

func TestListProcessesCallsFakePSAndParsesOutput(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '  123   1 ttys001 /opt/bin/opencode --session ses_abc --prompt hi\\n'\nprintf '  456 100 ?? -zsh\\n'\n"
	if err := os.WriteFile(filepath.Join(dir, "ps"), []byte(script), 0o755); err != nil {
		t.Fatalf("write fake ps: %v", err)
	}
	t.Setenv("PATH", dir)
	got, err := SystemLauncher{}.ListProcesses()
	if err != nil {
		t.Fatalf("ListProcesses: %v", err)
	}
	want := []AgentProcess{
		{Pid: 123, Ppid: 1, Tty: "ttys001", Args: "/opt/bin/opencode --session ses_abc --prompt hi"},
		{Pid: 456, Ppid: 100, Tty: "??", Args: "-zsh"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("processes = %+v, want %+v", got, want)
	}
}

func TestParseAgentWindowsParsesPanesAndMergesDuplicateWindowDeadState(t *testing.T) {
	out := strings.Join([]string{
		"dev\t@1\twindow one\t0",
		"",
		"dev\t@2\twindow two\t1",
		"dev\t@1\twindow one\t1",
		"other\t@3\twindow three\t 0 \r",
	}, "\n")
	got, err := parseAgentWindows(out)
	if err != nil {
		t.Fatalf("parseAgentWindows: %v", err)
	}
	want := []AgentWindow{
		{Session: "dev", WindowId: "@1", WindowName: "window one", Dead: false},
		{Session: "dev", WindowId: "@2", WindowName: "window two", Dead: true},
		{Session: "other", WindowId: "@3", WindowName: "window three", Dead: false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("windows = %+v, want %+v", got, want)
	}
	empty, err := parseAgentWindows("\n \r\n")
	if err != nil {
		t.Fatalf("parseAgentWindows blank: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("blank windows = %#v, want empty non-nil slice", empty)
	}
}

func TestParseAgentWindowsRejectsMalformedLinesAndDeadValues(t *testing.T) {
	for _, out := range []string{"dev\t@1\twindow", "dev\t@1\twindow\tmaybe"} {
		if _, err := parseAgentWindows(out); err == nil {
			t.Fatalf("parseAgentWindows(%q) succeeded, want error", out)
		}
	}
}

func TestListWindowsCallsFakeTmuxAndParsesOutput(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf 'dev\\t@1\\twin\\t0\\n'\n")
	got, err := SystemLauncher{}.ListWindows(tmux)
	if err != nil {
		t.Fatalf("ListWindows: %v", err)
	}
	want := []AgentWindow{{Session: "dev", WindowId: "@1", WindowName: "win"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("windows = %+v, want %+v", got, want)
	}
}

func TestListWindowsTreatsNoServerAndNoSessionsAsEmpty(t *testing.T) {
	for _, message := range []string{"no server running on /tmp/tmux-501/default", "No sessions"} {
		t.Run(message, func(t *testing.T) {
			tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' '"+message+"' >&2\nexit 1\n")
			got, err := SystemLauncher{}.ListWindows(tmux)
			if err != nil {
				t.Fatalf("ListWindows err = %v, want nil", err)
			}
			if got == nil || len(got) != 0 {
				t.Fatalf("windows = %#v, want empty non-nil slice", got)
			}
		})
	}
}

func TestListWindowsKeepsOtherFailuresAsToolUnavailable(t *testing.T) {
	for _, message := range []string{
		"permission denied",
		"error connecting to /tmp/tmux-501/default (No such file or directory)",
	} {
		t.Run(message, func(t *testing.T) {
			tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' '"+message+"' >&2\nexit 1\n")
			_, err := SystemLauncher{}.ListWindows(tmux)
			if err == nil {
				t.Fatal("ListWindows succeeded, want tool-unavailable error")
			}
			if !errors.Is(err, ErrToolUnavailable) {
				t.Fatalf("error = %v, want %v", err, ErrToolUnavailable)
			}
			if !strings.Contains(err.Error(), "tmux list-panes failed") || !strings.Contains(err.Error(), message) {
				t.Fatalf("error = %v, want list-panes context and stderr detail %q", err, message)
			}
		})
	}
}

func TestListWindowsKeepsMalformedOutputAsToolUnavailable(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf 'dev\\t@1\\twin\\t0\\tnotapid\\t/dev/ttys001\\n'\n")
	_, err := SystemLauncher{}.ListWindows(tmux)
	if err == nil {
		t.Fatal("ListWindows succeeded, want tool-unavailable error")
	}
	if !errors.Is(err, ErrToolUnavailable) {
		t.Fatalf("error = %v, want %v", err, ErrToolUnavailable)
	}
	if !strings.Contains(err.Error(), "tmux list-panes output could not be parsed") {
		t.Fatalf("error = %v, want parse error detail", err)
	}
}

func TestWindowListAndShowAgentArgs(t *testing.T) {
	if got := windowListArgs(); !slices.Equal(got, []string{"list-panes", "-a", "-F", windowListFormat}) {
		t.Fatalf("windowListArgs = %q", got)
	}
	if got := clientListArgs(); !slices.Equal(got, []string{"list-clients", "-F", "#{client_tty}"}) {
		t.Fatalf("clientListArgs = %q", got)
	}
	if got := selectWindowArgs("dev", "@1"); !slices.Equal(got, []string{"select-window", "-t", "=dev:@1"}) {
		t.Fatalf("selectWindowArgs = %q", got)
	}
	if got := switchClientArgs("/dev/ttys001", "dev"); !slices.Equal(got, []string{"switch-client", "-c", "/dev/ttys001", "-t", "=dev"}) {
		t.Fatalf("switchClientArgs = %q", got)
	}
	if got := killWindowArgs("@1"); !slices.Equal(got, []string{"kill-window", "-t", "@1"}) {
		t.Fatalf("killWindowArgs = %q", got)
	}
}

func TestNewWindowReturnsWindowIdFromFakeTmux(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '@42\\n'\n")
	got, err := SystemLauncher{}.NewWindow(WindowRequest{
		TmuxBinary: tmux, Session: "dev", WindowName: "win", WorkDir: "/work", Command: "true",
	})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if got != "@42" {
		t.Fatalf("window id = %q, want @42", got)
	}
	empty := writeFakeExecutable(t, "empty-tmux", "#!/bin/sh\nexit 0\n")
	if _, err := (SystemLauncher{}).NewWindow(WindowRequest{TmuxBinary: empty, Session: "dev", WindowName: "win", WorkDir: "/work", Command: "true"}); err == nil {
		t.Fatal("NewWindow with empty output succeeded, want error")
	}
}

func TestListClientsParsesTtyLinesFromFakeTmux(t *testing.T) {
	none := writeFakeExecutable(t, "tmux", "#!/bin/sh\nexit 0\n")
	clients, err := SystemLauncher{}.ListClients(none)
	if err != nil || len(clients) != 0 || clients == nil {
		t.Fatalf("ListClients empty = %#v, %v; want empty non-nil, nil", clients, err)
	}
	some := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '/dev/ttys001\\n\\n/dev/ttys002\\r\\n'\n")
	clients, err = SystemLauncher{}.ListClients(some)
	want := []string{"/dev/ttys001", "/dev/ttys002"}
	if err != nil || !slices.Equal(clients, want) {
		t.Fatalf("ListClients output = %v, %v; want %v, nil", clients, err, want)
	}
	failing := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf 'boom\\n' >&2\nexit 1\n")
	if _, err := (SystemLauncher{}).ListClients(failing); err == nil {
		t.Fatal("ListClients failure succeeded, want error")
	}
}

func TestSelectSwitchAndKillWindowChainExecutionErrors(t *testing.T) {
	failing := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' \"can't find window\" >&2\nexit 1\n")
	if err := (SystemLauncher{}).SelectWindow(failing, "dev", "@9"); err == nil || !strings.Contains(err.Error(), "select-window failed") {
		t.Fatalf("SelectWindow err = %v, want select-window failure context", err)
	}
	if err := (SystemLauncher{}).SwitchClient(failing, "/dev/ttys001", "dev"); err == nil || !strings.Contains(err.Error(), "switch-client failed") {
		t.Fatalf("SwitchClient err = %v, want switch-client failure context", err)
	}
	if err := (SystemLauncher{}).KillWindow(failing, "@9"); err == nil || !strings.Contains(err.Error(), "kill-window failed") {
		t.Fatalf("KillWindow err = %v, want kill-window failure context", err)
	}
	ok := writeFakeExecutable(t, "tmux", "#!/bin/sh\nexit 0\n")
	if err := (SystemLauncher{}).SelectWindow(ok, "dev", "@9"); err != nil {
		t.Fatalf("SelectWindow ok: %v", err)
	}
	if err := (SystemLauncher{}).SwitchClient(ok, "/dev/ttys001", "dev"); err != nil {
		t.Fatalf("SwitchClient ok: %v", err)
	}
	if err := (SystemLauncher{}).KillWindow(ok, "@9"); err != nil {
		t.Fatalf("KillWindow ok: %v", err)
	}
}

func TestTerminalShellCommandQuotesTargetsAndAttaches(t *testing.T) {
	cmd := terminalShellCommand("/opt/my tmux/tmux", "dev's", "@1")
	if !strings.Contains(cmd, "select-window -t '=dev'\\''s:@1'") {
		t.Fatalf("command = %q, want quoted select-window target", cmd)
	}
	if !strings.Contains(cmd, "'/opt/my tmux/tmux'") {
		t.Fatalf("command = %q, want quoted tmux binary", cmd)
	}
	if !strings.Contains(cmd, "'attach-session -t '") && !strings.Contains(cmd, "attach-session -t '=dev'\\''s'") {
		t.Fatalf("command = %q, want attach-session with quoted session", cmd)
	}
}

func TestParseSessionsParsesValidLinesAndSkipsBlankLines(t *testing.T) {
	out := strings.Join([]string{
		"1700000300\t1700000200\t1700000100\tmain",
		"",
		"  \t ",
		" 1700000000 \t\t0\tdev\r",
		"1700000400\t0\t1700000050\tname\twith\ttabs",
	}, "\n")
	got, err := parseSessions(out)
	if err != nil {
		t.Fatalf("parseSessions: %v", err)
	}
	want := []Session{
		{Name: "main", Activity: 1700000300, LastAttached: 1700000200, Created: 1700000100},
		{Name: "dev", Activity: 1700000000, LastAttached: 0, Created: 0},
		{Name: "name\twith\ttabs", Activity: 1700000400, LastAttached: 0, Created: 1700000050},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("sessions = %+v, want %+v", got, want)
	}

	empty, err := parseSessions("\n \r\n")
	if err != nil {
		t.Fatalf("parseSessions blank: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("blank sessions = %#v, want empty non-nil slice", empty)
	}
}

func TestParseSessionsRejectsMalformedTimestampsAndLines(t *testing.T) {
	_, err := parseSessions("abc\t1\t2\tmain")
	if err == nil {
		t.Fatal("malformed timestamp parsed without error")
	}
	if !strings.Contains(err.Error(), "invalid tmux session timestamp") {
		t.Fatalf("error = %v, want invalid timestamp context", err)
	}
	var numErr *strconv.NumError
	if !errors.As(err, &numErr) {
		t.Fatalf("error = %v, want chained *strconv.NumError", err)
	}

	_, err = parseSessions("1\t2\t3")
	if err == nil {
		t.Fatal("malformed line parsed without error")
	}
	if !strings.Contains(err.Error(), "invalid tmux session line") {
		t.Fatalf("error = %v, want invalid line context", err)
	}
}

func TestListSessionsParsesOutputFromFakeTmux(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '100\\t90\\t80\\tmain\\n'\n")
	got, err := SystemLauncher{}.ListSessions(tmux)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	want := []Session{{Name: "main", Activity: 100, LastAttached: 90, Created: 80}}
	if !slices.Equal(got, want) {
		t.Fatalf("sessions = %+v, want %+v", got, want)
	}
}

func TestListSessionsUsesUTF8LocaleForTabOutput(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("LANG", "C")
	tmux := writeFakeExecutable(t, "tmux", `#!/bin/sh
case "$LC_ALL" in
  *[Uu][Tt][Ff]-8|*[Uu][Tt][Ff]8) printf '100\t90\t80\tmain\n' ;;
  *) printf '100_90_80_main\n' ;;
esac
`)
	got, err := SystemLauncher{}.ListSessions(tmux)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	want := []Session{{Name: "main", Activity: 100, LastAttached: 90, Created: 80}}
	if !slices.Equal(got, want) {
		t.Fatalf("sessions = %+v, want %+v", got, want)
	}
}

func TestEffectiveLocaleIsUTF8(t *testing.T) {
	cases := []struct {
		env  []string
		want bool
	}{
		{[]string{"LANG=en_US.UTF-8"}, true},
		{[]string{"LC_CTYPE=UTF-8"}, true},
		{[]string{"LANG=C", "LC_ALL=C.utf8"}, true},
		{[]string{"LANG=C"}, false},
		{[]string{"LANG=en_US.UTF-8", "LC_ALL=C"}, false},
		{[]string{}, false},
	}
	for _, c := range cases {
		if got := effectiveLocaleIsUTF8(c.env); got != c.want {
			t.Fatalf("effectiveLocaleIsUTF8(%q) = %v, want %v", c.env, got, c.want)
		}
	}
}

func TestListSessionsClassifiesNoServerAndSessionErrors(t *testing.T) {
	cases := []struct {
		name    string
		message string
	}{
		{"no server", "no server running on /tmp/tmux-501/default"},
		{"no sessions", "no sessions"},
		{"connect failure", "error connecting to /tmp/tmux-501/default (No such file or directory)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' '"+c.message+"' >&2\nexit 1\n")
			_, err := SystemLauncher{}.ListSessions(tmux)
			if err == nil {
				t.Fatal("ListSessions succeeded, want no-session error")
			}
			if errors.Is(err, ErrToolUnavailable) {
				t.Fatalf("error = %v, want no-session classification", err)
			}
			if !strings.Contains(err.Error(), c.message) {
				t.Fatalf("error = %v, want tmux stderr detail %q", err, c.message)
			}
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("error = %v, want chained *exec.ExitError", err)
			}
		})
	}
}

func TestListSessionsClassifiesCLIErrorAsToolUnavailable(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' 'unknown command: bad' >&2\nexit 1\n")
	_, err := SystemLauncher{}.ListSessions(tmux)
	if err == nil {
		t.Fatal("ListSessions succeeded, want tool-unavailable error")
	}
	if !errors.Is(err, ErrToolUnavailable) {
		t.Fatalf("error = %v, want %v", err, ErrToolUnavailable)
	}
	if !strings.Contains(err.Error(), "unknown command: bad") {
		t.Fatalf("error = %v, want tmux stderr detail", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want chained *exec.ExitError", err)
	}

	_, err = SystemLauncher{}.ListSessions(filepath.Join(t.TempDir(), "missing-tmux"))
	if !errors.Is(err, ErrToolUnavailable) {
		t.Fatalf("missing tmux error = %v, want %v", err, ErrToolUnavailable)
	}
}

func TestListSessionsClassifiesMalformedOutputAsToolUnavailable(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf 'not a session line\\n'\n")
	_, err := SystemLauncher{}.ListSessions(tmux)
	if err == nil {
		t.Fatal("ListSessions succeeded, want tool-unavailable error")
	}
	if !errors.Is(err, ErrToolUnavailable) {
		t.Fatalf("error = %v, want %v", err, ErrToolUnavailable)
	}
	if !strings.Contains(err.Error(), "invalid tmux session line") {
		t.Fatalf("error = %v, want parse error detail", err)
	}
}

func TestNewWindowChainsExecutionError(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' \"can't find session\" >&2\nexit 1\n")
	_, err := SystemLauncher{}.NewWindow(WindowRequest{
		TmuxBinary: tmux,
		Session:    "main",
		WindowName: "myhome-12345678",
		WorkDir:    "/work",
		Command:    "true",
	})
	if err == nil {
		t.Fatal("NewWindow succeeded, want error")
	}
	if !strings.Contains(err.Error(), "tmux new-window failed") || !strings.Contains(err.Error(), "can't find session") {
		t.Fatalf("error = %v, want command context and stderr detail", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want chained *exec.ExitError", err)
	}
}

func TestResolveBinaryFindsExecutableThroughFakeLoginShell(t *testing.T) {
	root := t.TempDir()
	skipDir := filepath.Join(root, "skip")
	if err := os.MkdirAll(filepath.Join(skipDir, "mytool"), 0o755); err != nil {
		t.Fatalf("create directory tool trap: %v", err)
	}
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("create bin dir: %v", err)
	}
	toolPath := filepath.Join(binDir, "mytool")
	if err := os.WriteFile(toolPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write tool: %v", err)
	}
	fakeLoginShell(t, skipDir+string(os.PathListSeparator)+binDir)

	got, err := SystemLauncher{}.ResolveBinary("mytool")
	if err != nil {
		t.Fatalf("ResolveBinary: %v", err)
	}
	if got != toolPath {
		t.Fatalf("resolved = %q, want %q", got, toolPath)
	}

	_, err = SystemLauncher{}.ResolveBinary("absent")
	if err == nil {
		t.Fatal("ResolveBinary absent succeeded, want error")
	}
	if !strings.Contains(err.Error(), "absent was not found in login shell PATH") {
		t.Fatalf("absent error = %v, want missing tool message", err)
	}
}

func countingToolLauncher(t *testing.T, shellBody string) (Launcher, string, string) {
	t.Helper()
	root := t.TempDir()
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("create bin dir: %v", err)
	}
	toolPath := filepath.Join(binDir, "mytool")
	if err := os.WriteFile(toolPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write tool: %v", err)
	}
	countFile := filepath.Join(root, "shell-count")
	shell := writeFakeExecutable(t, "counting-shell", "#!/bin/sh\n"+shellBody+"\nprintf '%s\\n' \"$FAKE_LOGIN_PATH\"\n")
	t.Setenv("SHELL", shell)
	t.Setenv("FAKE_LOGIN_PATH", binDir)
	t.Setenv("FAKE_SHELL_COUNT", countFile)
	return NewSystemLauncher(), toolPath, countFile
}

func countShellCalls(t *testing.T, countFile string) int {
	t.Helper()
	data, err := os.ReadFile(countFile)
	if err != nil {
		t.Fatalf("read shell count: %v", err)
	}
	return strings.Count(string(data), "call")
}

func TestSystemLauncherCachesResolvedBinaryAcrossCalls(t *testing.T) {
	launcher, toolPath, countFile := countingToolLauncher(t, `echo call >> "$FAKE_SHELL_COUNT"`)
	for i := 0; i < 2; i++ {
		got, err := launcher.ResolveBinary("mytool")
		if err != nil {
			t.Fatalf("ResolveBinary call %d: %v", i+1, err)
		}
		if got != toolPath {
			t.Fatalf("ResolveBinary call %d = %q, want %q", i+1, got, toolPath)
		}
	}
	if calls := countShellCalls(t, countFile); calls != 1 {
		t.Fatalf("login shell calls = %d, want 1", calls)
	}
}

func TestSystemLauncherCoalescesConcurrentResolveCalls(t *testing.T) {
	launcher, toolPath, countFile := countingToolLauncher(t, "echo call >> \"$FAKE_SHELL_COUNT\"\nsleep 0.05")
	const callers = 4
	start := make(chan struct{})
	results := make(chan error, callers)
	for i := 0; i < callers; i++ {
		go func() {
			<-start
			got, err := launcher.ResolveBinary("mytool")
			if err == nil && got != toolPath {
				err = fmt.Errorf("resolved = %q, want %q", got, toolPath)
			}
			results <- err
		}()
	}
	close(start)
	for i := 0; i < callers; i++ {
		if err := <-results; err != nil {
			t.Fatalf("ResolveBinary: %v", err)
		}
	}
	if calls := countShellCalls(t, countFile); calls != 1 {
		t.Fatalf("login shell calls = %d, want 1", calls)
	}
}

func TestResolveBinaryChainsLoginShellFailure(t *testing.T) {
	shell := writeFakeExecutable(t, "failing-shell", "#!/bin/sh\nexit 7\n")
	t.Setenv("SHELL", shell)

	_, err := SystemLauncher{}.ResolveBinary("tmux")
	if err == nil {
		t.Fatal("ResolveBinary succeeded, want login shell failure")
	}
	if !strings.Contains(err.Error(), "login shell could not resolve tmux") {
		t.Fatalf("error = %v, want tool context", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want chained *exec.ExitError", err)
	}
}

func TestTmuxCommandsStripInheritedTmuxEnv(t *testing.T) {
	t.Setenv("TMUX", "/private/tmp/tmux-503/default,123,0")
	t.Setenv("TMUX_PANE", "%1")
	t.Setenv("TMUX_TMPDIR", "/tmp/isolated-tmux")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	tmux := writeFakeExecutable(t, "tmux", `#!/bin/sh
if [ -n "${TMUX:-}" ] || [ -n "${TMUX_PANE:-}" ]; then
  printf 'leaked TMUX=%s TMUX_PANE=%s\n' "$TMUX" "$TMUX_PANE" >&2
  exit 9
fi
if [ "${TMUX_TMPDIR:-}" != "/tmp/isolated-tmux" ]; then
  printf 'lost TMUX_TMPDIR\n' >&2
  exit 8
fi
case "$1" in
  list-sessions) printf '100\t90\t80\tmain\n' ;;
  list-panes) printf 'dev\t@1\twin\t0\n' ;;
  list-clients) printf '/dev/ttys001\n' ;;
  has-session) exit 1 ;;
  new-window|new-session) printf '@42\n' ;;
esac
`)
	launcher := SystemLauncher{}
	if _, err := launcher.ListSessions(tmux); err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if _, err := launcher.ListWindows(tmux); err != nil {
		t.Fatalf("ListWindows: %v", err)
	}
	if _, err := launcher.ListClients(tmux); err != nil {
		t.Fatalf("ListClients: %v", err)
	}
	if _, err := launcher.NewWindow(WindowRequest{TmuxBinary: tmux, Session: "dev", WindowName: "win", WorkDir: "/work", Command: "true"}); err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if _, err := launcher.NewSessionWindow(WindowRequest{TmuxBinary: tmux, Session: "dev", WindowName: "win", WorkDir: "/work", Command: "true"}); err != nil {
		t.Fatalf("NewSessionWindow: %v", err)
	}
	if err := launcher.KillSession(tmux, "dev"); err != nil {
		t.Fatalf("KillSession: %v", err)
	}
	if err := launcher.SelectWindow(tmux, "dev", "@1"); err != nil {
		t.Fatalf("SelectWindow: %v", err)
	}
	if err := launcher.SwitchClient(tmux, "/dev/ttys001", "dev"); err != nil {
		t.Fatalf("SwitchClient: %v", err)
	}
	if err := launcher.KillWindow(tmux, "@1"); err != nil {
		t.Fatalf("KillWindow: %v", err)
	}
}
