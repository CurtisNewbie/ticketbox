// Seam: web HTTP handlers — GET /ticket/agent-summary, additive Agent Attachment session
// status fields in /ticket/list and /ticket/attachment, and the agent-attachments-changed SSE
// event on session status change over the miso gin router.
package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type webFakeOpenCodeSession struct {
	ID        string
	ParentID  string
	Title     string
	Outcome   string
	Directory string
	Model     any
	Updated   int64
	HasParent bool
	Revert    any
}

type webFakeOpenCodeRevertRequest struct {
	Method    string
	SessionId string
	Action    string
	Path      string
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
}

type webFakeOpenCodeMoveRequest struct {
	Method    string
	SessionId string
	Path      string
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
}

type webFakeOpenCodeMessageRequest struct {
	SessionId string
	Cursor    string
	Username  string
	Password  string
	AuthOK    bool
}

type webFakeOpenCodeMessageGetRequest struct {
	SessionId string
	MessageId string
	Username  string
	Password  string
	AuthOK    bool
}

type webFakeOpenCodePromptRequest struct {
	SessionId string
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
}

type webFakeOpenCodeCompactRequest struct {
	SessionId  string
	Username   string
	Password   string
	AuthOK     bool
	Body       []byte
	ReceivedAt int64
}

type webFakeOpenCodeFormRequest struct {
	Method    string
	SessionId string
	FormId    string
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
}

type webFakeOpenCodeReadRequest struct {
	Method    string
	Path      string
	RawQuery  string
	Directory string
	Username  string
	Password  string
	AuthOK    bool
}

type webFakeOpenCodeInboxDeleteRequest struct {
	SessionId string
	MessageId string
	Path      string
	Username  string
	Password  string
	AuthOK    bool
}

type webFakeOpenCodeInterruptRequest struct {
	SessionId string
	Path      string
	RawQuery  string
	Resume    string
	Username  string
	Password  string
	AuthOK    bool
}

type webFakeOpenCodePermissionReplyRequest struct {
	SessionId string
	RequestId string
	Path      string
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
}

type webFakeOpenCodeModelSwitchRequest struct {
	SessionId string
	Path      string
	RawQuery  string
	Username  string
	Password  string
	AuthOK    bool
	Body      []byte
}

type webFakeOpenCode struct {
	mu                       sync.Mutex
	server                   *httptest.Server
	password                 string
	sessions                 []webFakeOpenCodeSession
	sessionsStatus           int
	createStatus             int
	createBody               string
	active                   []string
	activeStatus             int
	formItems                map[string][]string
	formsByDir               map[string][]map[string]any
	permissionItems          map[string][]string
	permissionsByDir         map[string][]map[string]any
	permissionStatus         int
	permissionBody           string
	permissionReplyStatus    int
	permissionReplyRequests  []webFakeOpenCodePermissionReplyRequest
	messagePages             map[string]map[string]string
	messages                 map[string]map[string]string
	messageStatus            int
	messageRequests          []webFakeOpenCodeMessageRequest
	messageGetRequests       []webFakeOpenCodeMessageGetRequest
	inboxBodies              map[string]string
	inboxStatus              int
	inboxRequests            []webFakeOpenCodeReadRequest
	inboxDeleteStatus        int
	inboxDeleteRequests      []webFakeOpenCodeInboxDeleteRequest
	interruptStatus          int
	interruptBody            string
	interruptStatusBySession map[string]int
	interruptedBySession     map[string]bool
	interruptRequests        []webFakeOpenCodeInterruptRequest
	promptStatus             int
	promptBody               string
	promptGate               <-chan struct{}
	promptRequests           []webFakeOpenCodePromptRequest
	compactStatus            int
	compactBody              string
	compactRequests          []webFakeOpenCodeCompactRequest
	commandBody              string
	commandRequests          []webFakeOpenCodePromptRequest
	formReplyStatus          int
	formCancelStatus         int
	formRequests             []webFakeOpenCodeFormRequest
	sessionGetStatus         int
	sessionBody              string
	commandStatus            int
	commandsByDir            map[string][]map[string]any
	models                   []map[string]any
	modelsStatus             int
	modelsBody               string
	providers                []map[string]any
	providerStatus           int
	providerBody             string
	modelSwitchStatus        int
	modelSwitchBody          string
	modelSwitchRequests      []webFakeOpenCodeModelSwitchRequest
	readRequests             []webFakeOpenCodeReadRequest
	contextUsageStatus       int
	contextUsageBody         string
	contextUsageRequests     []webFakeOpenCodeReadRequest
	waitStatus               int
	waitRequests             []webFakeOpenCodeReadRequest
	diffStatus               int
	diffBody                 string
	diffRequests             []webFakeOpenCodeReadRequest
	revertStageStatus        int
	revertStageBody          string
	revertStageLocationFail  int
	revertClearStatus        int
	revertClearBody          string
	revertCommitStatus       int
	revertCommitBody         string
	revertRequests           []webFakeOpenCodeRevertRequest
	revertFilesByMessage     map[string][]map[string]any
	moveRequests             []webFakeOpenCodeMoveRequest
	requests                 int
}

