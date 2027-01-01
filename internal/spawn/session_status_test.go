// Seam: Spawn domain service — OpenCode v2 HTTP boundary against an httptest fake OpenCode
// service discovered through HOME's service.json (session status, footer usage/message and Agent
// Chat action endpoints), with the existing fake launcher controlling running state, temporary
// SQLite, and the agent attachment change hub.
package spawn

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type fakeOpenCodeSession struct {
	ID        string
	ParentID  string
	Title     string
	Outcome   string
	Directory string
	Updated   int64
	HasParent bool
}

type fakeOpenCodeRequest struct {
	Method   string
	Path     string
	Query    string
	Username string
	Password string
	AuthOK   bool
}

type fakeOpenCode struct {
	mu                 sync.Mutex
	server             *httptest.Server
	password           string
	username           string
	sessionsStatus     int
	activeStatus       int
	infoStatus         int
	formStatus         map[string]int
	permissionStatus   map[string]int
	formItems          map[string][]string
	permissionItems    map[string][]string
	sessions           []fakeOpenCodeSession
	singleSessions     map[string]fakeOpenCodeSession
	active             []string
	requests           []fakeOpenCodeRequest
	contextUsageStatus int
	contextUsageBody   string
	messageStatus      int
	messageBody        string
	messagePages       map[string]string
	sessionsNoData     bool
	activeNoData       bool
	hang               bool
	hangDone           chan struct{}
	footerGate         chan struct{}
	singleGate         chan struct{}
	singleStarted      chan string
}

