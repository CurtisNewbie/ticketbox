package spawn

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/curtisnewbie/miso/errs"
)

const sessionListFormat = "#{session_activity}\t#{session_last_attached}\t#{session_created}\t#{session_name}"

const windowListFormat = "#{session_name}\t#{window_id}\t#{window_name}\t#{pane_dead}\t#{pane_pid}\t#{pane_tty}"

const clientListFormat = "#{client_tty}"

type SystemLauncher struct {
	binaries *binaryCache
}

type binaryCache struct {
	mu    sync.Mutex
	paths map[string]string
}

func (c *binaryCache) resolve(tool string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if path, ok := c.paths[tool]; ok {
		return path, nil
	}
	path, err := resolveBinary(tool)
	if err != nil {
		return "", err
	}
	c.paths[tool] = path
	return path, nil
}

func NewSystemLauncher() Launcher {
	return SystemLauncher{binaries: &binaryCache{paths: make(map[string]string)}}
}

func (l SystemLauncher) ResolveBinary(tool string) (string, error) {
	if l.binaries == nil {
		return resolveBinary(tool)
	}
	return l.binaries.resolve(tool)
}

func resolveBinary(tool string) (string, error) {
	cmd := exec.Command(loginShell(), "-lic", `printf '%s\n' "$PATH"`)
	cmd.Env = os.Environ()
	out, err := cmd.Output()
	if err != nil {
		return "", errs.Wrapf(err, "login shell could not resolve %s", tool)
	}
	lines := strings.Split(strings.TrimRight(string(out), "\r\n"), "\n")
	pathValue := strings.TrimRight(lines[len(lines)-1], "\r")
	if pathValue == "" {
		return "", errs.NewErrf("login shell PATH is empty while resolving %s", tool)
	}
	resolved, ok := findExecutable(tool, pathValue)
	if !ok {
		return "", errs.NewErrf("%s was not found in login shell PATH", tool)
	}
	return resolved, nil
}

func loginShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	return "/bin/sh"
}

func findExecutable(tool, pathValue string) (string, bool) {
	for _, dir := range filepath.SplitList(pathValue) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, tool)
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate, true
		}
	}
	return "", false
}

func (SystemLauncher) ListSessions(tmuxPath string) ([]Session, error) {
	cmd := exec.Command(tmuxPath, "list-sessions", "-F", sessionListFormat)
	cmd.Env = tmuxEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && isNoTmuxSessionOutput(detail) {
			return nil, errs.Wrapf(exitErr, "tmux reports no session: %s", detail)
		}
		if detail != "" {
			return nil, errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "tmux list-sessions failed: %s", detail)
		}
		return nil, errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "tmux list-sessions failed")
	}
	sessions, err := parseSessions(string(out))
	if err != nil {
		return nil, errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "tmux list-sessions output could not be parsed")
	}
	return sessions, nil
}

func tmuxEnv() []string {
	source := os.Environ()
	env := make([]string, 0, len(source)+1)
	for _, entry := range source {
		key, _, _ := strings.Cut(entry, "=")
		if key == "TMUX" || key == "TMUX_PANE" {
			continue
		}
		env = append(env, entry)
	}
	if effectiveLocaleIsUTF8(env) {
		return env
	}
	locale := "C.UTF-8"
	if runtime.GOOS == "darwin" {
		locale = "en_US.UTF-8"
	}
	return append(env, "LC_ALL="+locale)
}

func effectiveLocaleIsUTF8(env []string) bool {
	values := make(map[string]string, 3)
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		switch key {
		case "LC_ALL", "LC_CTYPE", "LANG":
			values[key] = value
		}
	}
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if value := values[key]; value != "" {
			lower := strings.ToLower(value)
			return strings.Contains(lower, "utf-8") || strings.Contains(lower, "utf8")
		}
	}
	return false
}

const (
	tmuxNoServerRunning = "no server running"
	tmuxNoSessions      = "no sessions"
	tmuxErrorConnecting = "error connecting"
	tmuxCantFindSession = "can't find session"
	tmuxSessionNotFound = "session not found"
)

func isNoTmuxSessionOutput(out string) bool {
	return isNoTmuxServerOutput(out) || strings.Contains(strings.ToLower(out), tmuxErrorConnecting)
}

