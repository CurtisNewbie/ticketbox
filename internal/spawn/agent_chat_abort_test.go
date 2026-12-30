// Seam: opencode V2 HTTP boundary — Agent Chat abort against an httptest fake opencode server
// discovered through HOME's service.json, with a temporary SQLite database.
package spawn

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type fakeAbortOpenCodeSession struct {
	ID        string
	ParentID  string
	Directory string
}

type fakeAbortOpenCodeRequest struct {
	Method   string
	Path     string
	RawQuery string
	Resume   string
	Username string
	Password string
	AuthOK   bool
	Body     []byte
}

type fakeAbortOpenCode struct {
	mu                       sync.Mutex
	server                   *httptest.Server
	password                 string
	requests                 []fakeAbortOpenCodeRequest
	sessions                 []fakeAbortOpenCodeSession
	active                   []string
	sessionsStatus           int
	sessionsBody             string
	activeStatus             int
	activeBody               string
	interruptStatus          int
	interruptBody            string
	interruptStatusBySession map[string]int
	interruptedBySession     map[string]bool
	inboxBodies              map[string]string
	waitStatus               int
	waitUnreachable          bool
	messageStatus            int
	messagePages             map[string]string
	stageStatus              int
	commitStatus             int
}

func newFakeAbortOpenCode(t *testing.T) *fakeAbortOpenCode {
	t.Helper()
	f := &fakeAbortOpenCode{
		password:                 "abort-secret",
		interruptStatusBySession: map[string]int{},
		interruptedBySession:     map[string]bool{},
		inboxBodies:              map[string]string{},
		messagePages:             map[string]string{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAbortOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	username, password, authOK := r.BasicAuth()
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	sessionId := ""
	if strings.HasPrefix(r.URL.Path, "/api/session/") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/api/session/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 && parts[len(parts)-1] == "interrupt" {
			sessionId = strings.Join(parts[:len(parts)-1], "/")
		}
	}
	f.mu.Lock()
	f.requests = append(f.requests, fakeAbortOpenCodeRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
		Resume:   r.URL.Query().Get("resume"),
		Username: username,
		Password: password,
		AuthOK:   authOK,
		Body:     body,
	})
	sessions := append([]fakeAbortOpenCodeSession(nil), f.sessions...)
	active := append([]string(nil), f.active...)
	sessionsStatus := f.sessionsStatus
	sessionsBody := f.sessionsBody
	activeStatus := f.activeStatus
	activeBody := f.activeBody
	interruptStatus := f.interruptStatus
	if status := f.interruptStatusBySession[sessionId]; status != 0 {
		interruptStatus = status
	}
	interruptBody := f.interruptBody
	interrupted := true
	if value, ok := f.interruptedBySession[sessionId]; ok {
		interrupted = value
	}
	inboxBody := f.inboxBodies[sessionId]
	waitStatus := f.waitStatus
	waitUnreachable := f.waitUnreachable
	messageStatus := f.messageStatus
	messagePage := f.messagePages[r.URL.Query().Get("cursor")]
	stageStatus := f.stageStatus
	commitStatus := f.commitStatus
	f.mu.Unlock()

	if !authOK || username != "opencode" || password != f.password {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/experimental/session/") && strings.HasSuffix(r.URL.Path, "/wait") {
		if waitUnreachable {
			if hijacker, ok := w.(http.Hijacker); ok {
				if conn, _, err := hijacker.Hijack(); err == nil {
					_ = conn.Close()
					return
				}
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if waitStatus != 0 && waitStatus != http.StatusNoContent {
			w.WriteHeader(waitStatus)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/interrupt") {
		if interruptStatus != 0 && interruptStatus != http.StatusOK {
			w.WriteHeader(interruptStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if interruptBody != "" {
			_, _ = w.Write([]byte(interruptBody))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"interrupted": interrupted})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/session" {
		if sessionsStatus != 0 && sessionsStatus != http.StatusOK {
			w.WriteHeader(sessionsStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if sessionsBody != "" {
			_, _ = w.Write([]byte(sessionsBody))
			return
		}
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
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/api/session/active" {
		if activeStatus != 0 && activeStatus != http.StatusOK {
			w.WriteHeader(activeStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if activeBody != "" {
			_, _ = w.Write([]byte(activeBody))
			return
		}
		data := make(map[string]any, len(active))
		for _, id := range active {
			data[id] = true
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message") {
		if messageStatus != 0 && messageStatus != http.StatusOK {
			w.WriteHeader(messageStatus)
			return
		}
		if messagePage == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(messagePage))
		return
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/revert/stage") {
		if stageStatus != 0 && stageStatus != http.StatusOK {
			w.WriteHeader(stageStatus)
			return
		}
		var payload struct {
			MessageID string `json:"messageID"`
		}
		_ = json.Unmarshal(body, &payload)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"messageID": payload.MessageID}})
		return
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/revert/commit") {
		if commitStatus != 0 && commitStatus != http.StatusNoContent {
			w.WriteHeader(commitStatus)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/inbox") {
		w.Header().Set("Content-Type", "application/json")
		body := inboxBody
		if body == "" {
			body = `{"data":[]}`
		}
		_, _ = w.Write([]byte(body))
		return
	}
	if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/session/") {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (f *fakeAbortOpenCode) set(fn func(*fakeAbortOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeAbortOpenCode) snapshot() []fakeAbortOpenCodeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeAbortOpenCodeRequest(nil), f.requests...)
}

func (f *fakeAbortOpenCode) resetRequests() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = nil
}

func seedAbortFixture(t *testing.T, oc *fakeAbortOpenCode) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeServiceFile(t, home, oc.server.URL, oc.password)
	oc.set(func(f *fakeAbortOpenCode) {
		f.sessions = []fakeAbortOpenCodeSession{
			{ID: "ses_root", Directory: "/work/root"},
			{ID: "ses_child", ParentID: "ses_root", Directory: "/work/root"},
			{ID: "ses_idle", ParentID: "ses_root", Directory: "/work/root"},
			{ID: "ses_grand", ParentID: "ses_child", Directory: "/work/root"},
			{ID: "ses_other", Directory: "/work/root"},
			{ID: "ses_other_child", ParentID: "ses_other", Directory: "/work/root"},
		}
		f.inboxBodies["ses_root"] = `{"data":[{"id":"msg_queued","type":"user","delivery":"queue","payload":{"text":"Keep queued"}}]}`
	})
	return home
}

func TestAbortAgentChatInterruptsActiveRootThenDescendantsWithResumeTrue(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_grand", "ses_other_child", "ses_root", "ses_child", "ses_other"}
		f.interruptedBySession = map[string]bool{
			"ses_root":  false,
			"ses_child": true,
			"ses_grand": false,
		}
	})

	res, err := AbortAgentChat(rail, db, " ses_root ", false)
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if res.SessionId != "ses_root" || !res.Interrupted {
		t.Fatalf("result = %+v, want ses_root interrupted true", res)
	}

	requests := oc.snapshot()
	var interruptIds []string
	for _, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request auth = %+v, want opencode basic auth", req)
		}
		if strings.Contains(req.Path, "/inbox") || req.Method == http.MethodDelete {
			t.Fatalf("abort request = %+v, must not touch inbox items or delete the session", req)
		}
		if req.Method == http.MethodPost && strings.HasSuffix(req.Path, "/interrupt") {
			id := strings.TrimSuffix(strings.TrimPrefix(req.Path, "/api/session/"), "/interrupt")
			interruptIds = append(interruptIds, id)
			if req.RawQuery != "resume=true" {
				t.Fatalf("interrupt query = %q, want resume=true", req.RawQuery)
			}
		}
	}
	wantOrder := []string{"ses_root", "ses_child", "ses_grand"}
	if !reflect.DeepEqual(interruptIds, wantOrder) {
		t.Fatalf("interrupt order = %v, want %v", interruptIds, wantOrder)
	}
	if len(requests) != 2+len(wantOrder) {
		t.Fatalf("requests = %+v, want session list, active lookup and %d interrupts only", requests, len(wantOrder))
	}
	for _, req := range requests[:2] {
		if req.Method != http.MethodGet || (req.Path != "/api/session" && req.Path != "/api/session/active") {
			t.Fatalf("lookup request = %+v, want GET session list/active", req)
		}
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, "ses_root")
	if err != nil {
		t.Fatalf("ObserveAgentChatSession: %v", err)
	}
	if !observed {
		t.Fatal("Agent Chat row was removed by abort")
	}
}