func newFakeOpenCode(t *testing.T) *fakeOpenCode {
	t.Helper()
	f := &fakeOpenCode{
		password:         "secret-pass",
		username:         "opencode",
		formStatus:       map[string]int{},
		permissionStatus: map[string]int{},
		formItems:        map[string][]string{},
		permissionItems:  map[string][]string{},
		singleSessions:   map[string]fakeOpenCodeSession{},
		hangDone:         make(chan struct{}),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(func() {
		select {
		case <-f.hangDone:
		default:
			close(f.hangDone)
		}
		f.server.Close()
	})
	return f
}

func (f *fakeOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	dir := r.URL.Query().Get("location[directory]")
	var createBody []byte
	if r.Method == http.MethodPost && r.URL.Path == "/api/session" {
		createBody, _ = io.ReadAll(r.Body)
	}
	f.mu.Lock()
	username, password, ok := r.BasicAuth()
	authOK := ok && username == f.username && password == f.password
	f.requests = append(f.requests, fakeOpenCodeRequest{
		Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery,
		Username: username, Password: password, AuthOK: authOK,
	})
	hanging := f.hang
	footerGate := f.footerGate
	singleGate := f.singleGate
	singleStarted := f.singleStarted
	contextUsageStatus := f.contextUsageStatus
	contextUsageBody := f.contextUsageBody
	messageStatus := f.messageStatus
	messageBody := f.messageBody
	var messagePage string
	if f.messagePages != nil {
		messagePage = f.messagePages[r.URL.Query().Get("cursor")]
	}
	var status int
	switch r.URL.Path {
	case "/api/info":
		status = f.infoStatus
	case "/api/session":
		status = f.sessionsStatus
	case "/api/session/active":
		status = f.activeStatus
	case "/api/form":
		status = f.formStatus[dir]
	case "/api/permission/request":
		status = f.permissionStatus[dir]
	}
	sessions := append([]fakeOpenCodeSession(nil), f.sessions...)
	singleSessions := make(map[string]fakeOpenCodeSession, len(f.singleSessions))
	for id, session := range f.singleSessions {
		singleSessions[id] = session
	}
	active := append([]string(nil), f.active...)
	formItems := append([]string(nil), f.formItems[dir]...)
	permissionItems := append([]string(nil), f.permissionItems[dir]...)
	sessionsNoData := f.sessionsNoData
	activeNoData := f.activeNoData
	f.mu.Unlock()

	if hanging {
		select {
		case <-r.Context().Done():
		case <-f.hangDone:
		}
		return
	}
	if !authOK {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if footerGate != nil && (strings.HasSuffix(r.URL.Path, "/context/usage") ||
		(strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message"))) {
		select {
		case <-footerGate:
		case <-r.Context().Done():
			return
		}
	}
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") {
		switch {
		case strings.HasSuffix(r.URL.Path, "/prompt"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"id":"msg_admitted"}}`))
			return
		case strings.HasSuffix(r.URL.Path, "/compact"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"id":"msg_compact"}}`))
			return
		case strings.HasSuffix(r.URL.Path, "/command"):
			w.WriteHeader(http.StatusNoContent)
			return
		case strings.HasSuffix(r.URL.Path, "/interrupt"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"interrupted":true}`))
			return
		}
	}
	if strings.HasPrefix(r.URL.Path, "/api/experimental/session/") && strings.HasSuffix(r.URL.Path, "/context/usage") {
		if contextUsageStatus != 0 && contextUsageStatus != http.StatusOK {
			w.WriteHeader(contextUsageStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if contextUsageBody == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(contextUsageBody))
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message") {
		if messageStatus != 0 && messageStatus != http.StatusOK {
			w.WriteHeader(messageStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if messageBody != "" {
			_, _ = w.Write([]byte(messageBody))
			return
		}
		if messagePage == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(messagePage))
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && r.URL.Path != "/api/session/active" {
		id := strings.TrimPrefix(r.URL.Path, "/api/session/")
		if !strings.Contains(id, "/") {
			session, found := singleSessions[id]
			if !found {
				for _, s := range sessions {
					if s.ID == id {
						session = s
						found = true
						break
					}
				}
			}
			if found {
				if singleStarted != nil {
					select {
					case singleStarted <- id:
					default:
					}
				}
				if singleGate != nil {
					select {
					case <-singleGate:
					case <-r.Context().Done():
						return
					}
				}
				item := map[string]any{
					"id":       session.ID,
					"outcome":  session.Outcome,
					"location": map[string]any{"directory": session.Directory},
					"time":     map[string]any{"updated": session.Updated},
				}
				if session.Title != "" {
					item["title"] = session.Title
				}
				if session.HasParent {
					item["parentID"] = session.ParentID
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"data": item})
				return
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPost && r.URL.Path == "/api/session" {
		var req struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(createBody, &req)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": req.ID}})
		return
	}
	switch r.URL.Path {
	case "/api/info":
		_, _ = w.Write([]byte(`{}`))
	case "/api/session":
		if sessionsNoData {
			_, _ = w.Write([]byte(`{}`))
			break
		}
		data := make([]map[string]any, 0, len(sessions))
		for _, s := range sessions {
			item := map[string]any{
				"id":       s.ID,
				"outcome":  s.Outcome,
				"location": map[string]any{"directory": s.Directory},
				"time":     map[string]any{"updated": s.Updated},
			}
			if s.Title != "" {
				item["title"] = s.Title
			}
			if s.HasParent {
				item["parentID"] = s.ParentID
			}
			data = append(data, item)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	case "/api/session/active":
		if activeNoData {
			_, _ = w.Write([]byte(`{}`))
			break
		}
		data := make(map[string]any, len(active))
		for _, id := range active {
			data[id] = true
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	case "/api/form":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": formItemsPayload(formItems)})
	case "/api/permission/request":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": formItemsPayload(permissionItems)})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func formItemsPayload(ids []string) []map[string]any {
	items := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		items = append(items, map[string]any{"sessionID": id})
	}
	return items
}

func (f *fakeOpenCode) set(fn func(*fakeOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeOpenCode) requestCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *fakeOpenCode) requestPaths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	paths := make([]string, 0, len(f.requests))
	for _, r := range f.requests {
		paths = append(paths, r.Path)
	}
	return paths
}

func (f *fakeOpenCode) resetRequests() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = nil
}

func writeServiceFile(t *testing.T, home, url, password string) {
	t.Helper()
	path := filepath.Join(home, ".local", "state", "opencode", "service.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir service dir: %v", err)
	}
	payload, err := json.Marshal(map[string]any{"url": url, "password": password, "pid": 1234})
	if err != nil {
		t.Fatalf("marshal service file: %v", err)
	}
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatalf("write service file: %v", err)
	}
}

func newSessionStatusFixture(t *testing.T) (miso.Rail, *gorm.DB, *fakeTmuxLauncher, *Checker, *fakeOpenCode) {
	t.Helper()
	rail, db, launcher, _ := newAgentSpawnFixture(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	oc := newFakeOpenCode(t)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	checker := NewChecker()
	return rail, db, launcher, checker, oc
}

func attachRunningFixture(t *testing.T, rail miso.Rail, db *gorm.DB, launcher *fakeTmuxLauncher, checker *Checker, sessionId string, tickets ...ticket.Entry) {
	t.Helper()
	ids := make([]string, 0, len(tickets))
	for _, tk := range tickets {
		ids = append(ids, tk.RecordId)
	}
	windowId := "@" + sessionId
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: ids, Agent: AgentOpencode, SessionId: sessionId,
		TmuxSession: "dev", TmuxWindowId: windowId, TmuxWindowName: "win-" + sessionId,
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	launcher.agentWindows = append(launcher.agentWindows, AgentWindow{
		Session: "dev", WindowId: windowId, WindowName: "win-" + sessionId,
	})
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
}

func listAttachment(t *testing.T, rail miso.Rail, db *gorm.DB, checker *Checker, ticketId string) *ticket.AgentAttachment {
	t.Helper()
	list, err := ListTickets(rail, db, ticket.ListParam{Size: ticket.MaxSize}, false, checker)
	if err != nil {
		t.Fatalf("ListTickets: %v", err)
	}
	entry := findEntryById(list.Tickets, ticketId)
	if entry == nil {
		t.Fatalf("ticket %s not in list", ticketId)
	}
	return entry.AgentAttachment
}

func TestSessionStatusDerivesStatesFromSessionTreePrecedenceAndDescendants(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)

	formTk := createSpawnFixtureTicket(t, rail, db, "Form")
	permTk := createSpawnFixtureTicket(t, rail, db, "Permission")
	workTk := createSpawnFixtureTicket(t, rail, db, "Working")
	errTk := createSpawnFixtureTicket(t, rail, db, "Error")
	idleTk := createSpawnFixtureTicket(t, rail, db, "Idle")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_form", formTk)
	attachRunningFixture(t, rail, db, launcher, checker, "ses_perm", permTk)
	attachRunningFixture(t, rail, db, launcher, checker, "ses_work", workTk)
	attachRunningFixture(t, rail, db, launcher, checker, "ses_err", errTk)
	attachRunningFixture(t, rail, db, launcher, checker, "ses_idle", idleTk)

	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_form", Outcome: "failed", Directory: "/dir-form"},
			{ID: "ses_perm", Directory: "/dir-perm"},
			{ID: "ses_perm_child", HasParent: true, ParentID: "ses_perm", Directory: "/dir-perm"},
			{ID: "ses_work", Outcome: "failed", Directory: "/dir-work"},
			{ID: "ses_work_child", HasParent: true, ParentID: "ses_work", Directory: "/dir-work"},
			{ID: "ses_err", Outcome: "failed", Directory: "/dir-err"},
			{ID: "ses_idle", Directory: "/dir-idle"},
		}
		f.active = []string{"ses_form", "ses_work_child"}
		f.formItems["/dir-form"] = []string{"ses_form"}
		f.permissionItems["/dir-perm"] = []string{"ses_perm_child"}
	})

	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	cases := []struct {
		name       string
		ticket     ticket.Entry
		wantStatus string
		wantLabel  string
	}{
		{"pending form beats active and failed", formTk, "waiting", "Waiting"},
		{"descendant permission request", permTk, "waiting", "Waiting"},
		{"descendant active beats failed", workTk, "working", "Working"},
		{"failed outcome", errTk, "error", "Error"},
		{"otherwise idle", idleTk, "idle", "Idle"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			att := listAttachment(t, rail, db, checker, c.ticket.RecordId)
			if att == nil {
				t.Fatal("list attachment = nil")
			}
			if !att.Running {
				t.Fatal("running = false, want true")
			}
			if att.SessionStatus != c.wantStatus || att.SessionStatusLabel != c.wantLabel {
				t.Fatalf("attachment status = %q/%q, want %q/%q", att.SessionStatus, att.SessionStatusLabel, c.wantStatus, c.wantLabel)
			}
			got, err := GetAgentAttachment(rail, db, c.ticket.RecordId, checker)
			if err != nil {
				t.Fatalf("GetAgentAttachment: %v", err)
			}
			if got == nil || got.SessionStatus != c.wantStatus || got.SessionStatusLabel != c.wantLabel {
				t.Fatalf("attachment endpoint status = %+v, want %q/%q", got, c.wantStatus, c.wantLabel)
			}
		})
	}

	paths := oc.requestPaths()
	for _, want := range []string{"/api/info", "/api/session", "/api/session/active", "/api/form", "/api/permission/request"} {
		if !slices.Contains(paths, want) {
			t.Fatalf("request paths = %v, want %s", paths, want)
		}
	}
	if slices.Contains(paths, "/api/form") {
		foundDir := false
		oc.mu.Lock()
		for _, r := range oc.requests {
			if r.Path == "/api/form" && strings.Contains(r.Query, "location%5Bdirectory%5D=%2Fdir-perm") {
				foundDir = true
			}
		}
		oc.mu.Unlock()
		if !foundDir {
			t.Fatal("no /api/form request scoped by location[directory] for /dir-perm")
		}
	}
}

func TestSessionStatusCoversRemarkAttachmentsAndExcludesNonRunning(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	remarkTk := createRemarkAgentTicket(t, rail, db, "Remark", "session=ses_remark")
	storedTk := createSpawnFixtureTicket(t, rail, db, "Stored")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_stored", storedTk)
	launcher.processes = []AgentProcess{{
		Pid: 600, Ppid: 500, Tty: "ttys009", Args: "opencode --session ses_remark --prompt hi",
	}}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check with remark process: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_remark", Directory: "/dir-r"},
			{ID: "ses_stored", Directory: "/dir-s"},
		}
		f.active = []string{"ses_remark"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	att := listAttachment(t, rail, db, checker, remarkTk.RecordId)
	if att == nil || !att.Running || att.SessionStatus != "working" || att.SessionStatusLabel != "Working" {
		t.Fatalf("remark attachment = %+v, want running working/Working", att)
	}
	got, err := GetAgentAttachment(rail, db, remarkTk.RecordId, checker)
	if err != nil || got == nil || got.SessionStatus != "working" || got.SessionStatusLabel != "Working" {
		t.Fatalf("remark attachment endpoint = %+v, %v; want working/Working", got, err)
	}

	launcher.processes = nil
	launcher.agentWindows = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check stopped: %v", err)
	}
	att = listAttachment(t, rail, db, checker, remarkTk.RecordId)
	if att == nil || att.Running || att.SessionStatus != "" || att.SessionStatusLabel != "" {
		t.Fatalf("stopped remark attachment = %+v, want not running with empty status", att)
	}
}

func TestSessionStatusDegradesToUnknownOnServiceAndRequestFailures(t *testing.T) {
	type setupCase struct {
		name      string
		breakFn   func(t *testing.T, home string, oc *fakeOpenCode)
		restoreFn func(t *testing.T, home string, oc *fakeOpenCode)
	}
	homeDir := func(t *testing.T) string {
		t.Helper()
		val := os.Getenv("HOME")
		if val == "" {
			t.Fatal("HOME not set")
		}
		return val
	}
	cases := []setupCase{
		{
			name: "missing service file",
			breakFn: func(t *testing.T, home string, oc *fakeOpenCode) {
				path := filepath.Join(home, ".local", "state", "opencode", "service.json")
				if err := os.Remove(path); err != nil {
					t.Fatalf("remove service file: %v", err)
				}
			},
			restoreFn: func(t *testing.T, home string, oc *fakeOpenCode) {
				writeServiceFile(t, home, oc.server.URL, oc.password)
			},
		},
		{
			name: "service unreachable",
			breakFn: func(t *testing.T, home string, oc *fakeOpenCode) {
				listener, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatalf("listen for closed port: %v", err)
				}
				addr := listener.Addr().String()
				if err := listener.Close(); err != nil {
					t.Fatalf("close listener: %v", err)
				}
				writeServiceFile(t, home, "http://"+addr, oc.password)
			},
			restoreFn: func(t *testing.T, home string, oc *fakeOpenCode) {
				writeServiceFile(t, home, oc.server.URL, oc.password)
			},
		},
		{
			name: "unhealthy info",
			breakFn: func(t *testing.T, _ string, oc *fakeOpenCode) {
				oc.set(func(f *fakeOpenCode) { f.infoStatus = http.StatusInternalServerError })
			},
			restoreFn: func(t *testing.T, _ string, oc *fakeOpenCode) { oc.set(func(f *fakeOpenCode) { f.infoStatus = 0 }) },
		},
		{
			name: "session list failure",
			breakFn: func(t *testing.T, _ string, oc *fakeOpenCode) {
				oc.set(func(f *fakeOpenCode) { f.sessionsStatus = http.StatusInternalServerError })
			},
			restoreFn: func(t *testing.T, _ string, oc *fakeOpenCode) { oc.set(func(f *fakeOpenCode) { f.sessionsStatus = 0 }) },
		},
		{
			name: "active session failure",
			breakFn: func(t *testing.T, _ string, oc *fakeOpenCode) {
				oc.set(func(f *fakeOpenCode) { f.activeStatus = http.StatusInternalServerError })
			},
			restoreFn: func(t *testing.T, _ string, oc *fakeOpenCode) { oc.set(func(f *fakeOpenCode) { f.activeStatus = 0 }) },
		},
		{
			name: "session absent from list",
			breakFn: func(t *testing.T, _ string, oc *fakeOpenCode) {
				oc.set(func(f *fakeOpenCode) { f.sessions = []fakeOpenCodeSession{{ID: "ses_other", Directory: "/dir-main"}} })
			},
			restoreFn: func(t *testing.T, _ string, oc *fakeOpenCode) {
				oc.set(func(f *fakeOpenCode) { f.sessions = []fakeOpenCodeSession{{ID: "ses_main", Directory: "/dir-main"}} })
			},
		},
		{
			name: "auth rejected",
			breakFn: func(t *testing.T, home string, oc *fakeOpenCode) {
				writeServiceFile(t, home, oc.server.URL, "wrong-password")
			},
			restoreFn: func(t *testing.T, home string, oc *fakeOpenCode) {
				writeServiceFile(t, home, oc.server.URL, oc.password)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, checker, oc := newSessionStatusFixture(t)
			tk := createSpawnFixtureTicket(t, rail, db, "Main")
			attachRunningFixture(t, rail, db, launcher, checker, "ses_main", tk)
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: "ses_main", Directory: "/dir-main"}}
				f.active = []string{"ses_main"}
			})
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("baseline CheckSessionStatus: %v", err)
			}
			if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "working" {
				t.Fatalf("baseline attachment = %+v, want working", att)
			}

			home := homeDir(t)
			c.breakFn(t, home, oc)
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("degraded CheckSessionStatus: %v", err)
			}
			att := listAttachment(t, rail, db, checker, tk.RecordId)
			if att == nil || !att.Running || att.SessionStatus != "" || att.SessionStatusLabel != "" {
				t.Fatalf("degraded attachment = %+v, want running with empty status", att)
			}
			got, err := GetAgentAttachment(rail, db, tk.RecordId, checker)
			if err != nil || got == nil || got.SessionStatus != "" || got.SessionStatusLabel != "" {
				t.Fatalf("degraded attachment endpoint = %+v, %v; want empty status", got, err)
			}

			c.restoreFn(t, home, oc)
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("recovered CheckSessionStatus: %v", err)
			}
			if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "working" {
				t.Fatalf("recovered attachment = %+v, want working", att)
			}
		})
	}

	t.Run("form or permission failure degrades directory", func(t *testing.T) {
		rail, db, launcher, checker, oc := newSessionStatusFixture(t)
		tk := createSpawnFixtureTicket(t, rail, db, "Form fail")
		attachRunningFixture(t, rail, db, launcher, checker, "ses_main", tk)
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: "ses_main", Directory: "/dir-main"}}
			f.formStatus["/dir-main"] = http.StatusInternalServerError
			f.permissionItems["/dir-main"] = []string{"ses_main"}
		})
		if err := checker.CheckSessionStatus(rail, db); err != nil {
			t.Fatalf("CheckSessionStatus: %v", err)
		}
		if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "idle" {
			t.Fatalf("attachment with failed form = %+v, want idle (directory degraded to no pending input)", att)
		}

		oc.set(func(f *fakeOpenCode) {
			f.formStatus["/dir-main"] = 0
			f.permissionStatus["/dir-main"] = http.StatusInternalServerError
		})
		if err := checker.CheckSessionStatus(rail, db); err != nil {
			t.Fatalf("CheckSessionStatus permission failure: %v", err)
		}
		if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "idle" {
			t.Fatalf("attachment with failed permission = %+v, want idle", att)
		}

		oc.set(func(f *fakeOpenCode) { f.permissionStatus["/dir-main"] = 0 })
		if err := checker.CheckSessionStatus(rail, db); err != nil {
			t.Fatalf("CheckSessionStatus recovered: %v", err)
		}
		if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "waiting" {
			t.Fatalf("attachment after recovery = %+v, want waiting", att)
		}
	})
}

func TestSessionStatusRewritesWildcardServiceHostToLoopback(t *testing.T) {
	cases := []struct {
		name    string
		rewrite func(t *testing.T, serverURL string) string
	}{
		{
			name: "0.0.0.0 wildcard",
			rewrite: func(t *testing.T, serverURL string) string {
				t.Helper()
				u := parseURL(t, serverURL)
				u.Host = net.JoinHostPort("0.0.0.0", u.Port())
				return u.String()
			},
		},
		{
			name: ":: wildcard",
			rewrite: func(t *testing.T, serverURL string) string {
				t.Helper()
				u := parseURL(t, serverURL)
				u.Host = net.JoinHostPort("::", u.Port())
				return u.String()
			},
		},
		{
			name: "unspecified empty host",
			rewrite: func(t *testing.T, serverURL string) string {
				t.Helper()
				u := parseURL(t, serverURL)
				u.Host = ":" + u.Port()
				return u.String()
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, checker, oc := newSessionStatusFixture(t)
			tk := createSpawnFixtureTicket(t, rail, db, "Wildcard")
			attachRunningFixture(t, rail, db, launcher, checker, "ses_main", tk)
			home := os.Getenv("HOME")
			writeServiceFile(t, home, c.rewrite(t, oc.server.URL), oc.password)
			oc.set(func(f *fakeOpenCode) {
				f.sessions = []fakeOpenCodeSession{{ID: "ses_main", Directory: "/dir-main"}}
				f.active = []string{"ses_main"}
			})
			if err := checker.CheckSessionStatus(rail, db); err != nil {
				t.Fatalf("CheckSessionStatus: %v", err)
			}
			if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "working" {
				t.Fatalf("attachment = %+v, want working through rewritten wildcard host", att)
			}
		})
	}
}

func parseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse url %q: %v", raw, err)
	}
	return u
}

func TestSessionStatusHungServiceTimesOutPerRequest(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Hung")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_main", tk)
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_main", Directory: "/dir-main"}}
		f.active = []string{"ses_main"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("baseline CheckSessionStatus: %v", err)
	}
	if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "working" {
		t.Fatalf("baseline attachment = %+v, want working", att)
	}

	oc.set(func(f *fakeOpenCode) { f.hang = true })
	start := time.Now()
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("hung CheckSessionStatus: %v", err)
	}
	elapsed := time.Since(start)
	if elapsed < 1500*time.Millisecond || elapsed > 4*time.Second {
		t.Fatalf("hung CheckSessionStatus took %v, want per-request timeout around 2s", elapsed)
	}
	if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || !att.Running || att.SessionStatus != "" || att.SessionStatusLabel != "" {
		t.Fatalf("hung attachment = %+v, want running with unknown status", att)
	}
}

func TestSessionStatusSkipsHttpWhenNoRunningAttachmentsAndClearsSnapshot(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Skip")
	if _, err := ticket.Transition(rail, db, tk.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("transition to followed: %v", err)
	}
	attachRunningFixture(t, rail, db, launcher, checker, "ses_main", tk)
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_main", Directory: "/dir-main"}}
		f.active = []string{"ses_main"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "working" {
		t.Fatalf("baseline attachment = %+v, want working", att)
	}
	oc.resetRequests()
	launcher.agentWindows = nil
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check stopped: %v", err)
	}
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus no running: %v", err)
	}
	if got := oc.requestCount(); got != 0 {
		t.Fatalf("OpenCode requests = %d, want 0 when no running attachments exist", got)
	}
	if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.Running || att.SessionStatus != "" {
		t.Fatalf("stopped attachment = %+v, want not running with empty status", att)
	}
}

func TestSessionStatusEmitsStateChangeEventForAffectedTicketsOnlyOnChanges(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	first := createSpawnFixtureTicket(t, rail, db, "First")
	second := createSpawnFixtureTicket(t, rail, db, "Second")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_batch", first, second)
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_batch", Directory: "/dir-batch"}}
		f.active = []string{"ses_batch"}
	})
	events, unsubscribe := ticket.SubscribeAgentAttachmentStateChanges()
	t.Cleanup(unsubscribe)

	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	wantBatch := []string{first.RecordId, second.RecordId}
	expectAttachmentStateEvent(t, events, wantBatch)

	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("repeat CheckSessionStatus: %v", err)
	}
	expectNoAttachmentStateEvent(t, events)

	oc.set(func(f *fakeOpenCode) { f.active = nil })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("error CheckSessionStatus: %v", err)
	}
	expectAttachmentStateEvent(t, events, wantBatch)

	oc.set(func(f *fakeOpenCode) { f.sessionsStatus = http.StatusInternalServerError })
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("unknown CheckSessionStatus: %v", err)
	}
	expectAttachmentStateEvent(t, events, wantBatch)
	if att := listAttachment(t, rail, db, checker, first.RecordId); att == nil || att.SessionStatus != "" {
		t.Fatalf("first attachment = %+v, want unknown", att)
	}
}

func TestSessionStatusSummaryCountsDistinctRunningKnownAgentsAcrossBox(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	batchFirst := createSpawnFixtureTicket(t, rail, db, "Batch 1")
	batchSecond := createSpawnFixtureTicket(t, rail, db, "Batch 2")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_batch", batchFirst, batchSecond)
	errTk := createSpawnFixtureTicket(t, rail, db, "Error")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_err", errTk)
	waitTk := createSpawnFixtureTicket(t, rail, db, "Waiting")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_wait", waitTk)
	offTk := createSpawnFixtureTicket(t, rail, db, "Off")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_off", offTk)
	unknownTk := createSpawnFixtureTicket(t, rail, db, "Unknown")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_unknown", unknownTk)
	remarkIdle := createRemarkAgentTicket(t, rail, db, "Remark idle", "session=ses_remark_idle")
	remarkDup := createRemarkAgentTicket(t, rail, db, "Remark dup", "session=ses_batch")
	deletedRemark := createRemarkAgentTicket(t, rail, db, "Deleted", "session=ses_deleted")

	launcher.agentWindows = nil
	for _, w := range []AgentWindow{
		{Session: "dev", WindowId: "@ses_batch", WindowName: "win"},
		{Session: "dev", WindowId: "@ses_err", WindowName: "win"},
		{Session: "dev", WindowId: "@ses_wait", WindowName: "win"},
		{Session: "dev", WindowId: "@ses_unknown", WindowName: "win"},
	} {
		launcher.agentWindows = append(launcher.agentWindows, w)
	}
	launcher.processes = []AgentProcess{
		{Pid: 610, Ppid: 1, Tty: "ttys010", Args: "opencode --session ses_remark_idle"},
		{Pid: 611, Ppid: 1, Tty: "ttys011", Args: "opencode --session ses_batch"},
		{Pid: 612, Ppid: 1, Tty: "ttys012", Args: "opencode --session ses_deleted"},
	}
	if err := checker.Check(rail, db, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	if _, err := ticket.Delete(rail, db, deletedRemark.RecordId); err != nil {
		t.Fatalf("delete remark ticket: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_batch", Directory: "/dir-batch"},
			{ID: "ses_err", Outcome: "failed", Directory: "/dir-err"},
			{ID: "ses_wait", Directory: "/dir-wait"},
			{ID: "ses_off", Directory: "/dir-off"},
			{ID: "ses_remark_idle", Directory: "/dir-remark"},
			{ID: "ses_deleted", Directory: "/dir-deleted"},
		}
		f.active = []string{"ses_batch", "ses_off", "ses_deleted"}
		f.formItems["/dir-wait"] = []string{"ses_wait"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("AgentSummary: %v", err)
	}
	if summary.Attached != 4 {
		t.Fatalf("attached = %d, want 4 (working, idle, waiting, error distinct)", summary.Attached)
	}
	wantStates := []AgentSummaryState{
		{Value: "waiting", Label: "Waiting", Count: 1},
		{Value: "working", Label: "Working", Count: 1},
		{Value: "idle", Label: "Idle", Count: 1},
		{Value: "error", Label: "Error", Count: 1},
	}
	if !reflect.DeepEqual(summary.States, wantStates) {
		t.Fatalf("states = %+v, want %+v", summary.States, wantStates)
	}
	sum := 0
	for _, state := range summary.States {
		sum += state.Count
	}
	if sum != summary.Attached {
		t.Fatalf("state count sum = %d, attached = %d", sum, summary.Attached)
	}
	if att := listAttachment(t, rail, db, checker, remarkIdle.RecordId); att == nil || !att.Running || att.SessionStatus != "idle" {
		t.Fatalf("remark idle attachment = %+v, want running idle", att)
	}
	if att := listAttachment(t, rail, db, checker, remarkDup.RecordId); att == nil || !att.Running || att.SessionStatus != "working" {
		t.Fatalf("remark duplicate attachment = %+v, want running working", att)
	}
	if att := listAttachment(t, rail, db, checker, unknownTk.RecordId); att == nil || att.SessionStatus != "" {
		t.Fatalf("unknown attachment = %+v, want empty status", att)
	}
}

func TestSessionStatusSummaryCountsOnlyNonDeletedTickets(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	deletedTk := createSpawnFixtureTicket(t, rail, db, "Deleted")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_deleted_only", deletedTk)
	keptTk := createSpawnFixtureTicket(t, rail, db, "Kept")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_kept", keptTk)
	if err := db.Exec("UPDATE ticket SET deleted = ? WHERE record_id = ?", true, deletedTk.RecordId).Error; err != nil {
		t.Fatalf("mark ticket deleted: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{
			{ID: "ses_deleted_only", Directory: "/dir-deleted"},
			{ID: "ses_kept", Directory: "/dir-kept"},
		}
		f.active = []string{"ses_deleted_only", "ses_kept"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}
	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("AgentSummary: %v", err)
	}
	if summary.Attached != 1 {
		t.Fatalf("attached = %d, want 1 (only non-deleted ticket)", summary.Attached)
	}
	want := []AgentSummaryState{
		{Value: "waiting", Label: "Waiting", Count: 0},
		{Value: "working", Label: "Working", Count: 1},
		{Value: "idle", Label: "Idle", Count: 0},
		{Value: "error", Label: "Error", Count: 0},
	}
	if !reflect.DeepEqual(summary.States, want) {
		t.Fatalf("states = %+v, want %+v", summary.States, want)
	}
}

func TestSessionStatusSummaryIsZeroOnEmptyBox(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)
	summary, err := checker.Summarize(rail, db)
	if err != nil {
		t.Fatalf("AgentSummary: %v", err)
	}
	if summary.Attached != 0 {
		t.Fatalf("attached = %d, want 0", summary.Attached)
	}
	want := []AgentSummaryState{
		{Value: "waiting", Label: "Waiting", Count: 0},
		{Value: "working", Label: "Working", Count: 0},
		{Value: "idle", Label: "Idle", Count: 0},
		{Value: "error", Label: "Error", Count: 0},
	}
	if !reflect.DeepEqual(summary.States, want) {
		t.Fatalf("states = %+v, want %+v", summary.States, want)
	}
}

func TestSessionStatusCheckStartupIsImmediateIntervalIsTwoSecondsAndStopsCleanly(t *testing.T) {
	if SessionStatusCheckInterval != 2*time.Second {
		t.Fatalf("SessionStatusCheckInterval = %v, want 2s", SessionStatusCheckInterval)
	}
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Startup")
	launcher.agentWindows = []AgentWindow{{Session: "dev", WindowId: "@start", WindowName: "start"}}
	if err := ticket.RecordAgentAttachments(rail, db, ticket.RecordAgentAttachmentsParam{
		TicketIds: []string{tk.RecordId}, Agent: AgentOpencode, SessionId: "ses_start",
		TmuxSession: "dev", TmuxWindowId: "@start", TmuxWindowName: "start",
	}); err != nil {
		t.Fatalf("record attachment: %v", err)
	}
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_start", Directory: "/dir-start"}}
		f.active = []string{"ses_start"}
	})
	stop := checker.Start(rail, db, launcher)
	if att := listAttachment(t, rail, db, checker, tk.RecordId); att == nil || att.SessionStatus != "working" {
		stop()
		t.Fatalf("attachment immediately after Start = %+v, want working from startup check", att)
	}
	stop()
	stoppedRequests := oc.requestCount()
	deadline := time.Now().Add(2300 * time.Millisecond)
	select {
	case <-time.After(time.Until(deadline)):
	}
	if got := oc.requestCount(); got != stoppedRequests {
		t.Fatalf("OpenCode requests after stop = %d, want %d (no polling after stop)", got, stoppedRequests)
	}
	if !slices.Contains(oc.requestPaths(), "/api/info") {
		t.Fatalf("request paths = %v, want startup check hit /api/info", oc.requestPaths())
	}
}
