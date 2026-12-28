// Seam: opencode V2 HTTP boundary — Agent Chat pending permission listing, permission reply
// proxying and session-tree filtering against an httptest fake opencode server discovered through
// HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type fakePermissionOpenCodeRequest struct {
	Method    string
	Path      string
	Query     url.Values
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
	SessionID string
	RequestID string
}

type fakePermissionOpenCodeSession struct {
	ID        string
	ParentID  string
	Directory string
}

type fakeAgentChatPermissionsOpenCode struct {
	mu                         sync.Mutex
	server                     *httptest.Server
	password                   string
	requests                   []fakePermissionOpenCodeRequest
	sessions                   map[string]fakePermissionOpenCodeSession
	permissionsByDir           map[string][]map[string]any
	permissionsAfterReply      []map[string]any
	permissionStatus           int
	permissionBody             string
	permissionStatusAfterReply int
	permissionBodyAfterReply   string
	replyStatus                int
	replyStatusByKey           map[string]int
	replied                    int
}

func newFakeAgentChatPermissionsOpenCode(t *testing.T) *fakeAgentChatPermissionsOpenCode {
	t.Helper()
	f := &fakeAgentChatPermissionsOpenCode{
		password:         "permission-secret",
		sessions:         map[string]fakePermissionOpenCodeSession{},
		permissionsByDir: map[string][]map[string]any{},
		replyStatusByKey: map[string]int{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAgentChatPermissionsOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	req := fakePermissionOpenCodeRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		Query:    r.URL.Query(),
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Body:     body,
	}
	replySession, replyRequest, isReply := parsePermissionReplyPath(r.Method, r.URL.Path)
	if isReply {
		req.SessionID = replySession
		req.RequestID = replyRequest
	}

	f.mu.Lock()
	f.requests = append(f.requests, req)
	if !authOK || username != "opencode" || password != f.password {
		f.mu.Unlock()
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	sessions := make(map[string]fakePermissionOpenCodeSession, len(f.sessions))
	for id, session := range f.sessions {
		sessions[id] = session
	}
	permissionsByDir := make(map[string][]map[string]any, len(f.permissionsByDir))
	for dir, list := range f.permissionsByDir {
		permissionsByDir[dir] = copyPermissionMaps(list)
	}
	permissionStatus := f.permissionStatus
	permissionBody := f.permissionBody
	if f.replied > 0 && f.permissionStatusAfterReply != 0 {
		permissionStatus = f.permissionStatusAfterReply
		permissionBody = f.permissionBodyAfterReply
	}
	replyStatus := http.StatusNoContent
	if isReply {
		replyStatus = f.replyStatus
		if status := f.replyStatusByKey[replySession+"/"+replyRequest]; status != 0 {
			replyStatus = status
		}
		if replyStatus == 0 {
			replyStatus = http.StatusNoContent
		}
		if replyStatus == http.StatusNoContent {
			f.replied++
			if f.permissionsAfterReply != nil {
				dir := f.sessions[replySession].Directory
				f.permissionsByDir[dir] = copyPermissionMaps(f.permissionsAfterReply)
			} else {
				for dir, list := range f.permissionsByDir {
					filtered := make([]map[string]any, 0, len(list))
					for _, item := range list {
						if id, _ := item["id"].(string); id != replyRequest {
							filtered = append(filtered, item)
						}
					}
					f.permissionsByDir[dir] = filtered
				}
			}
		}
	}
	f.mu.Unlock()

	if isReply {
		if replyStatus != http.StatusNoContent {
			w.WriteHeader(replyStatus)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/permission/request" {
		if permissionStatus != 0 && permissionStatus != http.StatusOK {
			w.WriteHeader(permissionStatus)
			if permissionBody != "" {
				_, _ = w.Write([]byte(permissionBody))
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if permissionBody != "" {
			_, _ = w.Write([]byte(permissionBody))
			return
		}
		dir := r.URL.Query().Get("location[directory]")
		list := permissionsByDir[dir]
		if list == nil {
			list = make([]map[string]any, 0)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"location": map[string]any{"directory": dir},
			"data":     list,
		})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/form" {
		dir := r.URL.Query().Get("location[directory]")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"location": map[string]any{"directory": dir},
			"data":     make([]map[string]any, 0),
		})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/session" {
		data := make([]map[string]any, 0, len(sessions))
		for _, session := range sessions {
			item := map[string]any{
				"id":       session.ID,
				"location": map[string]any{"directory": session.Directory},
			}
			if session.ParentID != "" {
				item["parentID"] = session.ParentID
			}
			data = append(data, item)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") {
		rest := strings.TrimPrefix(r.URL.Path, "/api/session/")
		switch {
		case strings.HasSuffix(rest, "/message"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[],"cursor":{"previous":"","next":""}}`))
			return
		case strings.HasSuffix(rest, "/inbox"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[]}`))
			return
		case !strings.Contains(rest, "/"):
			session, ok := sessions[rest]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			item := map[string]any{
				"id":       session.ID,
				"location": map[string]any{"directory": session.Directory},
			}
			if session.ParentID != "" {
				item["parentID"] = session.ParentID
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"data": item})
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func parsePermissionReplyPath(method, path string) (string, string, bool) {
	if method != http.MethodPost || !strings.HasPrefix(path, "/api/session/") {
		return "", "", false
	}
	parts := strings.Split(strings.TrimPrefix(path, "/api/session/"), "/")
	if len(parts) != 4 || parts[1] != "permission" || parts[3] != "reply" {
		return "", "", false
	}
	return parts[0], parts[2], true
}

func copyPermissionMaps(list []map[string]any) []map[string]any {
	if list == nil {
		return nil
	}
	result := make([]map[string]any, len(list))
	for i, item := range list {
		result[i] = item
	}
	return result
}

func (f *fakeAgentChatPermissionsOpenCode) set(fn func(*fakeAgentChatPermissionsOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeAgentChatPermissionsOpenCode) snapshotRequests() []fakePermissionOpenCodeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakePermissionOpenCodeRequest(nil), f.requests...)
}

func (f *fakeAgentChatPermissionsOpenCode) resetRequests() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = nil
}

func seedPermissionsFixture(t *testing.T, f *fakeAgentChatPermissionsOpenCode) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, f.server.URL, f.password)
	f.set(func(f *fakeAgentChatPermissionsOpenCode) {
		f.sessions = map[string]fakePermissionOpenCodeSession{
			"ses_root":      {ID: "ses_root", Directory: "/work/root"},
			"ses_child":     {ID: "ses_child", ParentID: "ses_root", Directory: "/work/root"},
			"ses_grand":     {ID: "ses_grand", ParentID: "ses_child", Directory: "/work/root"},
			"ses_other_loc": {ID: "ses_other_loc", ParentID: "ses_root", Directory: "/work/other"},
			"ses_unrelated": {ID: "ses_unrelated", Directory: "/work/root"},
		}
	})
	return home
}

