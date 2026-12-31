// Seam: Spawn domain service — Worker launch OpenCode session create, prompt and delete helpers
// through the OpenCode HTTP API against a fake service discovered through HOME's service.json.
package spawn

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func TestAgentSessionHelpersCreatePromptAndDeleteThroughOpenCodeHTTP(t *testing.T) {
	oc := newFakeNewChatOpenCode(t)
	installNewChatOpenCode(t, oc)
	rail := miso.EmptyRail()
	const sessionId = "ses_agent_launch"
	workDir := t.TempDir()

	if err := CreateAgentSession(rail, sessionId, workDir); err != nil {
		t.Fatalf("CreateAgentSession: %v", err)
	}
	if err := PromptAgentSession(rail, sessionId, "exact worker prompt"); err != nil {
		t.Fatalf("PromptAgentSession: %v", err)
	}
	DeleteAgentSession(rail, sessionId)

	requests, events := oc.snapshot()
	if !slices.Equal(events, []string{"create", "prompt", "delete"}) {
		t.Fatalf("events = %q, want create then prompt then delete", events)
	}
	posts := requestsByMethod(requests, http.MethodPost)
	deletes := requestsByMethod(requests, http.MethodDelete)
	if len(posts) != 2 || len(deletes) != 1 {
		t.Fatalf("requests = %+v, want create, prompt and delete", requests)
	}
	create := posts[0]
	if create.Path != "/api/session" || !create.AuthOK || create.Username != "opencode" || create.Password != oc.password {
		t.Fatalf("create request = %+v, want authenticated POST /api/session", create)
	}
	var createPayload struct {
		ID       string `json:"id"`
		Location struct {
			Directory string `json:"directory"`
		} `json:"location"`
	}
	if err := json.Unmarshal([]byte(create.Body), &createPayload); err != nil {
		t.Fatalf("decode create body %q: %v", create.Body, err)
	}
	if createPayload.ID != sessionId || createPayload.Location.Directory != workDir {
		t.Fatalf("create payload = %+v, want id %q directory %q", createPayload, sessionId, workDir)
	}
	prompt := posts[1]
	if prompt.Path != "/api/session/"+sessionId+"/prompt" || !prompt.AuthOK || prompt.Password != oc.password {
		t.Fatalf("prompt request = %+v, want authenticated POST prompt for %s", prompt, sessionId)
	}
	var promptPayload struct {
		Text     string `json:"text"`
		Delivery string `json:"delivery"`
		Resume   bool   `json:"resume"`
	}
	if err := json.Unmarshal([]byte(prompt.Body), &promptPayload); err != nil {
		t.Fatalf("decode prompt body %q: %v", prompt.Body, err)
	}
	if promptPayload.Text != "exact worker prompt" || promptPayload.Delivery != "steer" || !promptPayload.Resume {
		t.Fatalf("prompt payload = %+v, want exact text with steer and resume", promptPayload)
	}
	if deletes[0].Path != "/api/session/"+sessionId || !deletes[0].AuthOK || deletes[0].Password != oc.password {
		t.Fatalf("delete request = %+v, want authenticated DELETE for %s", deletes[0], sessionId)
	}
}

func TestAgentSessionHelpersReportOpenCodeErrors(t *testing.T) {
	rail := miso.EmptyRail()
	t.Run("service unavailable", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		if code := spawnErrorCode(CreateAgentSession(rail, "ses_missing", t.TempDir())); code != ErrCodeAgentServiceUnavailable {
			t.Fatalf("CreateAgentSession error code = %q, want %q", code, ErrCodeAgentServiceUnavailable)
		}
		if code := spawnErrorCode(PromptAgentSession(rail, "ses_missing", "text")); code != ErrCodeAgentServiceUnavailable {
			t.Fatalf("PromptAgentSession error code = %q, want %q", code, ErrCodeAgentServiceUnavailable)
		}
	})
	t.Run("create failure", func(t *testing.T) {
		oc := newFakeNewChatOpenCode(t)
		installNewChatOpenCode(t, oc)
		oc.set(func(f *fakeNewChatOpenCode) { f.createStatus = http.StatusInternalServerError })
		if code := spawnErrorCode(CreateAgentSession(rail, "ses_fail", t.TempDir())); code != ErrCodeFailed {
			t.Fatalf("CreateAgentSession error code = %q, want %q", code, ErrCodeFailed)
		}
	})
	t.Run("prompt failure", func(t *testing.T) {
		oc := newFakeNewChatOpenCode(t)
		installNewChatOpenCode(t, oc)
		if err := CreateAgentSession(rail, "ses_prompt_fail", t.TempDir()); err != nil {
			t.Fatalf("CreateAgentSession: %v", err)
		}
		oc.set(func(f *fakeNewChatOpenCode) { f.promptStatus = http.StatusInternalServerError })
		err := PromptAgentSession(rail, "ses_prompt_fail", "text")
		if code := spawnErrorCode(err); code != ErrCodeAgentSendFailed {
			t.Fatalf("PromptAgentSession error code = %q, want %q", code, ErrCodeAgentSendFailed)
		}
		if err == nil || !strings.Contains(err.Error(), "500") {
			t.Fatalf("PromptAgentSession error = %v, want status 500 detail", err)
		}
	})
}
