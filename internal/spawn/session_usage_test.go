// Seam: Spawn Agent Chat entry boundary — sessionUsage totals derived from the shared OpenCode
// message history walk against the httptest fake OpenCode service.
package spawn

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func agentChatEntrySessionUsageJSON(t *testing.T, entry ticket.AgentChatEntry) string {
	t.Helper()
	var payload struct {
		SessionUsage json.RawMessage `json:"sessionUsage"`
	}
	if err := json.Unmarshal([]byte(agentChatEntryJSON(t, entry)), &payload); err != nil {
		t.Fatalf("unmarshal entry JSON: %v", err)
	}
	return string(payload.SessionUsage)
}

func TestGetAgentChatEntrySessionUsageAggregatesCompletedAssistantMessagesAcrossPages(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_session_usage", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_user","type":"user","time":{"created":9000}},
				{"id":"msg_stream","type":"assistant","time":{"created":8000},"model":{"id":"stream"},"tokens":{"input":999,"output":999}},
				{"id":"msg_new","type":"assistant","time":{"created":1000,"completed":4000},"model":{"id":"model-a"},"tokens":{"input":100,"output":20,"reasoning":5,"cache":{"read":50,"write":2}}}
			],"cursor":{"next":"older"}}`,
			"older": `{"data":[
				{"id":"msg_old","type":"assistant","time":{"created":1000,"completed":3000},"model":{"id":"model-b"},"tokens":{"input":200,"output":10,"reasoning":4,"cache":{"read":100,"write":1}}}
			],"cursor":{"next":""}}`,
		}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_session_usage")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	raw := agentChatEntryJSON(t, entry)
	wantUsage := `"sessionUsage":{"responses":2,"outputTokens":39,"inputTokens":300,"cacheReadTokens":150,"cacheWriteTokens":3,"durationMs":5000}`
	if !strings.Contains(raw, wantUsage) {
		t.Fatalf("entry JSON = %s, want %s", raw, wantUsage)
	}
	wantLast := `"lastResponse":{"modelId":"model-a","durationMs":3000,"outputTokens":39}`
	if !strings.Contains(raw, wantLast) {
		t.Fatalf("entry JSON = %s, want %s", raw, wantLast)
	}
	if entry.SessionUsageError {
		t.Fatal("sessionUsageError = true, want false")
	}
	requests := lastResponseMessageRequests(oc)
	if len(requests) != 2 || requests[0].Query != "" || requests[1].Query != "cursor=older" {
		t.Fatalf("message requests = %+v, want root and cursor=older pages", requests)
	}
}

func TestGetAgentChatEntrySessionUsageHandlesMissingAndZeroFields(t *testing.T) {
	cases := []struct {
		name string
		page string
		want string
	}{
		{
			name: "no completed assistant messages",
			page: `{"data":[{"type":"user","time":{"created":100}},{"type":"assistant","time":{"created":100},"model":{"id":"m"},"tokens":{"output":10}}],"cursor":{"next":""}}`,
			want: ``,
		},
		{
			name: "completed assistant without tokens",
			page: `{"data":[{"type":"assistant","time":{"created":1000,"completed":4000},"model":{"id":"m"}}],"cursor":{"next":""}}`,
			want: `{"durationMs":3000}`,
		},
		{
			name: "zero token fields still count as a response with usage",
			page: `{"data":[{"type":"assistant","time":{"created":1000,"completed":4000},"tokens":{"input":0,"output":0,"reasoning":0,"cache":{"read":0,"write":0}}}],"cursor":{"next":""}}`,
			want: `{"responses":1,"durationMs":3000}`,
		},
		{
			name: "negative token fields ignored",
			page: `{"data":[{"type":"assistant","time":{"created":1000,"completed":4000},"tokens":{"input":-5,"output":-2,"reasoning":3,"cache":{"read":-1,"write":2}}}],"cursor":{"next":""}}`,
			want: `{"responses":1,"outputTokens":3,"cacheWriteTokens":2,"durationMs":3000}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_session_usage_fields", time.Date(2026, 12, 29, 9, 1, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) { f.messagePages = map[string]string{"": c.page} })
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_session_usage_fields")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if got := agentChatEntrySessionUsageJSON(t, entry); got != c.want {
				t.Fatalf("sessionUsage = %s, want %s", got, c.want)
			}
			if entry.SessionUsageError {
				t.Fatal("sessionUsageError = true, want false")
			}
		})
	}
}