func isNoTmuxServerOutput(out string) bool {
	lower := strings.ToLower(out)
	return strings.Contains(lower, tmuxNoServerRunning) ||
		strings.Contains(lower, tmuxNoSessions)
}

func runTmux(tmuxPath string, args []string, env []string, label string, toolUnavailable bool) (string, error) {
	cmd := exec.Command(tmuxPath, args...)
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		msg := "tmux " + label + " failed"
		if toolUnavailable {
			if detail != "" {
				return "", errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "%s: %s", msg, detail)
			}
			return "", errs.WrapErrfCode(err, ErrToolUnavailable.Code(), msg)
		}
		if detail != "" {
			return "", errs.Wrapf(err, "%s: %s", msg, detail)
		}
		return "", errs.Wrapf(err, msg)
	}
	return string(out), nil
}

func (SystemLauncher) NewWindow(req WindowRequest) (string, error) {
	out, err := runTmux(req.TmuxBinary, newWindowArgs(req), tmuxEnv(), "new-window", false)
	if err != nil {
		return "", err
	}
	windowId := strings.TrimSpace(out)
	if windowId == "" {
		return "", errs.NewErrf("tmux new-window returned no window id")
	}
	return windowId, nil
}

func (SystemLauncher) NewSessionWindow(req WindowRequest) (string, error) {
	hasCmd := exec.Command(req.TmuxBinary, "has-session", "-t", "="+req.Session)
	hasCmd.Env = tmuxEnv()
	if err := hasCmd.Run(); err == nil {
		return SystemLauncher{}.NewWindow(req)
	}
	out, err := runTmux(req.TmuxBinary, newSessionWindowArgs(req), tmuxEnv(), "new-session", false)
	if err != nil {
		return "", err
	}
	windowId := strings.TrimSpace(out)
	if windowId == "" {
		return "", errs.NewErrf("tmux new-session returned no window id")
	}
	return windowId, nil
}

func (SystemLauncher) KillSession(tmuxPath, session string) error {
	_, err := runTmux(tmuxPath, killSessionArgs(session), tmuxEnv(), "kill-session", false)
	if err == nil {
		return nil
	}
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, tmuxCantFindSession) || strings.Contains(lower, tmuxSessionNotFound) || strings.Contains(lower, tmuxNoServerRunning) {
		return nil
	}
	return err
}

func newSessionWindowArgs(req WindowRequest) []string {
	args := []string{"new-session", "-d", "-P", "-F", "#{window_id}", "-s", req.Session, "-n", req.WindowName, "-c", req.WorkDir}
	for _, env := range req.Env {
		args = append(args, "-e", env)
	}
	return append(args, req.Command)
}

func killSessionArgs(session string) []string {
	return []string{"kill-session", "-t", "=" + session}
}

func newWindowArgs(req WindowRequest) []string {
	args := []string{"new-window", "-P", "-F", "#{window_id}", "-t", "=" + req.Session + ":", "-n", req.WindowName, "-c", req.WorkDir}
	for _, env := range req.Env {
		args = append(args, "-e", env)
	}
	return append(args, req.Command)
}

func (SystemLauncher) ListWindows(tmuxPath string) ([]AgentWindow, error) {
	out, err := runTmux(tmuxPath, windowListArgs(), tmuxEnv(), "list-panes", true)
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && isNoTmuxServerOutput(err.Error()) {
			return []AgentWindow{}, nil
		}
		return nil, err
	}
	windows, err := parseAgentWindows(out)
	if err != nil {
		return nil, errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "tmux list-panes output could not be parsed")
	}
	return windows, nil
}

func windowListArgs() []string {
	return []string{"list-panes", "-a", "-F", windowListFormat}
}

func parseAgentWindows(out string) ([]AgentWindow, error) {
	windows := make([]AgentWindow, 0)
	indexByKey := make(map[string]int)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 6)
		if len(parts) != 4 && len(parts) != 6 {
			return nil, errs.NewErrf("invalid tmux window line %q", line)
		}
		dead, err := parsePaneDead(parts[3])
		if err != nil {
			return nil, err
		}
		window := AgentWindow{
			Session:    parts[0],
			WindowId:   parts[1],
			WindowName: parts[2],
			Dead:       dead,
		}
		if len(parts) == 6 {
			pid, err := parsePanePid(parts[4])
			if err != nil {
				return nil, err
			}
			window.Panes = []AgentPane{{Pid: pid, Tty: strings.TrimSpace(parts[5])}}
		}
		key := windowKey(window.Session, window.WindowId)
		if idx, ok := indexByKey[key]; ok {
			windows[idx].Dead = windows[idx].Dead && window.Dead
			if len(window.Panes) > 0 {
				windows[idx].Panes = append(windows[idx].Panes, window.Panes...)
			}
			continue
		}
		indexByKey[key] = len(windows)
		windows = append(windows, window)
	}
	return windows, nil
}