func permissionFixtureItems() []map[string]any {
	return []map[string]any{
		{
			"id":        "perm_root",
			"sessionID": "ses_root",
			"action":    "bash",
			"resources": []string{"rm -rf /tmp/x"},
			"save":      []string{"bash"},
			"metadata":  map[string]any{"command": "rm -rf /tmp/x", "description": "Remove temp", "hidden": "secret"},
			"source":    map[string]any{"type": "tool", "callID": "call_1"},
			"message":   "Allow this command?",
		},
		{
			"id":        "perm_child",
			"sessionID": "ses_child",
			"action":    "read",
			"resources": []string{},
			"save":      []string{},
		},
		{
			"id":        "perm_other_loc",
			"sessionID": "ses_other_loc",
			"action":    "read",
		},
		{
			"id":        "perm_grand",
			"sessionID": "ses_grand",
			"action":    "edit",
			"resources": []string{"main.go"},
		},
		{
			"id":        "perm_unrelated",
			"sessionID": "ses_unrelated",
			"action":    "bash",
		},
		{
			"id":        "perm_unknown",
			"sessionID": "ses_unknown",
			"action":    "bash",
		},
	}
}

func TestAgentChatMessagesReturnsPendingPermissionsForRootAndLocationDescendants(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAgentChatPermissionsOpenCode(t)
	seedPermissionsFixture(t, oc)
	oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
		f.permissionsByDir["/work/root"] = permissionFixtureItems()
		f.permissionsByDir["/work/other"] = []map[string]any{
			{"id": "perm_other_loc", "sessionID": "ses_other_loc", "action": "read"},
		}
	})

	got, err := GetAgentChatMessages(rail, db, "ses_root", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if got.PendingPermissions == nil {
		t.Fatal("pendingPermissions = nil, want array")
	}
	if len(got.PendingPermissions) != 3 {
		t.Fatalf("pendingPermissions = %+v, want root, child and grandchild permissions only", got.PendingPermissions)
	}
	wantIDs := []string{"perm_root", "perm_child", "perm_grand"}
	wantSessions := []string{"ses_root", "ses_child", "ses_grand"}
	for i := range wantIDs {
		if got.PendingPermissions[i].ID != wantIDs[i] || got.PendingPermissions[i].SessionId != wantSessions[i] {
			t.Fatalf("pendingPermissions[%d] = %+v, want %s/%s", i, got.PendingPermissions[i], wantIDs[i], wantSessions[i])
		}
	}
	root := got.PendingPermissions[0]
	if root.Action != "bash" || root.Message != "Allow this command?" {
		t.Fatalf("root permission = %+v, want action and message mapped", root)
	}
	if !reflect.DeepEqual(root.Resources, []string{"rm -rf /tmp/x"}) {
		t.Fatalf("root resources = %#v, want command resource", root.Resources)
	}
	if !reflect.DeepEqual(root.Save, []string{"bash"}) {
		t.Fatalf("root save = %#v, want bash", root.Save)
	}
	if root.Metadata["command"] != "rm -rf /tmp/x" || root.Metadata["description"] != "Remove temp" || root.Metadata["hidden"] != "secret" {
		t.Fatalf("root metadata = %#v, want opencode metadata preserved", root.Metadata)
	}
	if root.Source["type"] != "tool" || root.Source["callID"] != "call_1" {
		t.Fatalf("root source = %#v, want opencode source preserved", root.Source)
	}
	child := got.PendingPermissions[1]
	if child.Action != "read" || child.Message != "" || child.Metadata != nil || child.Source != nil {
		t.Fatalf("child permission = %+v, want optional fields null empty", child)
	}
	if child.Resources == nil || len(child.Resources) != 0 {
		t.Fatalf("child resources = %#v, want non-null empty array", child.Resources)
	}
	if child.Save == nil || len(child.Save) != 0 {
		t.Fatalf("child save = %#v, want non-null empty array", child.Save)
	}
	if !reflect.DeepEqual(got.PendingPermissions[2].Resources, []string{"main.go"}) {
		t.Fatalf("grandchild resources = %#v, want main.go", got.PendingPermissions[2].Resources)
	}

	requests := oc.snapshotRequests()
	sawPermissionList := false
	for _, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request auth = %+v, want opencode basic auth", req)
		}
		if req.Method == http.MethodGet && req.Path == "/api/permission/request" {
			if req.Query.Get("location[directory]") != "/work/root" {
				t.Fatalf("permission list query = %v, want /work/root", req.Query)
			}
			sawPermissionList = true
		}
	}
	if !sawPermissionList {
		t.Fatalf("requests = %+v, want GET /api/permission/request", requests)
	}
}

