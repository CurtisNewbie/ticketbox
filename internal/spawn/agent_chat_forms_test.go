// Seam: opencode V2 HTTP boundary — question form snapshot listing, reply/cancel paths and
// descendant event mapping against an httptest fake opencode server discovered through HOME's
// service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

type fakeFormOpenCodeRequest struct {
	Method    string
	Path      string
	Query     url.Values
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
	SessionID string
	FormID    string
}

type fakeFormOpenCodeSession struct {
	ID        string
	ParentID  string
	Directory string
	Revert    map[string]any
}

type fakeAgentChatFormsOpenCode struct {
	mu                   sync.Mutex
	server               *httptest.Server
	password             string
	requests             []fakeFormOpenCodeRequest
	sessions             map[string]fakeFormOpenCodeSession
	formsByDir           map[string][]map[string]any
	messagePages         map[string]string
	messagePagesByCursor map[string]map[string]string
	formStatus           int
	formBody             string
	replyStatus          int
	cancelStatus         int
	promptStatus         int
	defaultReply         int
	defaultCancel        int
}

func newFakeAgentChatFormsOpenCode(t *testing.T) *fakeAgentChatFormsOpenCode {
	t.Helper()
	f := &fakeAgentChatFormsOpenCode{
		password:             "form-secret",
		sessions:             map[string]fakeFormOpenCodeSession{},
		formsByDir:           map[string][]map[string]any{},
		messagePages:         map[string]string{},
		messagePagesByCursor: map[string]map[string]string{},
		defaultReply:         http.StatusNoContent,
		defaultCancel:        http.StatusNoContent,
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAgentChatFormsOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	req := fakeFormOpenCodeRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		Query:    r.URL.Query(),
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Body:     body,
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/session/")
	parts := strings.Split(trimmed, "/")
	if strings.HasPrefix(r.URL.Path, "/api/session/") && len(parts) >= 1 {
		req.SessionID = parts[0]
		if len(parts) >= 3 && parts[1] == "form" {
			req.FormID = parts[2]
		}
	}
	f.mu.Lock()
	f.requests = append(f.requests, req)
	sessions := make(map[string]fakeFormOpenCodeSession, len(f.sessions))
	for k, v := range f.sessions {
		sessions[k] = v
	}
	formsByDir := make(map[string][]map[string]any, len(f.formsByDir))
	for k, v := range f.formsByDir {
		formsByDir[k] = append([]map[string]any(nil), v...)
	}
	messagePage := f.messagePages[req.SessionID]
	if pages, ok := f.messagePagesByCursor[req.SessionID]; ok {
		messagePage = pages[req.Query.Get("cursor")]
	}
	formStatus := f.formStatus
	formBody := f.formBody
	replyStatus := f.replyStatus
	cancelStatus := f.cancelStatus
	promptStatus := f.promptStatus
	if replyStatus == 0 {
		replyStatus = f.defaultReply
	}
	if cancelStatus == 0 {
		cancelStatus = f.defaultCancel
	}
	f.mu.Unlock()

	if !authOK || username != "opencode" || password != f.password {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.Path == "/api/form" {
		if formStatus != 0 && formStatus != http.StatusOK {
			w.WriteHeader(formStatus)
			if formBody != "" {
				_, _ = w.Write([]byte(formBody))
			}
			return
		}
		dir := r.URL.Query().Get("location[directory]")
		forms := formsByDir[dir]
		if forms == nil {
			forms = []map[string]any{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"location": map[string]any{"directory": dir},
			"data":     forms,
		})
		return
	}
	if r.URL.Path == "/api/permission/request" {
		dir := r.URL.Query().Get("location[directory]")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"location": map[string]any{"directory": dir},
			"data":     make([]map[string]any, 0),
		})
		return
	}
	if r.URL.Path == "/api/session" {
		data := make([]map[string]any, 0, len(sessions))
		for _, s := range sessions {
			item := map[string]any{
				"id":       s.ID,
				"location": map[string]any{"directory": s.Directory},
			}
			if s.ParentID != "" {
				item["parentID"] = s.ParentID
			}
			data = append(data, item)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/session/") {
		if len(parts) == 2 && parts[1] == "message" && r.Method == http.MethodGet {
			page := messagePage
			if page == "" {
				page = `{"data":[],"cursor":{"previous":"","next":""}}`
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(page))
			return
		}
		if len(parts) == 4 && parts[1] == "form" && parts[3] == "reply" && r.Method == http.MethodPost {
			if replyStatus != 0 && replyStatus != http.StatusNoContent {
				w.WriteHeader(replyStatus)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if len(parts) == 3 && parts[1] == "form" && r.Method == http.MethodDelete {
			if cancelStatus != 0 && cancelStatus != http.StatusNoContent {
				w.WriteHeader(cancelStatus)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if len(parts) == 3 && parts[1] == "revert" && parts[2] == "commit" && r.Method == http.MethodPost {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if len(parts) == 2 && parts[1] == "prompt" && r.Method == http.MethodPost {
			if promptStatus != 0 && promptStatus != http.StatusOK {
				w.WriteHeader(promptStatus)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"id":"msg_prompt"}}`))
			return
		}
		if len(parts) == 1 && r.Method == http.MethodGet {
			s, ok := sessions[parts[0]]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			item := map[string]any{
				"id":       s.ID,
				"location": map[string]any{"directory": s.Directory},
			}
			if s.ParentID != "" {
				item["parentID"] = s.ParentID
			}
			if s.Revert != nil {
				item["revert"] = s.Revert
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"data": item})
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func (f *fakeAgentChatFormsOpenCode) set(fn func(*fakeAgentChatFormsOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func seedFormsFixture(t *testing.T, f *fakeAgentChatFormsOpenCode) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, f.server.URL, f.password)
	f.set(func(f *fakeAgentChatFormsOpenCode) {
		f.sessions = map[string]fakeFormOpenCodeSession{
			"ses_root":      {ID: "ses_root", Directory: "/work/root"},
			"ses_child":     {ID: "ses_child", ParentID: "ses_root", Directory: "/work/root"},
			"ses_grand":     {ID: "ses_grand", ParentID: "ses_child", Directory: "/work/root"},
			"ses_other_loc": {ID: "ses_other_loc", ParentID: "ses_root", Directory: "/work/other"},
			"ses_unrelated": {ID: "ses_unrelated", Directory: "/work/root"},
		}
	})
	return home
}

func TestAgentChatMessagesReturnsPendingFormsForRootAndLocationDescendants(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAgentChatFormsOpenCode(t)
	seedFormsFixture(t, oc)
	rootFormJSON := `{
		"id": "frm_root",
		"sessionID": "ses_root",
		"title": "Root question",
		"metadata": {"source": "plan", "count": 2},
		"fields": [
			{"key":"env","type":"string","title":"Environment","description":"Pick one","required":true,"options":[{"value":"dev","label":"Dev"},{"value":"prod","label":"Prod"}],"custom":true},
			{"key":"count","type":"integer","minimum":1,"maximum":5,"default":2},
			{"key":"flags","type":"multiselect","options":[{"value":"a","label":"A"}],"default":["a"]},
			{"key":"ref","type":"external","url":"https://example.test/docs","title":"Docs"},
			{"key":"note","type":"string","when":[{"key":"env","op":"eq","value":"dev"}],"pattern":"^[a-z]+$","maxLength":8}
		]
	}`
	childForm := map[string]any{
		"id":        "frm_child",
		"sessionID": "ses_child",
		"title":     "Child question",
		"fields": []any{
			map[string]any{"key": "ok", "type": "boolean", "title": "OK?", "required": true},
		},
	}
	grandForm := map[string]any{
		"id":        "frm_grand",
		"sessionID": "ses_grand",
		"title":     "Grandchild question",
		"fields": []any{
			map[string]any{"key": "amount", "type": "number", "minimum": 0},
		},
	}
	otherForm := map[string]any{"id": "frm_other_loc", "sessionID": "ses_other_loc", "title": "Other location", "fields": []any{}}
	unrelatedForm := map[string]any{"id": "frm_unrelated", "sessionID": "ses_unrelated", "title": "Unrelated", "fields": []any{}}
	unknownForm := map[string]any{"id": "frm_unknown", "sessionID": "ses_unknown", "title": "Unknown", "fields": []any{}}
	var rootForm map[string]any
	if err := json.Unmarshal([]byte(rootFormJSON), &rootForm); err != nil {
		t.Fatalf("decode fixture root form: %v", err)
	}
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.formsByDir["/work/root"] = []map[string]any{rootForm, childForm, otherForm, grandForm, unrelatedForm, unknownForm}
		f.formsByDir["/work/other"] = []map[string]any{otherForm}
	})

	got, err := GetAgentChatMessages(rail, db, "ses_root", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if got.PendingForms == nil {
		t.Fatal("pendingForms = nil, want array")
	}
	if len(got.PendingForms) != 3 {
		t.Fatalf("pendingForms = %+v, want root, child and grandchild forms only", got.PendingForms)
	}
	wantIDs := []string{"frm_root", "frm_child", "frm_grand"}
	wantSessions := []string{"ses_root", "ses_child", "ses_grand"}
	for i := range wantIDs {
		if got.PendingForms[i].ID != wantIDs[i] || got.PendingForms[i].SessionId != wantSessions[i] {
			t.Fatalf("pendingForms[%d] = %+v, want %s/%s", i, got.PendingForms[i], wantIDs[i], wantSessions[i])
		}
	}
	var wantRoot AgentChatPendingForm
	if err := json.Unmarshal([]byte(rootFormJSON), &wantRoot); err != nil {
		t.Fatalf("decode expected root form: %v", err)
	}
	if !reflect.DeepEqual(got.PendingForms[0], wantRoot) {
		t.Fatalf("root form = %#v, want %#v", got.PendingForms[0], wantRoot)
	}
	if got.PendingForms[1].Title != "Child question" || len(got.PendingForms[1].Fields) != 1 ||
		got.PendingForms[1].Fields[0]["type"] != "boolean" {
		t.Fatalf("child form = %+v, want preserved fields", got.PendingForms[1])
	}

	oc.mu.Lock()
	requests := append([]fakeFormOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	var sawSession, sawList, sawLocationForm bool
	for _, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request auth = %+v, want opencode basic auth", req)
		}
		switch {
		case req.Method == http.MethodGet && req.Path == "/api/session/ses_root":
			sawSession = true
		case req.Method == http.MethodGet && req.Path == "/api/session":
			sawList = true
		case req.Method == http.MethodGet && req.Path == "/api/form":
			if req.Query.Get("location[directory]") != "/work/root" {
				t.Fatalf("location form query = %v, want /work/root", req.Query)
			}
			sawLocationForm = true
		}
	}
	if !sawSession || !sawList || !sawLocationForm {
		t.Fatalf("requests = %s, want root session, session list and location form calls", fmt.Sprintf("%+v", requests))
	}
}

func TestAgentChatMessagesExcludesDescendantFormsInDifferentLocationWhenRootDirectoryEmpty(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_empty_root")
	oc := newFakeAgentChatFormsOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.sessions = map[string]fakeFormOpenCodeSession{
			"ses_empty_root":  {ID: "ses_empty_root", Directory: ""},
			"ses_empty_child": {ID: "ses_empty_child", ParentID: "ses_empty_root", Directory: ""},
			"ses_other_child": {ID: "ses_other_child", ParentID: "ses_empty_root", Directory: "/work/other"},
			"ses_unrelated":   {ID: "ses_unrelated", Directory: ""},
		}
		f.formsByDir[""] = []map[string]any{
			{"id": "frm_root", "sessionID": "ses_empty_root", "title": "Root", "fields": []any{}},
			{"id": "frm_empty_child", "sessionID": "ses_empty_child", "title": "Same location", "fields": []any{}},
			{"id": "frm_other_child", "sessionID": "ses_other_child", "title": "Other location", "fields": []any{}},
			{"id": "frm_unrelated", "sessionID": "ses_unrelated", "title": "Unrelated", "fields": []any{}},
		}
	})

	got, err := GetAgentChatMessages(rail, db, "ses_empty_root", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	ids := make([]string, 0, len(got.PendingForms))
	for _, form := range got.PendingForms {
		ids = append(ids, form.ID+"/"+form.SessionId)
	}
	want := []string{"frm_root/ses_empty_root", "frm_empty_child/ses_empty_child"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("pendingForms = %v, want %v", ids, want)
	}
}

func TestAgentChatMessagesTreatsMissingLocationAsNoPendingForms(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatWithHome(t, db, "ses_gone_root", "gone-home")
	if _, err := createFixtureHomeOption(t, rail, db, "gone-home", t.TempDir()); err != nil {
		t.Fatalf("create home option: %v", err)
	}
	oc := newFakeAgentChatFormsOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.sessions = map[string]fakeFormOpenCodeSession{
			"ses_gone_root": {ID: "ses_gone_root", Directory: "/work/gone"},
		}
		f.formStatus = http.StatusNotFound
		f.formBody = `{"_tag":"LocationNotFoundError","location":{"directory":"/work/gone"},"message":"Location not found: /work/gone"}`
	})

	got, err := GetAgentChatMessages(rail, db, "ses_gone_root", "")
	if err != nil {
		t.Fatalf("GetAgentChatMessages: %v", err)
	}
	if got.PendingForms == nil || len(got.PendingForms) != 0 {
		t.Fatalf("pendingForms = %#v, want empty array", got.PendingForms)
	}
	oc.mu.Lock()
	requests := append([]fakeFormOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	for _, req := range requests {
		if req.Path == "/api/session/ses_gone_root/move" {
			t.Fatalf("requests = %+v, must not move session for form-list missing location", requests)
		}
	}
}

func TestAgentChatMessagesStillFailsOnUnexpectedFormListNotFound(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_form_404_root")
	oc := newFakeAgentChatFormsOpenCode(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAgentChatFormsOpenCode) {
		f.sessions = map[string]fakeFormOpenCodeSession{
			"ses_form_404_root": {ID: "ses_form_404_root", Directory: "/work/root"},
		}
		f.formStatus = http.StatusNotFound
	})

	_, err := GetAgentChatMessages(rail, db, "ses_form_404_root", "")
	if got := spawnErrorCode(err); got != ErrCodeAgentChatFailed {
		t.Fatalf("form list unexpected 404 err = %v (code %q), want %q", err, got, ErrCodeAgentChatFailed)
	}
}

func TestAgentChatFormReplyAndDismissProxyOwningSessionAndFormId(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	oc := newFakeAgentChatFormsOpenCode(t)
	seedFormsFixture(t, oc)

	answer := map[string]any{
		"name":  "Ada",
		"count": float64(2),
		"ok":    true,
		"tags":  []any{"a", "b"},
	}
	reply, err := ReplyAgentChatForm(rail, db, " ses_child ", " frm_1 ", answer)
	if err != nil {
		t.Fatalf("ReplyAgentChatForm: %v", err)
	}
	if reply.SessionId != "ses_child" || reply.FormId != "frm_1" {
		t.Fatalf("reply result = %+v, want ses_child/frm_1 echo", reply)
	}
	dismiss, err := DismissAgentChatForm(rail, "ses_child", "frm_2")
	if err != nil {
		t.Fatalf("DismissAgentChatForm: %v", err)
	}
	if dismiss.SessionId != "ses_child" || dismiss.FormId != "frm_2" {
		t.Fatalf("dismiss result = %+v, want ses_child/frm_2 echo", dismiss)
	}

	oc.mu.Lock()
	requests := append([]fakeFormOpenCodeRequest(nil), oc.requests...)
	oc.mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("requests = %+v, want one reply and one dismiss call", requests)
	}
	for _, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request auth = %+v, want opencode basic auth", req)
		}
	}
	replyReq := requests[0]
	if replyReq.Method != http.MethodPost || replyReq.Path != "/api/session/ses_child/form/frm_1/reply" {
		t.Fatalf("reply request = %s %s, want POST reply path", replyReq.Method, replyReq.Path)
	}
	var payload map[string]any
	if err := json.Unmarshal(replyReq.Body, &payload); err != nil {
		t.Fatalf("decode reply body %q: %v", string(replyReq.Body), err)
	}
	if len(payload) != 1 || !reflect.DeepEqual(payload["answer"], map[string]any{
		"name":  "Ada",
		"count": float64(2),
		"ok":    true,
		"tags":  []any{"a", "b"},
	}) {
		t.Fatalf("reply payload = %#v, want only answer map", payload)
	}
	dismissReq := requests[1]
	if dismissReq.Method != http.MethodDelete || dismissReq.Path != "/api/session/ses_child/form/frm_2" {
		t.Fatalf("dismiss request = %s %s, want DELETE form path", dismissReq.Method, dismissReq.Path)
	}
	if len(dismissReq.Body) != 0 {
		t.Fatalf("dismiss body = %q, want empty", string(dismissReq.Body))
	}
}

func TestAgentChatFormOperationsValidateAndMapFailures(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	oc := newFakeAgentChatFormsOpenCode(t)
	home := seedFormsFixture(t, oc)
	assertCode := func(name string, err error, want string) {
		t.Helper()
		if got := spawnErrorCode(err); got != want {
			t.Fatalf("%s err = %v (code %q), want %q", name, err, got, want)
		}
	}
	resetRequests := func() {
		oc.set(func(f *fakeAgentChatFormsOpenCode) {
			f.requests = nil
			f.replyStatus = 0
			f.cancelStatus = 0
		})
	}
	requestCount := func() int {
		oc.mu.Lock()
		defer oc.mu.Unlock()
		return len(oc.requests)
	}

	resetRequests()
	_, err := ReplyAgentChatForm(rail, db, "  ", "frm_1", map[string]any{"a": "b"})
	assertCode("reply blank session", err, ErrCodeValidationFailed)
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "  ", map[string]any{"a": "b"})
	assertCode("reply blank form", err, ErrCodeValidationFailed)
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "frm_1", nil)
	assertCode("reply missing answer", err, ErrCodeValidationFailed)
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "frm_1", map[string]any{"": "b"})
	assertCode("reply blank answer key", err, ErrCodeValidationFailed)
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "frm_1", map[string]any{"a": nil})
	assertCode("reply nil answer value", err, ErrCodeValidationFailed)
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "frm_1", map[string]any{"a": map[string]any{"b": "c"}})
	assertCode("reply object answer value", err, ErrCodeValidationFailed)
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "frm_1", map[string]any{"a": []any{"ok", float64(1)}})
	assertCode("reply mixed array answer value", err, ErrCodeValidationFailed)
	_, err = DismissAgentChatForm(rail, " ", "frm_1")
	assertCode("dismiss blank session", err, ErrCodeValidationFailed)
	_, err = DismissAgentChatForm(rail, "ses_child", "")
	assertCode("dismiss blank form", err, ErrCodeValidationFailed)
	if count := requestCount(); count != 0 {
		t.Fatalf("requests for invalid calls = %d, want 0", count)
	}

	cases := []struct {
		name     string
		dismiss  bool
		status   int
		wantCode string
	}{
		{name: "reply auth rejected", status: http.StatusUnauthorized, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "reply invalid answer", status: http.StatusBadRequest, wantCode: ErrCodeAgentFormInvalid},
		{name: "reply not found", status: http.StatusNotFound, wantCode: ErrCodeAgentFormNotFound},
		{name: "reply settled", status: http.StatusConflict, wantCode: ErrCodeAgentFormSettled},
		{name: "reply upstream error", status: http.StatusInternalServerError, wantCode: ErrCodeAgentFormFailed},
		{name: "reply unexpected 200", status: http.StatusOK, wantCode: ErrCodeAgentFormFailed},
		{name: "dismiss auth rejected", dismiss: true, status: http.StatusUnauthorized, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "dismiss bad request", dismiss: true, status: http.StatusBadRequest, wantCode: ErrCodeAgentFormFailed},
		{name: "dismiss not found", dismiss: true, status: http.StatusNotFound, wantCode: ErrCodeAgentFormNotFound},
		{name: "dismiss settled", dismiss: true, status: http.StatusConflict, wantCode: ErrCodeAgentFormSettled},
		{name: "dismiss upstream error", dismiss: true, status: http.StatusInternalServerError, wantCode: ErrCodeAgentFormFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resetRequests()
			oc.set(func(f *fakeAgentChatFormsOpenCode) {
				if c.dismiss {
					f.cancelStatus = c.status
				} else {
					f.replyStatus = c.status
				}
			})
			if c.dismiss {
				_, err := DismissAgentChatForm(rail, "ses_child", "frm_1")
				assertCode(c.name, err, c.wantCode)
			} else {
				_, err := ReplyAgentChatForm(rail, db, "ses_child", "frm_1", map[string]any{"a": "b"})
				assertCode(c.name, err, c.wantCode)
			}
			if count := requestCount(); count != 1 {
				t.Fatalf("requests = %d, want 1 with no retry", count)
			}
		})
	}

	resetRequests()
	oc.server.Close()
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "frm_1", map[string]any{"a": "b"})
	assertCode("reply unreachable", err, ErrCodeAgentServiceUnavailable)
	_, err = DismissAgentChatForm(rail, "ses_child", "frm_1")
	assertCode("dismiss unreachable", err, ErrCodeAgentServiceUnavailable)

	if err := removeServiceFile(home); err != nil {
		t.Fatalf("remove service file: %v", err)
	}
	_, err = ReplyAgentChatForm(rail, db, "ses_child", "frm_1", map[string]any{"a": "b"})
	assertCode("reply missing service file", err, ErrCodeAgentServiceUnavailable)
	_, err = DismissAgentChatForm(rail, "ses_child", "frm_1")
	assertCode("dismiss missing service file", err, ErrCodeAgentServiceUnavailable)
}