func parsePanePid(value string) (int, error) {
	value = strings.TrimSpace(value)
	pid, err := strconv.Atoi(value)
	if err != nil {
		return 0, errs.Wrapf(err, "invalid tmux pane pid %q", value)
	}
	return pid, nil
}

func parsePaneDead(value string) (bool, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == "0" {
		return false, nil
	}
	if value == "1" {
		return true, nil
	}
	return false, errs.NewErrf("invalid tmux pane dead value %q", value)
}

var agentProcessLine = regexp.MustCompile(`^\s*(\d+)\s+(\d+)\s+(\S+)\s+(.*?)\s*$`)

func (SystemLauncher) ListProcesses() ([]AgentProcess, error) {
	out, err := exec.Command("ps", "-Ao", "pid=,ppid=,tty=,args=").CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return nil, errs.Wrapf(err, "ps failed: %s", detail)
		}
		return nil, errs.Wrapf(err, "ps failed")
	}
	return parseAgentProcesses(string(out)), nil
}

func parseAgentProcesses(out string) []AgentProcess {
	processes := make([]AgentProcess, 0)
	for _, line := range strings.Split(out, "\n") {
		match := agentProcessLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		pid, pidErr := strconv.Atoi(match[1])
		ppid, ppidErr := strconv.Atoi(match[2])
		if pidErr != nil || ppidErr != nil {
			continue
		}
		processes = append(processes, AgentProcess{
			Pid:  pid,
			Ppid: ppid,
			Tty:  match[3],
			Args: match[4],
		})
	}
	return processes
}

func (SystemLauncher) ListClients(tmuxPath string) ([]string, error) {
	out, err := runTmux(tmuxPath, clientListArgs(), tmuxEnv(), "list-clients", true)
	if err != nil {
		return nil, err
	}
	return parseClients(out), nil
}

func clientListArgs() []string {
	return []string{"list-clients", "-F", clientListFormat}
}

func parseClients(out string) []string {
	clients := make([]string, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			clients = append(clients, line)
		}
	}
	return clients
}

func (SystemLauncher) SelectWindow(tmuxPath, session, windowId string) error {
	_, err := runTmux(tmuxPath, selectWindowArgs(session, windowId), tmuxEnv(), "select-window", false)
	return err
}

func selectWindowArgs(session, windowId string) []string {
	return []string{"select-window", "-t", "=" + session + ":" + windowId}
}

func (SystemLauncher) SwitchClient(tmuxPath, client, session string) error {
	_, err := runTmux(tmuxPath, switchClientArgs(client, session), tmuxEnv(), "switch-client", false)
	return err
}

func switchClientArgs(client, session string) []string {
	return []string{"switch-client", "-c", client, "-t", "=" + session}
}

func (SystemLauncher) KillWindow(tmuxPath, windowId string) error {
	_, err := runTmux(tmuxPath, killWindowArgs(windowId), tmuxEnv(), "kill-window", false)
	return err
}

func killWindowArgs(windowId string) []string {
	return []string{"kill-window", "-t", windowId}
}

func parseSessions(out string) ([]Session, error) {
	sessions := make([]Session, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			return nil, errs.NewErrf("invalid tmux session line %q", line)
		}
		activity, err := parseSessionTime(parts[0])
		if err != nil {
			return nil, err
		}
		lastAttached, err := parseSessionTime(parts[1])
		if err != nil {
			return nil, err
		}
		created, err := parseSessionTime(parts[2])
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, Session{
			Name:         parts[3],
			Activity:     activity,
			LastAttached: lastAttached,
			Created:      created,
		})
	}
	return sessions, nil
}

func parseSessionTime(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errs.Wrapf(err, "invalid tmux session timestamp %q", value)
	}
	return n, nil
}