func TestAgentChatMessagesExcludesDescendantPermissionsInDifferentLocationWhenRootDirectoryEmpty(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_empty_root")
	oc := newFakeAgentChatPermissionsOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
		f.sessions = map[string]fakePermissionOpenCodeSession{
			"ses_empty_root":  {ID: "ses_empty_root", Directory: ""},
			"ses_empty_child": {ID: "ses_empty_child", ParentID: "ses_empty_root", Directory: ""},
			"ses_other_child": {ID: "ses_other_child", ParentID: "ses_empty_root", Directory: "/work/other"},
			"ses_unrelated":   {ID: "ses_unrelated", Directory: ""},
		}
		f.permissionsByDir[""] = []map[string]any{
			{"id": "perm_root", "sessionID": "ses_empty_root", "action": "bash"},
			{"id": "perm_empty_child", "sessionID": "ses_empty_child", "action": "read"},
			{"id": "perm_other_child", "sessionID": "ses_other_child", "action": "read"},
			{"id": "perm_unrelated", "sessionID": "ses_unrelated", "action": "read"},
		}
	})

	got, err := GetAgentChatMessages(rail, db, "ses_empty_root", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	ids := make([]string, 0, len(got.PendingPermissions))
	for _, permission := range got.PendingPermissions {
		ids = append(ids, permission.ID+"/"+permission.SessionId)
	}
	want := []string{"perm_root/ses_empty_root", "perm_empty_child/ses_empty_child"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("pendingPermissions = %v, want %v", ids, want)
	}
}