func TestAbortAgentChatIdleReturnsInterruptedFalseWithoutInterruptCall(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_other", "ses_other_child"}
	})

	res, err := AbortAgentChat(rail, db, " ses_root ", false)
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if res.SessionId != "ses_root" || res.Interrupted {
		t.Fatalf("result = %+v, want ses_root interrupted false", res)
	}
	requests := oc.snapshot()
	for _, req := range requests {
		if strings.HasSuffix(req.Path, "/interrupt") {
			t.Fatalf("idle abort called interrupt: %+v", req)
		}
	}
	if len(requests) != 2 {
		t.Fatalf("requests = %+v, want only session list and active lookup", requests)
	}
	if requests[0].Method != http.MethodGet || requests[0].Path != "/api/session" ||
		requests[1].Method != http.MethodGet || requests[1].Path != "/api/session/active" {
		t.Fatalf("requests = %+v, want GET session list then GET active", requests)
	}
}

func TestAbortAgentChatValidatesAndMapsFailures(t *testing.T) {
	rail := miso.EmptyRail()
	assertCode := func(t *testing.T, name string, err error, want string) {
		t.Helper()
		if got := spawnErrorCode(err); got != want {
			t.Fatalf("%s err = %v (code %q), want %q", name, err, got, want)
		}
	}

	t.Run("blank session", func(t *testing.T) {
		db := newSpawnTestDB(t)
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		_, err := AbortAgentChat(rail, db, "   ", false)
		assertCode(t, "blank session", err, ErrCodeValidationFailed)
		if len(oc.snapshot()) != 0 {
			t.Fatalf("requests = %+v, want none", oc.snapshot())
		}
	})

	t.Run("unknown chat", func(t *testing.T) {
		db := newSpawnTestDB(t)
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		_, err := AbortAgentChat(rail, db, "ses_unknown", false)
		assertCode(t, "unknown chat", err, ticket.ErrCodeAgentChatNotFound)
		if len(oc.snapshot()) != 0 {
			t.Fatalf("requests = %+v, want none", oc.snapshot())
		}
	})

	t.Run("missing service file", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		home := t.TempDir()
		t.Setenv("HOME", home)
		_, err := AbortAgentChat(rail, db, "ses_root", false)
		assertCode(t, "missing service file", err, ErrCodeAgentServiceUnavailable)
	})

	t.Run("unreachable service", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		oc.server.Close()
		_, err := AbortAgentChat(rail, db, "ses_root", false)
		assertCode(t, "unreachable service", err, ErrCodeAgentServiceUnavailable)
	})

	listCases := []struct {
		name     string
		setup    func(f *fakeAbortOpenCode)
		wantCode string
	}{
		{name: "session list unauthorized", setup: func(f *fakeAbortOpenCode) { f.sessionsStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "session list server error", setup: func(f *fakeAbortOpenCode) { f.sessionsStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentChatFailed},
		{name: "session list malformed", setup: func(f *fakeAbortOpenCode) { f.sessionsBody = `{"data":[` }, wantCode: ErrCodeAgentChatFailed},
		{name: "session list missing data", setup: func(f *fakeAbortOpenCode) { f.sessionsBody = `{}` }, wantCode: ErrCodeAgentChatFailed},
		{name: "active unauthorized", setup: func(f *fakeAbortOpenCode) { f.activeStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "active server error", setup: func(f *fakeAbortOpenCode) { f.activeStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentChatFailed},
		{name: "active malformed", setup: func(f *fakeAbortOpenCode) { f.activeBody = `{"data":` }, wantCode: ErrCodeAgentChatFailed},
		{name: "active missing data", setup: func(f *fakeAbortOpenCode) { f.activeBody = `{}` }, wantCode: ErrCodeAgentChatFailed},
		{name: "interrupt unauthorized", setup: func(f *fakeAbortOpenCode) { f.interruptStatus = http.StatusUnauthorized }, wantCode: ErrCodeAgentServiceUnavailable},
		{name: "interrupt server error", setup: func(f *fakeAbortOpenCode) { f.interruptStatus = http.StatusInternalServerError }, wantCode: ErrCodeAgentChatFailed},
		{name: "interrupt not found", setup: func(f *fakeAbortOpenCode) { f.interruptStatus = http.StatusNotFound }, wantCode: ErrCodeAgentChatFailed},
		{name: "interrupt malformed", setup: func(f *fakeAbortOpenCode) { f.interruptBody = `{` }, wantCode: ErrCodeAgentChatFailed},
	}
	for _, c := range listCases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			seedAgentChatRow(t, db, "ses_root")
			oc := newFakeAbortOpenCode(t)
			seedAbortFixture(t, oc)
			oc.set(func(f *fakeAbortOpenCode) {
				f.active = []string{"ses_root", "ses_child", "ses_grand"}
				c.setup(f)
			})
			_, err := AbortAgentChat(rail, db, "ses_root", false)
			assertCode(t, c.name, err, c.wantCode)
		})
	}

	t.Run("stops on first interrupt failure", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		oc.set(func(f *fakeAbortOpenCode) {
			f.active = []string{"ses_root", "ses_child", "ses_grand"}
			f.interruptStatusBySession["ses_root"] = http.StatusInternalServerError
		})
		_, err := AbortAgentChat(rail, db, "ses_root", false)
		assertCode(t, "root interrupt failure", err, ErrCodeAgentChatFailed)
		var interruptIds []string
		for _, req := range oc.snapshot() {
			if strings.HasSuffix(req.Path, "/interrupt") {
				interruptIds = append(interruptIds, strings.TrimSuffix(strings.TrimPrefix(req.Path, "/api/session/"), "/interrupt"))
			}
		}
		if !reflect.DeepEqual(interruptIds, []string{"ses_root"}) {
			t.Fatalf("interrupt ids = %v, want only ses_root before stopping", interruptIds)
		}
	})

	t.Run("partial failure after root interrupted returns error", func(t *testing.T) {
		db := newSpawnTestDB(t)
		seedAgentChatRow(t, db, "ses_root")
		oc := newFakeAbortOpenCode(t)
		seedAbortFixture(t, oc)
		oc.set(func(f *fakeAbortOpenCode) {
			f.active = []string{"ses_root", "ses_child", "ses_grand"}
			f.interruptedBySession["ses_root"] = true
			f.interruptStatusBySession["ses_child"] = http.StatusBadGateway
		})
		_, err := AbortAgentChat(rail, db, "ses_root", false)
		assertCode(t, "descendant interrupt failure", err, ErrCodeAgentChatFailed)
		var interruptIds []string
		for _, req := range oc.snapshot() {
			if strings.HasSuffix(req.Path, "/interrupt") {
				interruptIds = append(interruptIds, strings.TrimSuffix(strings.TrimPrefix(req.Path, "/api/session/"), "/interrupt"))
			}
		}
		if !reflect.DeepEqual(interruptIds, []string{"ses_root", "ses_child"}) {
			t.Fatalf("interrupt ids = %v, want root then child before stopping", interruptIds)
		}
	})
}