func TestGetAgentChatEntrySessionUsageClassifiesMessageFetchFailures(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		body      string
		wantError bool
	}{
		{name: "transient 5xx", status: http.StatusInternalServerError, wantError: true},
		{name: "transient 429", status: http.StatusTooManyRequests, wantError: true},
		{name: "transient auth failure", status: http.StatusUnauthorized, wantError: true},
		{name: "definitive 404", status: http.StatusNotFound},
		{name: "definitive 501", status: http.StatusNotImplemented},
		{name: "malformed json", body: `{not json`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_session_usage_err", time.Date(2026, 12, 29, 9, 2, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
				f.messageStatus = c.status
				f.messageBody = c.body
			})
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_session_usage_err")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if entry.ContextUsage == nil || entry.ContextUsageError {
				t.Fatalf("contextUsage = %+v error=%v, want preserved usage without error", entry.ContextUsage, entry.ContextUsageError)
			}
			if got := agentChatEntrySessionUsageJSON(t, entry); got != "" {
				t.Fatalf("sessionUsage = %s, want absent", got)
			}
			if entry.SessionUsageError != c.wantError {
				t.Fatalf("sessionUsageError = %v, want %v", entry.SessionUsageError, c.wantError)
			}
			raw := agentChatEntryJSON(t, entry)
			if c.wantError != strings.Contains(raw, `"sessionUsageError":true`) {
				t.Fatalf("entry JSON = %s, want sessionUsageError=%v", raw, c.wantError)
			}
		})
	}
}

func TestGetAgentChatEntrySessionUsageStopsOnCursorCycle(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_session_usage_cycle", time.Date(2026, 12, 29, 9, 3, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"":     `{"data":[{"id":"msg_1","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}],"cursor":{"next":"loop"}}`,
			"loop": `{"data":[{"id":"msg_2","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}],"cursor":{"next":"loop"}}`,
		}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_session_usage_cycle")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if got := agentChatEntrySessionUsageJSON(t, entry); got != "" {
		t.Fatalf("sessionUsage = %s, want absent on cursor cycle", got)
	}
	if entry.SessionUsageError {
		t.Fatal("sessionUsageError = true, want false on cursor cycle")
	}
	if requests := lastResponseMessageRequests(oc); len(requests) != 2 {
		t.Fatalf("message requests = %+v, want two pages before cycle stops", requests)
	}
}

func TestListAgentChatsDoesNotFetchSessionUsage(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_session_usage_list", time.Date(2026, 12, 29, 9, 4, 0, 0, time.UTC))
	list, err := ListAgentChatsPaged(rail, db, checker, AgentChatListParam{Page: 1, Size: 10})
	if err != nil {
		t.Fatalf("ListAgentChatsPaged: %v", err)
	}
	if len(list.Chats) != 1 {
		t.Fatalf("list chats = %+v, want one entry", list.Chats)
	}
	if list.Chats[0].SessionUsage != nil || list.Chats[0].SessionUsageError {
		t.Fatalf("list entry session usage = %+v error=%v, want absent", list.Chats[0].SessionUsage, list.Chats[0].SessionUsageError)
	}
	for _, path := range oc.requestPaths() {
		if strings.HasSuffix(path, "/message") {
			t.Fatalf("list request paths = %v, must not fetch session messages", oc.requestPaths())
		}
	}
}