func TestAgentChatMessagesTreatsMissingPermissionLocationAsEmptyAndMapsFailures(t *testing.T) {
	rail := miso.EmptyRail()
	assertCode := func(t *testing.T, name string, err error, want string) {
		t.Helper()
		if got := spawnErrorCode(err); got != want {
			t.Fatalf("%s err = %v (code %q), want %q", name, err, got, want)
		}
	}

	t.Run("location not found degrades to empty", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		oc := newFakeAgentChatPermissionsOpenCode(t)
		seedPermissionsFixture(t, oc)
		oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
			f.permissionStatus = http.StatusNotFound
			f.permissionBody = agentChatLocationNotFoundBodyWithDirectory
		})
		got, err := GetAgentChatMessages(rail, db, "ses_root", "")
		if err != nil {
			t.Fatalf("GetAgentChatMessages: %v", err)
		}
		if got.PendingPermissions == nil || len(got.PendingPermissions) != 0 {
			t.Fatalf("pendingPermissions = %#v, want empty array", got.PendingPermissions)
		}
		for _, req := range oc.snapshotRequests() {
			if req.Method == http.MethodPost && strings.HasSuffix(req.Path, "/move") {
				t.Fatalf("requests = %+v, must not move session for permission-list missing location", oc.snapshotRequests())
			}
		}
	})

	cases := []struct {
		name     string
		setup    func(f *fakeAgentChatPermissionsOpenCode)
		wantCode string
	}{
		{name: "unauthorized", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "server error", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentChatFailed},
		{name: "unexpected not found", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionStatus = http.StatusNotFound }, wantCode: ErrCodeAgentChatFailed},
		{name: "malformed", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionBody = `{"data":[` }, wantCode: ErrCodeAgentChatFailed},
		{name: "missing data", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionBody = `{}` }, wantCode: ErrCodeAgentChatFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			seedAgentChatRow(t, db, "ses_root")
			oc := newFakeAgentChatPermissionsOpenCode(t)
			seedPermissionsFixture(t, oc)
			oc.set(c.setup)
			_, err := GetAgentChatMessages(rail, db, "ses_root", "")
			assertCode(t, c.name, err, c.wantCode)
		})
	}
}

func seedPermissionReplyFixture(t *testing.T) (*fakeAgentChatPermissionsOpenCode, *gorm.DB) {
	t.Helper()
	db := newSpawnTestDB(t)
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAgentChatPermissionsOpenCode(t)
	seedPermissionsFixture(t, oc)
	oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
		f.permissionsByDir["/work/root"] = []map[string]any{
			{"id": "perm_root", "sessionID": "ses_root", "action": "bash", "resources": []string{"rm -rf /tmp/x"}, "save": []string{}, "message": "Allow?"},
			{"id": "perm_child", "sessionID": "ses_child", "action": "edit", "resources": []string{"main.go"}},
			{"id": "perm_grand", "sessionID": "ses_grand", "action": "read"},
		}
	})
	return oc, db
}