func abortRequestSequenceIndex(requests []fakeAbortOpenCodeRequest, method, path string) int {
	for i, req := range requests {
		if req.Method == method && req.Path == path {
			return i
		}
	}
	return -1
}

func abortRequestHasSuffix(requests []fakeAbortOpenCodeRequest, suffix string) bool {
	for _, req := range requests {
		if strings.HasSuffix(req.Path, suffix) {
			return true
		}
	}
	return false
}

func TestAbortAgentChatRestoreWaitsInspectsCopiesImagesStagesWithoutFilesAndCommits(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	pngBytes := testAgentChatPNG("restore-png")
	pngB64 := encodeAgentChatImageTestBytes(pngBytes)
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_root"}
		f.interruptedBySession["ses_root"] = true
		f.messagePages[""] = `{"data":[
			{"id":"msg_a","type":"assistant","content":[{"type":"text","text":"   "}],"error":{"type":"aborted","message":"Step interrupted"}},
			{"id":"msg_u2","type":"user","text":"latest prompt","files":[
				{"uri":"data:image/png;base64,` + pngB64 + `","name":"shot.png"},
				{"uri":"data:image/png;base64,@@@not-base64@@@","name":"broken.png"},
				{"uri":"data:application/pdf;base64,` + pngB64 + `","name":"document.pdf"},
				{"not":"an attachment"}
			]}
		],"cursor":{"previous":"","next":"older"}}`
		f.messagePages["older"] = `{"data":[
			{"id":"msg_u1","type":"user","text":"older prompt"}
		],"cursor":{"previous":"","next":""}}`
	})

	res, err := AbortAgentChat(rail, db, " ses_root ", true)
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if res.SessionId != "ses_root" || !res.Interrupted {
		t.Fatalf("result = %+v, want ses_root interrupted true", res)
	}
	if res.Restored == nil || res.Restored.Text != "latest prompt" {
		t.Fatalf("restored = %+v, want latest prompt", res.Restored)
	}
	if len(res.Restored.Images) != 1 || res.Restored.Images == nil {
		t.Fatalf("restored images = %+v, want one decoded image", res.Restored.Images)
	}
	image := res.Restored.Images[0]
	if image.RecordId == "" || image.Filename != "shot.png" || image.ContentType != ticket.ImageTypePNG || image.Size == 0 || image.Url == "" {
		t.Fatalf("restored image = %+v, want unbound PNG metadata", image)
	}
	var storedIds []string
	if err := db.Table(ticket.TableTicketImage).Pluck("record_id", &storedIds).Error; err != nil {
		t.Fatalf("list Ticket Image rows: %v", err)
	}
	if len(storedIds) != 1 || storedIds[0] != image.RecordId {
		t.Fatalf("stored Ticket Image ids = %v, want exactly %s", storedIds, image.RecordId)
	}
	var unbound int64
	if err := db.Table(ticket.TableTicketImage).Where("ticket_record_id IS NULL AND comment_record_id IS NULL").Count(&unbound).Error; err != nil {
		t.Fatalf("count unbound Ticket Images: %v", err)
	}
	if unbound != 1 {
		t.Fatalf("unbound Ticket Images = %d, want 1", unbound)
	}

	requests := oc.snapshot()
	for _, req := range requests {
		if !req.AuthOK || req.Username != "opencode" || req.Password != oc.password {
			t.Fatalf("request auth = %+v, want opencode basic auth", req)
		}
	}
	interruptIndex := abortRequestSequenceIndex(requests, http.MethodPost, "/api/session/ses_root/interrupt")
	waitIndex := abortRequestSequenceIndex(requests, http.MethodPost, "/api/experimental/session/ses_root/wait")
	messageIndex := abortRequestSequenceIndex(requests, http.MethodGet, "/api/session/ses_root/message")
	olderIndex := -1
	for i, req := range requests {
		if req.Method == http.MethodGet && req.Path == "/api/session/ses_root/message" && req.RawQuery == "cursor=older" {
			olderIndex = i
		}
	}
	stageIndex := abortRequestSequenceIndex(requests, http.MethodPost, "/api/session/ses_root/revert/stage")
	commitIndex := abortRequestSequenceIndex(requests, http.MethodPost, "/api/session/ses_root/revert/commit")
	if interruptIndex < 0 || waitIndex < 0 || messageIndex < 0 || olderIndex < 0 || stageIndex < 0 || commitIndex < 0 {
		t.Fatalf("requests = %+v, want interrupt, wait, paginated messages, stage and commit", requests)
	}
	if !(interruptIndex < waitIndex && waitIndex < messageIndex && messageIndex < olderIndex && olderIndex < stageIndex && stageIndex < commitIndex) {
		t.Fatalf("request order = interrupt:%d wait:%d message:%d older:%d stage:%d commit:%d, want wait, messages, stage, commit after interrupt", interruptIndex, waitIndex, messageIndex, olderIndex, stageIndex, commitIndex)
	}
	stage := requests[stageIndex]
	if stage.Method != http.MethodPost || !stage.AuthOK {
		t.Fatalf("stage request = %+v, want authenticated POST", stage)
	}
	var stagePayload map[string]any
	if err := json.Unmarshal(stage.Body, &stagePayload); err != nil {
		t.Fatalf("decode stage payload %q: %v", string(stage.Body), err)
	}
	if len(stagePayload) != 2 || stagePayload["messageID"] != "msg_u2" || stagePayload["files"] != false {
		t.Fatalf("stage payload = %#v, want messageID msg_u2 and files false", stagePayload)
	}
}

