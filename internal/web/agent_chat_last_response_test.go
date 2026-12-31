// Seam: web HTTP handlers — GET /ticket/agent-chats/entry lastResponse enrichment and
// unchanged GET /ticket/agent-chats paged list through the miso gin router.
package web

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestAgentChatEntryEndpointCarriesLastResponseAndListDoesNotFetchIt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedPagedWebAgentChat(t, "ses_web_last_response", time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC))
	oc.set(func(f *webFakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":243900,"window":{"limit":1000000},"cache":{"last":{"input":100,"cacheRead":0,"cacheWrite":0}}}}`
		f.messagePages["ses_web_last_response"] = map[string]string{
			"": `{"data":[
				{"id":"msg_stream","type":"assistant","time":{"created":95000},"model":{"id":"stream-model"},"tokens":{"output":5}},
				{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":92100},"model":{"id":"deepseek-v4.1-flash-1214","providerID":"deepseek"},"tokens":{"output":15000,"reasoning":268}}
			],"cursor":{"next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_last_response", "")
	resp := decodeResp[getAgentChatEntryData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v", resp)
	}
	wantJSON := `"lastResponse":{"modelId":"deepseek-v4.1-flash-1214","durationMs":91100,"outputTokens":15268}`
	if !strings.Contains(raw.Body.String(), wantJSON) {
		t.Fatalf("entry body = %s, want %s", raw.Body.String(), wantJSON)
	}
	if resp.Data.Chat.LastResponse == nil || resp.Data.Chat.LastResponse.ModelId != "deepseek-v4.1-flash-1214" ||
		resp.Data.Chat.LastResponse.DurationMs != 91100 || resp.Data.Chat.LastResponse.OutputTokens != 15268 {
		t.Fatalf("entry lastResponse = %+v, want model 91100ms 15268 tokens", resp.Data.Chat.LastResponse)
	}
	if strings.Contains(raw.Body.String(), "stream-model") {
		t.Fatalf("entry body = %s, must not use streaming assistant message", raw.Body.String())
	}
	requests := append([]webFakeOpenCodeMessageRequest(nil), oc.messageRequests...)
	if len(requests) != 2 {
		t.Fatalf("message requests = %+v, want skill tail page and last response page", requests)
	}
	for _, req := range requests {
		if req.SessionId != "ses_web_last_response" || req.Cursor != "" || !req.AuthOK {
			t.Fatalf("message request = %+v, want authenticated root message page", req)
		}
	}

	oc.set(func(f *webFakeOpenCode) { f.messageRequests = nil })
	listRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=10", "")
	list := decodeResp[listAgentChatsPagedData](t, listRaw)
	if list.Error || len(list.Data.Chats) != 1 {
		t.Fatalf("GET /ticket/agent-chats: %+v, want one chat", list)
	}
	if list.Data.Chats[0].LastResponse != nil {
		t.Fatalf("list chat lastResponse = %+v, want absent", list.Data.Chats[0].LastResponse)
	}
	if strings.Contains(listRaw.Body.String(), "lastResponse") {
		t.Fatalf("list body = %s, must not include lastResponse", listRaw.Body.String())
	}
	if got := len(oc.messageRequests); got != 0 {
		t.Fatalf("list message requests = %d, want 0", got)
	}
}