func TestAgentChatPermissionReplyPostsDecisionForOwningSessionAndReturnsUpdatedList(t *testing.T) {
	rail := miso.EmptyRail()
	for _, decision := range []string{"once", "always", "reject"} {
		t.Run(decision, func(t *testing.T) {
			oc, db := seedPermissionReplyFixture(t)
			res, err := ReplyAgentChatPermission(rail, db, " ses_root ", " perm_child ", " "+decision+" ")
			if err != nil {
				t.Fatalf("ReplyAgentChatPermission: %v", err)
			}
			if res.SessionId != "ses_root" || res.RequestId != "perm_child" {
				t.Fatalf("result = %+v, want ses_root/perm_child echo", res)
			}
			if res.PendingPermissions == nil || len(res.PendingPermissions) != 2 {
				t.Fatalf("pendingPermissions = %#v, want two remaining permissions", res.PendingPermissions)
			}
			wantIDs := []string{"perm_root", "perm_grand"}
			for i, want := range wantIDs {
				if res.PendingPermissions[i].ID != want {
					t.Fatalf("pendingPermissions[%d] = %+v, want %s", i, res.PendingPermissions[i], want)
				}
			}
			requests := oc.snapshotRequests()
			var replyReqs []fakePermissionOpenCodeRequest
			permissionListCount := 0
			for _, req := range requests {
				if req.Method == http.MethodGet && req.Path == "/api/permission/request" {
					permissionListCount++
				}
				if req.Method == http.MethodPost {
					replyReqs = append(replyReqs, req)
				}
			}
			if permissionListCount != 2 {
				t.Fatalf("permission list requests = %d (%+v), want pre-reply and updated fetch", permissionListCount, requests)
			}
			if len(replyReqs) != 1 {
				t.Fatalf("reply requests = %+v, want one", replyReqs)
			}
			replyReq := replyReqs[0]
			if !replyReq.AuthOK || replyReq.Username != "opencode" || replyReq.Password != oc.password {
				t.Fatalf("reply auth = %+v, want opencode basic auth", replyReq)
			}
			if replyReq.Path != "/api/session/ses_child/permission/perm_child/reply" {
				t.Fatalf("reply path = %s, want owning child session and request id", replyReq.Path)
			}
			var payload map[string]any
			if err := json.Unmarshal(replyReq.Body, &payload); err != nil {
				t.Fatalf("decode reply body %q: %v", string(replyReq.Body), err)
			}
			if len(payload) != 1 || payload["decision"] != decision {
				t.Fatalf("reply payload = %#v, want only decision %q", payload, decision)
			}
		})
	}
}

func TestAgentChatPermissionReplyReturnsUpdatedServerListWhenRefreshSucceeds(t *testing.T) {
	rail := miso.EmptyRail()
	oc, db := seedPermissionReplyFixture(t)
	oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
		f.permissionsAfterReply = []map[string]any{
			{"id": "perm_new", "sessionID": "ses_grand", "action": "read"},
		}
	})
	res, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_child", "once")
	if err != nil {
		t.Fatalf("ReplyAgentChatPermission: %v", err)
	}
	if res.PendingPermissions == nil || len(res.PendingPermissions) != 1 || res.PendingPermissions[0].ID != "perm_new" {
		t.Fatalf("pendingPermissions = %+v, want updated server list with perm_new", res.PendingPermissions)
	}
}

func TestAgentChatPermissionReplyReturnsRefreshedServerListUnchangedAfterSuccess(t *testing.T) {
	rail := miso.EmptyRail()
	oc, db := seedPermissionReplyFixture(t)
	oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
		f.permissionsAfterReply = []map[string]any{
			{"id": "perm_child", "sessionID": "ses_child", "action": "edit"},
			{"id": "perm_new", "sessionID": "ses_grand", "action": "read"},
		}
	})
	res, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_child", "once")
	if err != nil {
		t.Fatalf("ReplyAgentChatPermission: %v", err)
	}
	if res.PendingPermissions == nil || len(res.PendingPermissions) != 2 {
		t.Fatalf("pendingPermissions = %+v, want refreshed server list as-is", res.PendingPermissions)
	}
	wantIDs := []string{"perm_child", "perm_new"}
	for i, want := range wantIDs {
		if res.PendingPermissions[i].ID != want {
			t.Fatalf("pendingPermissions[%d] = %+v, want %s", i, res.PendingPermissions[i], want)
		}
	}
}