func TestAbortAgentChatRestoreGuardRejectsUnsafeTrailingMessagesWithoutRevert(t *testing.T) {
	cases := []struct {
		name     string
		messages string
	}{
		{
			name:     "no user message",
			messages: `{"data":[{"id":"msg_a","type":"assistant","content":[]}],"cursor":{"previous":"","next":""}}`,
		},
		{
			name:     "shell after user",
			messages: `{"data":[{"id":"msg_shell","type":"shell"},{"id":"msg_u","type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`,
		},
		{
			name:     "compaction after user",
			messages: `{"data":[{"id":"msg_compact","type":"compaction"},{"id":"msg_u","type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`,
		},
		{
			name:     "synthetic after user",
			messages: `{"data":[{"id":"msg_syn","type":"synthetic"},{"id":"msg_u","type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`,
		},
		{
			name:     "assistant tool after user",
			messages: `{"data":[{"id":"msg_a","type":"assistant","content":[{"type":"tool","id":"call_1","name":"shell"}]},{"id":"msg_u","type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`,
		},
		{
			name:     "assistant non-empty text after user",
			messages: `{"data":[{"id":"msg_a","type":"assistant","content":[{"type":"text","text":"visible output"}]},{"id":"msg_u","type":"user","text":"prompt"}],"cursor":{"previous":"","next":""}}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_root")
			oc := newFakeAbortOpenCode(t)
			seedAbortFixture(t, oc)
			oc.set(func(f *fakeAbortOpenCode) {
				f.active = []string{"ses_root"}
				f.interruptedBySession["ses_root"] = true
				f.messagePages[""] = c.messages
			})
			res, err := AbortAgentChat(rail, db, "ses_root", true)
			if err != nil {
				t.Fatalf("AbortAgentChat: %v", err)
			}
			if !res.Interrupted || res.Restored != nil {
				t.Fatalf("result = %+v, want interrupted true with no restored", res)
			}
			requests := oc.snapshot()
			if abortRequestHasSuffix(requests, "/revert/stage") || abortRequestHasSuffix(requests, "/revert/commit") {
				t.Fatalf("requests = %+v, want no revert for guard failure", requests)
			}
			if len(requests) == 0 || !abortRequestHasSuffix(requests, "/message") {
				t.Fatalf("requests = %+v, want wait and message inspection before guard rejection", requests)
			}
			var imageCount int64
			if err := db.Table(ticket.TableTicketImage).Count(&imageCount).Error; err != nil {
				t.Fatalf("count Ticket Images: %v", err)
			}
			if imageCount != 0 {
				t.Fatalf("Ticket Images = %d, want 0 for guard failure", imageCount)
			}
		})
	}
}

func TestAbortAgentChatRestoreAllowsEmptyAssistantOutputAndReturnsEmptyImages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_root"}
		f.interruptedBySession["ses_root"] = true
		f.messagePages[""] = `{"data":[
			{"id":"msg_a","type":"assistant","content":[{"type":"text","text":" \n\t "}],"error":{"type":"aborted","message":"Step interrupted"}},
			{"id":"msg_u","type":"user","text":"prompt only"},
			{"id":"msg_old_a","type":"assistant","content":[{"type":"tool","id":"call_old","name":"shell"}]},
			{"id":"msg_old_u","type":"user","text":"old prompt"}
		],"cursor":{"previous":"","next":""}}`
	})
	res, err := AbortAgentChat(rail, db, "ses_root", true)
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if !res.Interrupted || res.Restored == nil || res.Restored.Text != "prompt only" {
		t.Fatalf("result = %+v, want restored prompt only", res)
	}
	if res.Restored.Images == nil || len(res.Restored.Images) != 0 {
		t.Fatalf("restored images = %#v, want non-nil empty slice", res.Restored.Images)
	}
	requests := oc.snapshot()
	stageIndex := abortRequestSequenceIndex(requests, http.MethodPost, "/api/session/ses_root/revert/stage")
	commitIndex := abortRequestSequenceIndex(requests, http.MethodPost, "/api/session/ses_root/revert/commit")
	if stageIndex < 0 || commitIndex < 0 || stageIndex > commitIndex {
		t.Fatalf("requests = %+v, want stage then commit", requests)
	}
	var stagePayload map[string]any
	if err := json.Unmarshal(requests[stageIndex].Body, &stagePayload); err != nil {
		t.Fatalf("decode stage payload %q: %v", string(requests[stageIndex].Body), err)
	}
	if len(stagePayload) != 2 || stagePayload["messageID"] != "msg_u" || stagePayload["files"] != false {
		t.Fatalf("stage payload = %#v, want messageID msg_u and files false", stagePayload)
	}
}

func TestAbortAgentChatRestoreSkipsWaitAndRevertWhenNotInterruptedOrNotRequested(t *testing.T) {
	cases := []struct {
		name      string
		restore   bool
		interrupt bool
	}{
		{name: "interrupt false with restore true", restore: true, interrupt: false},
		{name: "restore false with interrupt true", restore: false, interrupt: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			rail := miso.EmptyRail()
			seedAgentChatRow(t, db, "ses_root")
			oc := newFakeAbortOpenCode(t)
			seedAbortFixture(t, oc)
			oc.set(func(f *fakeAbortOpenCode) {
				f.active = []string{"ses_root"}
				f.interruptedBySession["ses_root"] = c.interrupt
			})
			res, err := AbortAgentChat(rail, db, "ses_root", c.restore)
			if err != nil {
				t.Fatalf("AbortAgentChat: %v", err)
			}
			if res.Interrupted != c.interrupt || res.Restored != nil {
				t.Fatalf("result = %+v, want interrupted %v and no restored", res, c.interrupt)
			}
			requests := oc.snapshot()
			if len(requests) != 3 {
				t.Fatalf("requests = %+v, want session list, active lookup and interrupt only", requests)
			}
			for _, req := range requests {
				if strings.HasSuffix(req.Path, "/wait") || strings.HasSuffix(req.Path, "/message") || strings.Contains(req.Path, "/revert") {
					t.Fatalf("request = %+v, want no wait, message or revert call", req)
				}
			}
		})
	}
}

func TestAbortAgentChatRestoreMapsFailures(t *testing.T) {
	rail := miso.EmptyRail()
	assertCode := func(t *testing.T, name string, err error, want string) {
		t.Helper()
		if got := spawnErrorCode(err); got != want {
			t.Fatalf("%s err = %v (code %q), want %q", name, err, got, want)
		}
	}
	pngB64 := encodeAgentChatImageTestBytes(testAgentChatPNG("restore-failure"))
	messages := `{"data":[
		{"id":"msg_u","type":"user","text":"prompt","files":[{"uri":"data:image/png;base64,` + pngB64 + `","name":"shot.png"}]}
	],"cursor":{"previous":"","next":""}}`

	cases := []struct {
		name          string
		setup         func(f *fakeAbortOpenCode)
		wantCode      string
		wantStaged    bool
		wantCommitted bool
		wantImages    bool
	}{
		{
			name:     "wait status error",
			setup:    func(f *fakeAbortOpenCode) { f.waitStatus = http.StatusInternalServerError },
			wantCode: ErrCodeAgentChatFailed,
		},
		{
			name:     "wait unauthorized",
			setup:    func(f *fakeAbortOpenCode) { f.waitStatus = http.StatusUnauthorized },
			wantCode: ErrCodeAgentServiceUnavailable,
		},
		{
			name:     "wait unreachable",
			setup:    func(f *fakeAbortOpenCode) { f.waitUnreachable = true },
			wantCode: ErrCodeAgentServiceUnavailable,
		},
		{
			name:     "message read error",
			setup:    func(f *fakeAbortOpenCode) { f.messageStatus = http.StatusInternalServerError },
			wantCode: ErrCodeAgentChatFailed,
		},
		{
			name:     "message read not found",
			setup:    func(f *fakeAbortOpenCode) { f.messageStatus = http.StatusNotFound },
			wantCode: ErrCodeAgentChatFailed,
		},
		{
			name:       "stage status error",
			setup:      func(f *fakeAbortOpenCode) { f.stageStatus = http.StatusInternalServerError },
			wantCode:   ErrCodeAgentChatFailed,
			wantStaged: true,
			wantImages: true,
		},
		{
			name:       "stage unauthorized",
			setup:      func(f *fakeAbortOpenCode) { f.stageStatus = http.StatusUnauthorized },
			wantCode:   ErrCodeAgentServiceUnavailable,
			wantStaged: true,
			wantImages: true,
		},
		{
			name:          "commit status error",
			setup:         func(f *fakeAbortOpenCode) { f.commitStatus = http.StatusInternalServerError },
			wantCode:      ErrCodeAgentChatFailed,
			wantStaged:    true,
			wantCommitted: true,
			wantImages:    true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newSpawnTestDB(t)
			seedAgentChatRow(t, db, "ses_root")
			oc := newFakeAbortOpenCode(t)
			seedAbortFixture(t, oc)
			oc.set(func(f *fakeAbortOpenCode) {
				f.active = []string{"ses_root"}
				f.interruptedBySession["ses_root"] = true
				f.messagePages[""] = messages
				c.setup(f)
			})
			res, err := AbortAgentChat(rail, db, "ses_root", true)
			assertCode(t, c.name, err, c.wantCode)
			if res.Restored != nil || res.Interrupted {
				t.Fatalf("result = %+v, want zero result on restore error", res)
			}
			requests := oc.snapshot()
			if got := abortRequestHasSuffix(requests, "/revert/stage"); got != c.wantStaged {
				t.Fatalf("staged = %v, want %v; requests = %+v", got, c.wantStaged, requests)
			}
			if got := abortRequestHasSuffix(requests, "/revert/commit"); got != c.wantCommitted {
				t.Fatalf("committed = %v, want %v; requests = %+v", got, c.wantCommitted, requests)
			}
			var imageCount int64
			if err := db.Table(ticket.TableTicketImage).Where("ticket_record_id IS NULL AND comment_record_id IS NULL").Count(&imageCount).Error; err != nil {
				t.Fatalf("count unbound Ticket Images: %v", err)
			}
			if c.wantImages && imageCount != 1 {
				t.Fatalf("unbound Ticket Images = %d, want 1 left for retention sweep", imageCount)
			}
			if !c.wantImages && imageCount != 0 {
				t.Fatalf("unbound Ticket Images = %d, want 0", imageCount)
			}
		})
	}
}

func TestAbortAgentChatRestoreCapsCopiedImagesAtMaxTicketImages(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	pngB64 := encodeAgentChatImageTestBytes(testAgentChatPNG("cap"))
	entries := make([]string, ticket.MaxTicketImages+1)
	for i := range entries {
		entries[i] = `{"uri":"data:image/png;base64,` + pngB64 + `","name":"shot.png"}`
	}
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_root"}
		f.interruptedBySession["ses_root"] = true
		f.messagePages[""] = `{"data":[{"id":"msg_u","type":"user","text":"many","files":[` + strings.Join(entries, ",") + `]}],"cursor":{"previous":"","next":""}}`
	})
	res, err := AbortAgentChat(rail, db, "ses_root", true)
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if res.Restored == nil || len(res.Restored.Images) != ticket.MaxTicketImages {
		t.Fatalf("restored images = %d, want cap %d", len(res.Restored.Images), ticket.MaxTicketImages)
	}
	var imageCount int64
	if err := db.Table(ticket.TableTicketImage).Count(&imageCount).Error; err != nil {
		t.Fatalf("count Ticket Images: %v", err)
	}
	if imageCount != ticket.MaxTicketImages {
		t.Fatalf("Ticket Image rows = %d, want %d", imageCount, ticket.MaxTicketImages)
	}
}

func TestAbortAgentChatRestoreIgnoresContentOfNonAssistantMessagesAfterLastUser(t *testing.T) {
	db := newSpawnTestDB(t)
	rail := miso.EmptyRail()
	seedAgentChatRow(t, db, "ses_root")
	oc := newFakeAbortOpenCode(t)
	seedAbortFixture(t, oc)
	oc.set(func(f *fakeAbortOpenCode) {
		f.active = []string{"ses_root"}
		f.interruptedBySession["ses_root"] = true
		f.messagePages[""] = `{"data":[
			{"id":"msg_a","type":"assistant","content":[{"type":"text","text":"   "}],"error":{"type":"aborted","message":"Step interrupted"}},
			{"id":"msg_system","type":"system","content":[{"type":"text","text":"system note"},{"type":"tool","id":"call_sys","name":"shell"}]},
			{"id":"msg_u","type":"user","text":"prompt"}
		],"cursor":{"previous":"","next":""}}`
	})
	res, err := AbortAgentChat(rail, db, "ses_root", true)
	if err != nil {
		t.Fatalf("AbortAgentChat: %v", err)
	}
	if !res.Interrupted || res.Restored == nil || res.Restored.Text != "prompt" {
		t.Fatalf("result = %+v, want restored prompt despite non-assistant message content", res)
	}
	requests := oc.snapshot()
	if !abortRequestHasSuffix(requests, "/revert/stage") || !abortRequestHasSuffix(requests, "/revert/commit") {
		t.Fatalf("requests = %+v, want revert stage and commit", requests)
	}
}