func newWebFakeOpenCode(t *testing.T) *webFakeOpenCode {
	t.Helper()
	f := &webFakeOpenCode{
		password:                 "web-secret",
		formItems:                map[string][]string{},
		formsByDir:               map[string][]map[string]any{},
		permissionItems:          map[string][]string{},
		permissionsByDir:         map[string][]map[string]any{},
		messagePages:             map[string]map[string]string{},
		messages:                 map[string]map[string]string{},
		inboxBodies:              map[string]string{},
		commandsByDir:            map[string][]map[string]any{},
		models:                   []map[string]any{},
		providers:                []map[string]any{},
		interruptStatusBySession: map[string]int{},
		interruptedBySession:     map[string]bool{},
		revertFilesByMessage:     map[string][]map[string]any{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(f.server.Close)
	return f
}

func (f *webFakeOpenCode) serveHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests++
	username, password, ok := r.BasicAuth()
	if !ok || username != "opencode" || password != f.password {
		f.mu.Unlock()
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodPost && r.URL.Path == "/api/session" {
		var payload struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		createStatus := f.createStatus
		createBody := f.createBody
		f.mu.Unlock()
		if createStatus != 0 && createStatus != http.StatusOK {
			w.WriteHeader(createStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if createBody != "" {
			_, _ = w.Write([]byte(createBody))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": payload.ID}})
		return
	}
	if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/session/") &&
		!strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/") {
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	modelSwitchParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
	if r.Method == http.MethodPost && len(modelSwitchParts) == 2 && modelSwitchParts[1] == "model" {
		var switchBody []byte
		if r.Body != nil {
			switchBody, _ = io.ReadAll(r.Body)
		}
		modelSwitchStatus := f.modelSwitchStatus
		modelSwitchBody := f.modelSwitchBody
		f.modelSwitchRequests = append(f.modelSwitchRequests, webFakeOpenCodeModelSwitchRequest{
			SessionId: modelSwitchParts[0],
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
			Body:      switchBody,
		})
		f.mu.Unlock()
		if modelSwitchStatus == 0 {
			modelSwitchStatus = http.StatusNoContent
		}
		if modelSwitchBody != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(modelSwitchStatus)
		if modelSwitchBody != "" {
			_, _ = w.Write([]byte(modelSwitchBody))
		}
		return
	}
	moveParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
	if r.Method == http.MethodPost && len(moveParts) == 2 && moveParts[1] == "move" {
		var moveBody []byte
		if r.Body != nil {
			moveBody, _ = io.ReadAll(r.Body)
		}
		f.moveRequests = append(f.moveRequests, webFakeOpenCodeMoveRequest{
			Method:    r.Method,
			SessionId: moveParts[0],
			Path:      r.URL.Path,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
			Body:      moveBody,
		})
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	revertParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
	revertAction := ""
	revertSessionId := ""
	if len(revertParts) == 2 && revertParts[1] == "revert" && r.Method == http.MethodDelete {
		revertSessionId = revertParts[0]
		revertAction = "clear"
	} else if len(revertParts) == 3 && revertParts[1] == "revert" &&
		(revertParts[2] == "stage" || revertParts[2] == "commit") &&
		r.Method == http.MethodPost {
		revertSessionId = revertParts[0]
		revertAction = revertParts[2]
	}
	var revertBody []byte
	var revertStatus int
	var revertResponseBody string
	if revertAction != "" {
		if r.Body != nil {
			revertBody, _ = io.ReadAll(r.Body)
		}
		switch revertAction {
		case "stage":
			revertStatus = f.revertStageStatus
			revertResponseBody = f.revertStageBody
			if revertStatus == 0 && revertResponseBody == "" && f.revertStageLocationFail > 0 {
				f.revertStageLocationFail--
				revertStatus = http.StatusNotFound
				revertResponseBody = `{"_tag":"LocationNotFoundError","location":{"directory":"/gone"},"message":"Location not found: /gone"}`
			}
		case "clear":
			revertStatus = f.revertClearStatus
			revertResponseBody = f.revertClearBody
		case "commit":
			revertStatus = f.revertCommitStatus
			revertResponseBody = f.revertCommitBody
		}
		f.revertRequests = append(f.revertRequests, webFakeOpenCodeRevertRequest{
			Method:    r.Method,
			SessionId: revertSessionId,
			Action:    revertAction,
			Path:      r.URL.Path,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
			Body:      revertBody,
		})
		if revertAction == "stage" {
			if revertStatus == 0 {
				revertStatus = http.StatusOK
			}
			var payload struct {
				MessageID string `json:"messageID"`
			}
			_ = json.Unmarshal(revertBody, &payload)
			if revertResponseBody == "" {
				data := map[string]any{"messageID": payload.MessageID}
				if files, exists := f.revertFilesByMessage[payload.MessageID]; exists {
					data["files"] = files
				}
				encoded, _ := json.Marshal(map[string]any{"data": data})
				revertResponseBody = string(encoded)
			}
			if revertStatus == http.StatusOK {
				revertState := map[string]any{"messageID": payload.MessageID}
				if files, exists := f.revertFilesByMessage[payload.MessageID]; exists {
					revertState["files"] = files
				}
				found := false
				for i := range f.sessions {
					if f.sessions[i].ID == revertSessionId {
						f.sessions[i].Revert = revertState
						found = true
						break
					}
				}
				if !found {
					f.sessions = append(f.sessions, webFakeOpenCodeSession{ID: revertSessionId, Revert: revertState})
				}
			}
		} else {
			if revertStatus == 0 {
				revertStatus = http.StatusNoContent
			}
			if revertStatus == http.StatusNoContent {
				for i := range f.sessions {
					if f.sessions[i].ID == revertSessionId {
						f.sessions[i].Revert = nil
					}
				}
			}
		}
		f.mu.Unlock()
		if revertResponseBody != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(revertStatus)
		if revertResponseBody != "" {
			_, _ = w.Write([]byte(revertResponseBody))
		}
		return
	}
	dir := r.URL.Query().Get("location[directory]")
	contextUsagePath := r.Method == http.MethodGet &&
		strings.HasPrefix(r.URL.Path, "/api/experimental/session/") &&
		strings.HasSuffix(r.URL.Path, "/context/usage")
	contextUsageStatus := f.contextUsageStatus
	contextUsageBody := f.contextUsageBody
	waitPath := r.Method == http.MethodPost &&
		strings.HasPrefix(r.URL.Path, "/api/experimental/session/") &&
		strings.HasSuffix(r.URL.Path, "/wait")
	waitStatus := f.waitStatus
	if waitPath {
		f.waitRequests = append(f.waitRequests, webFakeOpenCodeReadRequest{
			Method:    r.Method,
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Directory: dir,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
	}
	if contextUsagePath {
		f.contextUsageRequests = append(f.contextUsageRequests, webFakeOpenCodeReadRequest{
			Method:    r.Method,
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Directory: dir,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
	}
	sessions := append([]webFakeOpenCodeSession(nil), f.sessions...)
	sessionsStatus := f.sessionsStatus
	active := append([]string(nil), f.active...)
	activeStatus := f.activeStatus
	formItems := append([]string(nil), f.formItems[dir]...)
	var richForms []map[string]any
	if forms, exists := f.formsByDir[dir]; exists {
		richForms = append([]map[string]any(nil), forms...)
		if richForms == nil {
			richForms = make([]map[string]any, 0)
		}
	}
	permissionItems := append([]string(nil), f.permissionItems[dir]...)
	var richPermissions []map[string]any
	hasRichPermissions := false
	if permissions, exists := f.permissionsByDir[dir]; exists {
		richPermissions = append([]map[string]any(nil), permissions...)
		if richPermissions == nil {
			richPermissions = make([]map[string]any, 0)
		}
		hasRichPermissions = true
	}
	permissionStatus := f.permissionStatus
	permissionBody := f.permissionBody
	permissionReplyPath := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") &&
		strings.Contains(r.URL.Path, "/permission/") && strings.HasSuffix(r.URL.Path, "/reply")
	permissionReplySessionId := ""
	permissionReplyRequestId := ""
	permissionReplyStatus := f.permissionReplyStatus
	if permissionReplyPath {
		permissionParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
		if len(permissionParts) == 4 && permissionParts[1] == "permission" && permissionParts[3] == "reply" {
			permissionReplySessionId = permissionParts[0]
			permissionReplyRequestId = permissionParts[2]
			var body []byte
			if r.Body != nil {
				body, _ = io.ReadAll(r.Body)
			}
			f.permissionReplyRequests = append(f.permissionReplyRequests, webFakeOpenCodePermissionReplyRequest{
				SessionId: permissionReplySessionId,
				RequestId: permissionReplyRequestId,
				Path:      r.URL.Path,
				Username:  username,
				Password:  password,
				AuthOK:    ok,
				Body:      body,
			})
			if permissionReplyStatus == 0 {
				permissionReplyStatus = http.StatusNoContent
			}
			if permissionReplyStatus == http.StatusNoContent {
				for dirKey, list := range f.permissionsByDir {
					filtered := make([]map[string]any, 0, len(list))
					for _, item := range list {
						if id, _ := item["id"].(string); id != permissionReplyRequestId {
							filtered = append(filtered, item)
						}
					}
					f.permissionsByDir[dirKey] = filtered
				}
			}
		}
	}
	messageStatus := f.messageStatus
	messagePath := strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message")
	parts := []string{}
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") {
		parts = strings.Split(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
	}
	singleMessagePath := len(parts) == 3 && parts[1] == "message"
	var singleMessageBody string
	var singleMessageFound bool
	if singleMessagePath {
		f.messageGetRequests = append(f.messageGetRequests, webFakeOpenCodeMessageGetRequest{
			SessionId: parts[0],
			MessageId: parts[2],
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
		if messages := f.messages[parts[0]]; messages != nil {
			singleMessageBody, singleMessageFound = messages[parts[2]]
		}
	}
	diffPath := r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/diff")
	diffStatus := f.diffStatus
	diffBody := f.diffBody
	if diffPath {
		f.diffRequests = append(f.diffRequests, webFakeOpenCodeReadRequest{
			Method:    r.Method,
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Directory: dir,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
	}
	inboxPath := r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/inbox")
	inboxStatus := f.inboxStatus
	inboxBody := `{"data":[]}`
	if inboxPath {
		inboxSessionId := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/inbox")
		if body, ok := f.inboxBodies[inboxSessionId]; ok {
			inboxBody = body
		}
		f.inboxRequests = append(f.inboxRequests, webFakeOpenCodeReadRequest{
			Method:    r.Method,
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Directory: dir,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
	}
	inboxDeletePath := r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/inbox/")
	inboxDeleteStatus := f.inboxDeleteStatus
	if inboxDeletePath {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
		if len(parts) == 3 && parts[1] == "inbox" {
			f.inboxDeleteRequests = append(f.inboxDeleteRequests, webFakeOpenCodeInboxDeleteRequest{
				SessionId: parts[0],
				MessageId: parts[2],
				Path:      r.URL.Path,
				Username:  username,
				Password:  password,
				AuthOK:    ok,
			})
		}
	}
	interruptPath := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/interrupt")
	interruptSessionId := ""
	if interruptPath {
		interruptSessionId = strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/interrupt")
		f.interruptRequests = append(f.interruptRequests, webFakeOpenCodeInterruptRequest{
			SessionId: interruptSessionId,
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Resume:    r.URL.Query().Get("resume"),
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
	}
	interruptStatus := f.interruptStatus
	if status := f.interruptStatusBySession[interruptSessionId]; status != 0 {
		interruptStatus = status
	}
	interruptBody := f.interruptBody
	interrupted := true
	if value, exists := f.interruptedBySession[interruptSessionId]; exists {
		interrupted = value
	}
	promptPath := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/prompt")
	commandPath := r.Method == http.MethodGet && r.URL.Path == "/api/command"
	modelsPath := r.Method == http.MethodGet && r.URL.Path == "/api/model"
	providerPath := r.Method == http.MethodGet && r.URL.Path == "/api/provider"
	sessionGetPath := r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") &&
		!strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/")
	commandStatus := f.commandStatus
	commandBody := f.commandBody
	modelsStatus := f.modelsStatus
	modelsBody := f.modelsBody
	modelItems := append([]map[string]any(nil), f.models...)
	if modelItems == nil {
		modelItems = []map[string]any{}
	}
	providerStatus := f.providerStatus
	providerBody := f.providerBody
	providerItems := append([]map[string]any(nil), f.providers...)
	if providerItems == nil {
		providerItems = []map[string]any{}
	}
	commandRequestPath := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/command")
	if commandRequestPath {
		var commandReqBody []byte
		if r.Body != nil {
			commandReqBody, _ = io.ReadAll(r.Body)
		}
		f.commandRequests = append(f.commandRequests, webFakeOpenCodePromptRequest{
			SessionId: strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/command"),
			Username:  username,
			Password:  password,
			AuthOK:    ok,
			Body:      commandReqBody,
		})
	}
	sessionGetStatus := f.sessionGetStatus
	sessionBody := f.sessionBody
	var commandItems []map[string]any
	if commandPath {
		commandItems = append([]map[string]any(nil), f.commandsByDir[dir]...)
		if commandItems == nil {
			commandItems = make([]map[string]any, 0)
		}
		f.readRequests = append(f.readRequests, webFakeOpenCodeReadRequest{
			Method:    r.Method,
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Directory: dir,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
	}
	if sessionGetPath || modelsPath || providerPath {
		f.readRequests = append(f.readRequests, webFakeOpenCodeReadRequest{
			Method:    r.Method,
			Path:      r.URL.Path,
			RawQuery:  r.URL.RawQuery,
			Directory: dir,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
	}
	formReplyPath := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") &&
		strings.Contains(r.URL.Path, "/form/") && strings.HasSuffix(r.URL.Path, "/reply")
	formCancelPath := r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/session/") &&
		strings.Contains(r.URL.Path, "/form/")
	formReplyStatus := f.formReplyStatus
	formCancelStatus := f.formCancelStatus
	if formReplyPath || formCancelPath {
		trimmed := strings.TrimPrefix(r.URL.Path, "/api/session/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 3 && parts[1] == "form" {
			var body []byte
			if r.Body != nil {
				body, _ = io.ReadAll(r.Body)
			}
			f.formRequests = append(f.formRequests, webFakeOpenCodeFormRequest{
				Method:    r.Method,
				SessionId: parts[0],
				FormId:    parts[2],
				Username:  username,
				Password:  password,
				AuthOK:    ok,
				Body:      body,
			})
		}
	}
	var messagePage string
	var messageSessionId string
	if messagePath {
		messageSessionId = strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/message")
		f.messageRequests = append(f.messageRequests, webFakeOpenCodeMessageRequest{
			SessionId: messageSessionId,
			Cursor:    r.URL.Query().Get("cursor"),
			Username:  username,
			Password:  password,
			AuthOK:    ok,
		})
		if pages := f.messagePages[messageSessionId]; pages != nil {
			messagePage = pages[r.URL.Query().Get("cursor")]
		}
	}
	promptStatus := f.promptStatus
	promptBody := f.promptBody
	promptGate := f.promptGate
	compactPath := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/compact")
	compactStatus := f.compactStatus
	compactBody := f.compactBody
	if compactPath {
		sessionId := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/compact")
		var body []byte
		if r.Body != nil {
			body, _ = io.ReadAll(r.Body)
		}
		f.compactRequests = append(f.compactRequests, webFakeOpenCodeCompactRequest{
			SessionId:  sessionId,
			Username:   username,
			Password:   password,
			AuthOK:     ok,
			Body:       body,
			ReceivedAt: time.Now().UnixMilli(),
		})
	}
	if promptPath {
		sessionId := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/prompt")
		var body []byte
		if r.Body != nil {
			body, _ = io.ReadAll(r.Body)
		}
		f.promptRequests = append(f.promptRequests, webFakeOpenCodePromptRequest{
			SessionId: sessionId,
			Username:  username,
			Password:  password,
			AuthOK:    ok,
			Body:      body,
		})
	}
	f.mu.Unlock()

	if waitPath {
		if waitStatus != 0 && waitStatus != http.StatusNoContent {
			w.WriteHeader(waitStatus)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if interruptPath {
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

	if contextUsagePath {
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

	if commandPath {
		if commandStatus != 0 && commandStatus != http.StatusOK {
			w.WriteHeader(commandStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if commandBody != "" {
			_, _ = w.Write([]byte(commandBody))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": commandItems})
		return
	}
	if modelsPath {
		if modelsStatus != 0 && modelsStatus != http.StatusOK {
			w.WriteHeader(modelsStatus)
			if modelsBody != "" {
				_, _ = w.Write([]byte(modelsBody))
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if modelsBody != "" {
			_, _ = w.Write([]byte(modelsBody))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": modelItems})
		return
	}
	if providerPath {
		if providerStatus != 0 && providerStatus != http.StatusOK {
			w.WriteHeader(providerStatus)
			if providerBody != "" {
				_, _ = w.Write([]byte(providerBody))
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if providerBody != "" {
			_, _ = w.Write([]byte(providerBody))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": providerItems})
		return
	}
	if sessionGetPath {
		if sessionGetStatus != 0 && sessionGetStatus != http.StatusOK {
			if sessionBody != "" {
				w.Header().Set("Content-Type", "application/json")
			}
			w.WriteHeader(sessionGetStatus)
			if sessionBody != "" {
				_, _ = w.Write([]byte(sessionBody))
			}
			return
		}
		if sessionBody != "" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(sessionBody))
			return
		}
	}

	if promptPath {
		if promptGate != nil {
			<-promptGate
		}
		if promptStatus != 0 && promptStatus != http.StatusOK {
			w.WriteHeader(promptStatus)
			return
		}
		if promptBody == "" {
			promptBody = `{"data":{"id":"msg_web_admitted","sessionID":"` + strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/prompt") + `","type":"user"}}`
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(promptBody))
		return
	}

	if inboxPath {
		if inboxStatus != 0 && inboxStatus != http.StatusOK {
			w.WriteHeader(inboxStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(inboxBody))
		return
	}

	if inboxDeletePath {
		if inboxDeleteStatus != 0 && inboxDeleteStatus != http.StatusNoContent {
			w.WriteHeader(inboxDeleteStatus)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if singleMessagePath {
		if messageStatus != 0 && messageStatus != http.StatusOK {
			w.WriteHeader(messageStatus)
			return
		}
		if !singleMessageFound {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"_tag":"MessageNotFoundError"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":` + singleMessageBody + `}`))
		return
	}

	if messagePath {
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

	if diffPath {
		if diffStatus != 0 && diffStatus != http.StatusOK {
			w.WriteHeader(diffStatus)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if diffBody == "" {
			diffBody = `{"data":[]}`
		}
		_, _ = w.Write([]byte(diffBody))
		return
	}

	if compactPath {
		if compactStatus != 0 && compactStatus != http.StatusOK {
			w.WriteHeader(compactStatus)
			return
		}
		if compactBody == "" {
			sessionId := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/compact")
			compactBody = `{"data":{"id":"msg_web_compacted","sessionID":"` + sessionId + `","type":"user"}}`
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(compactBody))
		return
	}

	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/command") {
		if commandStatus != 0 && commandStatus != http.StatusNoContent {
			w.WriteHeader(commandStatus)
			if commandBody != "" {
				_, _ = w.Write([]byte(commandBody))
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if permissionReplyPath && permissionReplySessionId != "" {
		w.WriteHeader(permissionReplyStatus)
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
		if hasRichPermissions {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"location": map[string]any{"directory": dir},
				"data":     richPermissions,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": webPendingPayload(permissionItems)})
		return
	}

	if formReplyPath {
		w.WriteHeader(formReplyStatusOrDefault(formReplyStatus))
		return
	}
	if formCancelPath {
		w.WriteHeader(formReplyStatusOrDefault(formCancelStatus))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/api/info":
		_, _ = w.Write([]byte(`{}`))
	case "/api/agent":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"name": "orchestrator"}}})
	case "/api/model/default":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"providerID": "test-provider", "modelID": "test-model"}})
	case "/api/session":
		if sessionsStatus != 0 && sessionsStatus != http.StatusOK {
			w.WriteHeader(sessionsStatus)
			return
		}
		data := make([]map[string]any, 0, len(sessions))
		for _, s := range sessions {
			item := map[string]any{
				"id":       s.ID,
				"outcome":  s.Outcome,
				"location": map[string]any{"directory": s.Directory},
				"time":     map[string]any{"updated": s.Updated},
			}
			if s.Model != nil {
				item["model"] = s.Model
			}
			if s.Title != "" {
				item["title"] = s.Title
			}
			if s.HasParent {
				item["parentID"] = s.ParentID
			}
			if s.Revert != nil {
				item["revert"] = s.Revert
			}
			data = append(data, item)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	case "/api/session/active":
		if activeStatus != 0 && activeStatus != http.StatusOK {
			w.WriteHeader(activeStatus)
			return
		}
		data := make(map[string]any, len(active))
		for _, id := range active {
			data[id] = true
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	case "/api/form":
		if richForms != nil {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"location": map[string]any{"directory": dir},
				"data":     richForms,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": webPendingPayload(formItems)})
	case "/api/permission/request":
		if hasRichPermissions {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"location": map[string]any{"directory": dir},
				"data":     richPermissions,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": webPendingPayload(permissionItems)})
	default:
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/session/") && !strings.Contains(strings.TrimPrefix(r.URL.Path, "/api/session/"), "/") {
			id := strings.TrimPrefix(r.URL.Path, "/api/session/")
			for _, s := range sessions {
				if s.ID != id {
					continue
				}
				item := map[string]any{
					"id":       s.ID,
					"outcome":  s.Outcome,
					"location": map[string]any{"directory": s.Directory},
				}
				if s.Model != nil {
					item["model"] = s.Model
				}
				if s.HasParent {
					item["parentID"] = s.ParentID
				}
				if s.Revert != nil {
					item["revert"] = s.Revert
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": item})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
				"id":       id,
				"outcome":  "",
				"location": map[string]any{"directory": ""},
			}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}
}

func formReplyStatusOrDefault(status int) int {
	if status == 0 {
		return http.StatusNoContent
	}
	return status
}

func webPendingPayload(ids []string) []map[string]any {
	items := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		items = append(items, map[string]any{"sessionID": id})
	}
	return items
}

func (f *webFakeOpenCode) set(fn func(*webFakeOpenCode)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func installWebServiceFile(t *testing.T, oc *webFakeOpenCode) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".local", "state", "opencode", "service.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir service dir: %v", err)
	}
	payload, err := json.Marshal(map[string]any{"url": oc.server.URL, "password": oc.password, "pid": 4321})
	if err != nil {
		t.Fatalf("marshal service file: %v", err)
	}
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatalf("write service file: %v", err)
	}
}

func spawnOneForSession(t *testing.T, engine *gin.Engine, launcher *fakeLauncher, windowId string) (ticket.Entry, string) {
	t.Helper()
	launcher.windowId = windowId
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	resp := spawnResult(t, engine, tk.RecordId)
	if resp.Error {
		t.Fatalf("spawn %s: %+v", windowId, resp)
	}
	return tk, resp.Data.SessionId
}

func TestAgentSummaryEndpointReturnsZerosWhenNothingAttached(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)

	resp := decodeResp[spawn.AgentSummary](t, serve(t, engine, http.MethodGet, "/ticket/agent-summary", ""))
	if resp.Error {
		t.Fatalf("GET /ticket/agent-summary: %+v", resp)
	}
	if resp.Data.Attached != 0 {
		t.Fatalf("attached = %d, want 0", resp.Data.Attached)
	}
	want := []spawn.AgentSummaryState{
		{Value: "waiting", Label: "Waiting", Count: 0},
		{Value: "working", Label: "Working", Count: 0},
		{Value: "idle", Label: "Idle", Count: 0},
		{Value: "error", Label: "Error", Count: 0},
	}
	if !reflect.DeepEqual(resp.Data.States, want) {
		t.Fatalf("states = %+v, want %+v", resp.Data.States, want)
	}
}

func TestAttachmentResponsesCarrySessionStatusFieldsAdditively(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/web-dir"}}
		f.formItems["/web-dir"] = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	rawList := serve(t, engine, http.MethodGet, "/ticket/list", "")
	for _, want := range []string{`"sessionStatus":"waiting"`, `"sessionStatusLabel":"Waiting"`} {
		if !strings.Contains(rawList.Body.String(), want) {
			t.Fatalf("list body = %s, want %s", rawList.Body.String(), want)
		}
	}
	list := decodeResp[ListTicketRes](t, rawList)
	if list.Error {
		t.Fatalf("list: %+v", list)
	}
	var got *ticket.AgentAttachment
	for _, entry := range list.Data.Tickets {
		if entry.RecordId == tk.RecordId {
			got = entry.AgentAttachment
		}
	}
	if got == nil {
		t.Fatal("list agentAttachment = nil")
	}
	if got.Agent != "opencode" || got.TmuxSession != "dev" || got.TmuxWindow != "ticketbox-t" || !got.Running ||
		got.SessionStatus != "waiting" || got.SessionStatusLabel != "Waiting" {
		t.Fatalf("list attachment = %+v, want existing fields plus waiting status", got)
	}
	rawAttachment := serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, "")
	attachmentResp := decodeResp[ticketAttachmentData](t, rawAttachment)
	if attachmentResp.Error || attachmentResp.Data.AgentAttachment == nil {
		t.Fatalf("attachment response = %+v, want attachment", attachmentResp)
	}
	att := attachmentResp.Data.AgentAttachment
	if att.Agent != "opencode" || att.TmuxSession != "dev" || att.TmuxWindow != "ticketbox-t" || !att.Running ||
		att.SessionStatus != "waiting" || att.SessionStatusLabel != "Waiting" {
		t.Fatalf("attachment = %+v, want existing fields plus waiting status", att)
	}

	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t", Dead: true}}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check stopped: %v", err)
	}
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus stopped: %v", err)
	}
	rawStopped := serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, "")
	for _, want := range []string{`"sessionStatus":""`, `"sessionStatusLabel":""`} {
		if !strings.Contains(rawStopped.Body.String(), want) {
			t.Fatalf("stopped attachment body = %s, want %s", rawStopped.Body.String(), want)
		}
	}
	stopped := decodeResp[ticketAttachmentData](t, rawStopped)
	att = stopped.Data.AgentAttachment
	if att == nil || att.Running || att.SessionStatus != "" || att.SessionStatusLabel != "" ||
		att.Agent != "opencode" || att.TmuxSession != "dev" || att.TmuxWindow != "ticketbox-t" {
		t.Fatalf("stopped attachment = %+v, want existing fields with running false and empty status", att)
	}
}

func TestAgentSummaryEndpointCountsRunningLinkedClearedChatAndKeepsTicketAttachmentCleared(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	launcher.processes = []spawn.AgentProcess{{
		Pid: 900, Ppid: 1, Tty: "ttys101",
		Args: "/fake/bin/opencode --session " + sessionId + " --prompt work",
	}}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("followed: %+v", resp)
	}
	if resp := postStatus(t, engine, tk.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("done: %+v", resp)
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-linked"}}
		f.active = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	summary := decodeResp[spawn.AgentSummary](t, serve(t, engine, http.MethodGet, "/ticket/agent-summary", ""))
	if summary.Error {
		t.Fatalf("GET /ticket/agent-summary: %+v", summary)
	}
	if summary.Data.Attached != 1 {
		t.Fatalf("attached = %d, want 1 for running linked cleared chat", summary.Data.Attached)
	}
	wantStates := []spawn.AgentSummaryState{
		{Value: "waiting", Label: "Waiting", Count: 0},
		{Value: "working", Label: "Working", Count: 1},
		{Value: "idle", Label: "Idle", Count: 0},
		{Value: "error", Label: "Error", Count: 0},
	}
	if !reflect.DeepEqual(summary.Data.States, wantStates) {
		t.Fatalf("states = %+v, want %+v", summary.Data.States, wantStates)
	}

	entry := findListEntryWeb(t, engine, "/ticket/list", tk.RecordId)
	if entry.AgentAttachment != nil {
		t.Fatalf("ticket list entry = %+v, want cleared agent attachment", entry)
	}
	attachment := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, ""))
	if attachment.Error || attachment.Data.AgentAttachment != nil {
		t.Fatalf("ticket attachment = %+v, want nil", attachment)
	}
}

func TestAgentSummaryEndpointCountsWholeBoxDistinctRunningKnownAgents(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}

	firstBatch := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	secondBatch := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	launcher.windowId = "@1"
	batchResp := spawnIdsBody(t, engine, []string{firstBatch.RecordId, secondBatch.RecordId}, "opencode")
	if batchResp.Error {
		t.Fatalf("spawn batch: %+v", batchResp)
	}
	batchSession := batchResp.Data.SessionId
	_, waitSession := spawnOneForSession(t, engine, launcher, "@2")
	_, errSession := spawnOneForSession(t, engine, launcher, "@3")
	_, offSession := spawnOneForSession(t, engine, launcher, "@4")
	spawnOneForSession(t, engine, launcher, "@5")

	remarkIdle := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, remarkIdle.RecordId, ticket.StatusFollowed, "session=ses_web_idle"); resp.Error {
		t.Fatalf("remark idle: %+v", resp)
	}
	remarkDup := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, remarkDup.RecordId, ticket.StatusFollowed, "session="+batchSession); resp.Error {
		t.Fatalf("remark duplicate: %+v", resp)
	}
	deletedTk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, deletedTk.RecordId, ticket.StatusFollowed, "session=ses_web_deleted"); resp.Error {
		t.Fatalf("remark deleted: %+v", resp)
	}
	if resp := postID(t, engine, "/ticket/delete", deletedTk.RecordId); resp.Error {
		t.Fatalf("delete remark ticket: %+v", resp)
	}

	launcher.agentWindows = []spawn.AgentWindow{
		{Session: "dev", WindowId: "@1", WindowName: "win"},
		{Session: "dev", WindowId: "@2", WindowName: "win"},
		{Session: "dev", WindowId: "@3", WindowName: "win"},
		{Session: "dev", WindowId: "@5", WindowName: "win"},
	}
	launcher.processes = []spawn.AgentProcess{
		{Pid: 701, Ppid: 1, Tty: "ttys001", Args: "opencode --session " + batchSession},
		{Pid: 702, Ppid: 1, Tty: "ttys002", Args: "opencode --session ses_web_idle"},
		{Pid: 703, Ppid: 1, Tty: "ttys003", Args: "opencode --session ses_web_deleted"},
	}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: batchSession, Directory: "/dir-batch"},
			{ID: waitSession, Directory: "/dir-wait"},
			{ID: errSession, Outcome: "failed", Directory: "/dir-err"},
			{ID: offSession, Directory: "/dir-off"},
			{ID: "ses_web_idle", Directory: "/dir-idle"},
			{ID: "ses_web_deleted", Directory: "/dir-deleted"},
		}
		f.active = []string{batchSession, offSession, "ses_web_deleted"}
		f.formItems["/dir-wait"] = []string{waitSession}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("CheckSessionStatus: %v", err)
	}

	resp := decodeResp[spawn.AgentSummary](t, serve(t, engine, http.MethodGet, "/ticket/agent-summary", ""))
	if resp.Error {
		t.Fatalf("GET /ticket/agent-summary: %+v", resp)
	}
	if resp.Data.Attached != 4 {
		t.Fatalf("attached = %d, want 4", resp.Data.Attached)
	}
	want := []spawn.AgentSummaryState{
		{Value: "waiting", Label: "Waiting", Count: 1},
		{Value: "working", Label: "Working", Count: 1},
		{Value: "idle", Label: "Idle", Count: 1},
		{Value: "error", Label: "Error", Count: 1},
	}
	if !reflect.DeepEqual(resp.Data.States, want) {
		t.Fatalf("states = %+v, want %+v", resp.Data.States, want)
	}
}

func TestTicketEventsEmitsAgentAttachmentsChangedOnSessionStatusChange(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	createSpawnHomeOption(t, engine, "ticketbox", t.TempDir(), "")
	launcher.sessions = []spawn.Session{{Name: "dev", Activity: 1}}
	launcher.agentWindows = []spawn.AgentWindow{{Session: "dev", WindowId: "@7", WindowName: "ticketbox-t"}}
	tk, sessionId := spawnOneForSession(t, engine, launcher, "@7")
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Directory: "/dir-event"}}
		f.active = []string{sessionId}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("working CheckSessionStatus: %v", err)
	}
	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)

	oc.set(func(f *webFakeOpenCode) {
		f.active = nil
		f.sessions = []webFakeOpenCodeSession{{ID: sessionId, Outcome: "failed", Directory: "/dir-event"}}
	})
	if err := spawnChecker.CheckSessionStatus(miso.EmptyRail(), testDB); err != nil {
		t.Fatalf("error CheckSessionStatus: %v", err)
	}
	expectAgentAttachmentsChanged(t, sub, []string{tk.RecordId})
}