func TestAgentChatPermissionReplyFallsBackToPreReplyListMinusAnsweredWhenRefreshFails(t *testing.T) {
	rail := miso.EmptyRail()
	for _, status := range []int{http.StatusInternalServerError, http.StatusUnauthorized} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			oc, db := seedPermissionReplyFixture(t)
			oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
				f.permissionStatusAfterReply = status
			})
			res, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_child", "always")
			if err != nil {
				t.Fatalf("ReplyAgentChatPermission: %v", err)
			}
			if res.PendingPermissions == nil || len(res.PendingPermissions) != 2 {
				t.Fatalf("pendingPermissions = %#v, want pre-reply list minus answered", res.PendingPermissions)
			}
			for _, permission := range res.PendingPermissions {
				if permission.ID == "perm_child" {
					t.Fatalf("pendingPermissions = %+v, answered id must be removed", res.PendingPermissions)
				}
			}
		})
	}

	t.Run("last permission yields empty array", func(t *testing.T) {
		oc, db := seedPermissionReplyFixture(t)
		oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
			f.permissionsByDir["/work/root"] = []map[string]any{
				{"id": "perm_root", "sessionID": "ses_root", "action": "bash"},
			}
			f.permissionStatusAfterReply = http.StatusInternalServerError
		})
		res, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_root", "reject")
		if err != nil {
			t.Fatalf("ReplyAgentChatPermission: %v", err)
		}
		if res.PendingPermissions == nil || len(res.PendingPermissions) != 0 {
			t.Fatalf("pendingPermissions = %#v, want non-null empty array", res.PendingPermissions)
		}
	})
}

func TestAgentChatPermissionReplyValidatesInputChatOwnershipAndFailures(t *testing.T) {
	rail := miso.EmptyRail()
	assertCode := func(t *testing.T, name string, err error, want string) {
		t.Helper()
		if got := spawnErrorCode(err); got != want {
			t.Fatalf("%s err = %v (code %q), want %q", name, err, got, want)
		}
	}

	t.Run("validation", func(t *testing.T) {
		oc, db := seedPermissionReplyFixture(t)
		cases := []struct {
			name      string
			sessionId string
			requestId string
			decision  string
		}{
			{name: "blank session", sessionId: "  ", requestId: "perm_root", decision: "once"},
			{name: "blank request", sessionId: "ses_root", requestId: "  ", decision: "once"},
			{name: "blank decision", sessionId: "ses_root", requestId: "perm_root", decision: "  "},
			{name: "invalid decision", sessionId: "ses_root", requestId: "perm_root", decision: "yes"},
			{name: "uppercase decision", sessionId: "ses_root", requestId: "perm_root", decision: "ONCE"},
		}
		for _, c := range cases {
			_, err := ReplyAgentChatPermission(rail, db, c.sessionId, c.requestId, c.decision)
			assertCode(t, c.name, err, ErrCodeValidationFailed)
		}
		if requests := oc.snapshotRequests(); len(requests) != 0 {
			t.Fatalf("requests for invalid input = %+v, want none", requests)
		}
	})

	t.Run("unknown chat", func(t *testing.T) {
		oc, db := seedPermissionReplyFixture(t)
		_, err := ReplyAgentChatPermission(rail, db, "ses_unknown", "perm_root", "once")
		assertCode(t, "unknown chat", err, ticket.ErrCodeAgentChatNotFound)
		if requests := oc.snapshotRequests(); len(requests) != 0 {
			t.Fatalf("requests for unknown chat = %+v, want none", requests)
		}
	})

	t.Run("missing service file", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		home := t.TempDir()
		t.Setenv("HOME", home)
		_, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_root", "once")
		assertCode(t, "missing service file", err, ErrCodeAgentServiceUnavailable)
	})

	t.Run("unreachable service", func(t *testing.T) {
		oc, db := seedPermissionReplyFixture(t)
		oc.server.Close()
		_, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_root", "once")
		assertCode(t, "unreachable service", err, ErrCodeAgentServiceUnavailable)
	})

	t.Run("request absent from chat tree", func(t *testing.T) {
		oc, db := seedPermissionReplyFixture(t)
		oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
			f.permissionsByDir["/work/root"] = append(f.permissionsByDir["/work/root"], map[string]any{
				"id": "perm_other_loc", "sessionID": "ses_other_loc", "action": "read",
			})
		})
		_, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_other_loc", "once")
		assertCode(t, "other location request", err, ErrCodeAgentPermissionNotFound)
		for _, req := range oc.snapshotRequests() {
			if req.Method == http.MethodPost {
				t.Fatalf("requests = %+v, must not post reply for unowned request", oc.snapshotRequests())
			}
		}
	})

	t.Run("missing location degrades to not found", func(t *testing.T) {
		oc, db := seedPermissionReplyFixture(t)
		oc.set(func(f *fakeAgentChatPermissionsOpenCode) {
			f.permissionStatus = http.StatusNotFound
			f.permissionBody = agentChatLocationNotFoundBodyWithDirectory
		})
		_, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_root", "once")
		assertCode(t, "location not found", err, ErrCodeAgentPermissionNotFound)
	})

	listFailureCases := []struct {
		name     string
		setup    func(f *fakeAgentChatPermissionsOpenCode)
		wantCode string
	}{
		{name: "pending list unauthorized", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "pending list server error", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentPermissionFailed},
		{name: "pending list malformed", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionBody = `{"data":[` }, wantCode: ErrCodeAgentPermissionFailed},
		{name: "pending list missing data", setup: func(f *fakeAgentChatPermissionsOpenCode) { f.permissionBody = `{}` }, wantCode: ErrCodeAgentPermissionFailed},
	}
	for _, c := range listFailureCases {
		t.Run(c.name, func(t *testing.T) {
			oc, db := seedPermissionReplyFixture(t)
			oc.set(c.setup)
			_, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_root", "once")
			assertCode(t, c.name, err, c.wantCode)
		})
	}

	replyCases := []struct {
		name     string
		status   int
		wantCode string
	}{
		{name: "invalid 400", status: http.StatusBadRequest, wantCode: ErrCodeAgentPermissionInvalid},
		{name: "not found 404", status: http.StatusNotFound, wantCode: ErrCodeAgentPermissionNotFound},
		{name: "unauthorized 401", status: http.StatusUnauthorized, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "server error 500", status: http.StatusInternalServerError, wantCode: ErrCodeAgentPermissionFailed},
		{name: "unexpected ok 200", status: http.StatusOK, wantCode: ErrCodeAgentPermissionFailed},
	}
	for _, c := range replyCases {
		t.Run("reply "+c.name, func(t *testing.T) {
			oc, db := seedPermissionReplyFixture(t)
			oc.set(func(f *fakeAgentChatPermissionsOpenCode) { f.replyStatus = c.status })
			_, err := ReplyAgentChatPermission(rail, db, "ses_root", "perm_child", "once")
			assertCode(t, c.name, err, c.wantCode)
			postCount := 0
			for _, req := range oc.snapshotRequests() {
				if req.Method == http.MethodPost {
					postCount++
				}
			}
			if postCount != 1 {
				t.Fatalf("reply POST requests = %d, want 1 with no retry", postCount)
			}
		})
	}
}

