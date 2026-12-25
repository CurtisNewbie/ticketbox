// Seam: web HTTP handlers — GET /ticket/agent-chats/entry context usage enrichment and
// unchanged GET /ticket/agent-chats paged list through the miso gin router.
package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestAgentChatEntryEndpointCarriesContextUsageAndListDoesNotFetchIt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedPagedWebAgentChat(t, "ses_web_usage", time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC))
	oc.set(func(f *webFakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_usage", "")
	resp := decodeResp[getAgentChatEntryData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v", resp)
	}
	chat := resp.Data.Chat
	if chat.ContextUsage == nil || chat.ContextUsage.UsedTokens != 172738 || chat.ContextUsage.LimitTokens != 1000000 {
		t.Fatalf("contextUsage = %+v, want 172738/1000000", chat.ContextUsage)
	}
	if chat.ContextUsageError {
		t.Fatal("contextUsageError = true, want false")
	}
	if !strings.Contains(raw.Body.String(), `"contextUsage":{"usedTokens":172738,"limitTokens":1000000}`) {
		t.Fatalf("entry body = %s, want contextUsage object", raw.Body.String())
	}
	requests := append([]webFakeOpenCodeReadRequest(nil), oc.contextUsageRequests...)
	if len(requests) != 1 {
		t.Fatalf("context usage requests = %+v, want 1", requests)
	}
	if requests[0].Path != "/api/experimental/session/ses_web_usage/context/usage" || !requests[0].AuthOK {
		t.Fatalf("context usage request = %+v, want authenticated experimental usage query", requests[0])
	}
	query, err := url.ParseQuery(requests[0].RawQuery)
	if err != nil {
		t.Fatalf("parse query %q: %v", requests[0].RawQuery, err)
	}
	if query.Get("topItems") != "1" || query.Get("includeText") != "false" || len(query) != 2 {
		t.Fatalf("context usage query = %q, want topItems=1 and includeText=false", requests[0].RawQuery)
	}

	oc.set(func(f *webFakeOpenCode) { f.contextUsageRequests = nil })
	listRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=10", "")
	list := decodeResp[listAgentChatsPagedData](t, listRaw)
	if list.Error || len(list.Data.Chats) != 1 {
		t.Fatalf("GET /ticket/agent-chats: %+v, want one chat", list)
	}
	if list.Data.Chats[0].ContextUsage != nil || list.Data.Chats[0].ContextUsageError {
		t.Fatalf("list chat context usage = %+v error=%v, want absent", list.Data.Chats[0].ContextUsage, list.Data.Chats[0].ContextUsageError)
	}
	if strings.Contains(listRaw.Body.String(), "contextUsage") {
		t.Fatalf("list body = %s, must not include contextUsage fields", listRaw.Body.String())
	}
	if got := len(oc.contextUsageRequests); got != 0 {
		t.Fatalf("list context usage requests = %d, want 0", got)
	}
}

func TestAgentChatEntryEndpointCarriesLatestCacheStatsAndListDoesNotFetchIt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedPagedWebAgentChat(t, "ses_web_cache", time.Date(2026, 12, 23, 9, 2, 0, 0, time.UTC))
	oc.set(func(f *webFakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":60700,"window":{"limit":1000000},"cache":{"session":{"input":1,"cacheRead":1,"cacheWrite":1},"last":{"input":1028,"cacheRead":57344,"cacheWrite":2}}}}`
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_cache", "")
	resp := decodeResp[getAgentChatEntryData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v", resp)
	}
	usage := resp.Data.Chat.ContextUsage
	if usage == nil || usage.UsedTokens != 60700 || usage.LimitTokens != 1000000 {
		t.Fatalf("contextUsage = %+v, want 60700/1000000", usage)
	}
	if usage.InputTokens == nil || *usage.InputTokens != 1028 ||
		usage.CacheReadTokens == nil || *usage.CacheReadTokens != 57344 ||
		usage.CacheWriteTokens == nil || *usage.CacheWriteTokens != 2 {
		t.Fatalf("contextUsage cache = %+v, want input 1028 cacheRead 57344 cacheWrite 2", usage)
	}
	wantJSON := `"contextUsage":{"usedTokens":60700,"limitTokens":1000000,"inputTokens":1028,"cacheReadTokens":57344,"cacheWriteTokens":2}`
	if !strings.Contains(raw.Body.String(), wantJSON) {
		t.Fatalf("entry body = %s, want %s", raw.Body.String(), wantJSON)
	}
	if got := len(oc.contextUsageRequests); got != 1 {
		t.Fatalf("context usage requests = %d, want 1", got)
	}

	oc.set(func(f *webFakeOpenCode) { f.contextUsageRequests = nil })
	listRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats?page=1&size=10", "")
	list := decodeResp[listAgentChatsPagedData](t, listRaw)
	if list.Error || len(list.Data.Chats) != 1 {
		t.Fatalf("GET /ticket/agent-chats: %+v, want one chat", list)
	}
	if list.Data.Chats[0].ContextUsage != nil || list.Data.Chats[0].ContextUsageError {
		t.Fatalf("list chat context usage = %+v error=%v, want absent", list.Data.Chats[0].ContextUsage, list.Data.Chats[0].ContextUsageError)
	}
	listBody := listRaw.Body.String()
	if strings.Contains(listBody, `"contextUsage"`) {
		t.Fatalf("list body = %s, must not include contextUsage fields", listBody)
	}
	for _, field := range []string{"inputTokens", "cacheReadTokens", "cacheWriteTokens"} {
		if strings.Contains(listBody, `"`+field+`"`) {
			t.Fatalf("list body = %s, must not include %s", listBody, field)
		}
	}
	if got := len(oc.contextUsageRequests); got != 0 {
		t.Fatalf("list context usage requests = %d, want 0", got)
	}
}

func TestAgentChatEntryEndpointReportsTransientContextUsageErrorWithoutFailing(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedPagedWebAgentChat(t, "ses_web_usage_err", time.Date(2026, 12, 23, 9, 1, 0, 0, time.UTC))
	oc.set(func(f *webFakeOpenCode) { f.contextUsageStatus = http.StatusServiceUnavailable })

	resp := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_usage_err", ""))
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v, want usage error not entry failure", resp)
	}
	if resp.Data.Chat.SessionId != "ses_web_usage_err" || resp.Data.Chat.ContextUsage != nil || !resp.Data.Chat.ContextUsageError {
		t.Fatalf("entry = %+v, want session with contextUsageError true and no usage", resp.Data.Chat)
	}

	oc.set(func(f *webFakeOpenCode) {
		f.contextUsageStatus = http.StatusNotFound
		f.contextUsageBody = ""
	})
	definitive := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_usage_err", ""))
	if definitive.Error || definitive.Data.Chat.ContextUsage != nil || definitive.Data.Chat.ContextUsageError {
		t.Fatalf("definitive entry = %+v, want no contextUsage and no error", definitive)
	}
	var entry ticket.AgentChatEntry = definitive.Data.Chat
	if entry.SessionId != "ses_web_usage_err" {
		t.Fatalf("definitive entry sessionId = %q, want preserved", entry.SessionId)
	}
}