func TestSessionStatusWaitsForPendingPermissionRequestUntilAnswered(t *testing.T) {
	rail, db, launcher, checker, oc := newSessionStatusFixture(t)
	tk := createSpawnFixtureTicket(t, rail, db, "Permission waiting")
	attachRunningFixture(t, rail, db, launcher, checker, "ses_perm_wait", tk)
	oc.set(func(f *fakeOpenCode) {
		f.sessions = []fakeOpenCodeSession{{ID: "ses_perm_wait", Directory: "/dir-perm-wait"}}
		f.active = []string{"ses_perm_wait"}
		f.permissionItems["/dir-perm-wait"] = []string{"ses_perm_wait"}
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus waiting: %v", err)
	}
	att := listAttachment(t, rail, db, checker, tk.RecordId)
	if att == nil || att.SessionStatus != SessionStatusWaiting || att.SessionStatusLabel != "Waiting" {
		t.Fatalf("attachment with pending permission = %+v, want waiting", att)
	}
	oc.set(func(f *fakeOpenCode) {
		f.permissionItems["/dir-perm-wait"] = nil
	})
	if err := checker.CheckSessionStatus(rail, db); err != nil {
		t.Fatalf("CheckSessionStatus after answer: %v", err)
	}
	att = listAttachment(t, rail, db, checker, tk.RecordId)
	if att == nil || att.SessionStatus == SessionStatusWaiting {
		t.Fatalf("attachment after permission answered = %+v, want not waiting", att)
	}
}
