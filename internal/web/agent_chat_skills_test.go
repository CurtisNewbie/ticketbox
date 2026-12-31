// Seam: web HTTP handlers — GET /ticket/agent-chats/entry returns persisted loadedSkills after
// best-effort skill catch-up through the miso gin router and fake opencode HTTP server.
package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestAgentChatEntryEndpointReturnsLoadedSkillsArrayAfterCatchUp(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedPagedWebAgentChat(t, "ses_web_skills", time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC))
	seedPagedWebAgentChat(t, "ses_web_skills_empty", time.Date(2026, 12, 31, 9, 1, 0, 0, time.UTC))
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{
			{ID: "ses_web_skills", Directory: "/work"},
			{ID: "ses_web_skills_empty", Directory: "/work"},
		}
		f.messagePages["ses_web_skills"] = map[string]string{
			"": `{"data":[{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"browse:browse"}}}]}],"cursor":{"next":""}}`,
		}
		f.messagePages["ses_web_skills_empty"] = map[string]string{
			"": `{"data":[],"cursor":{"next":""}}`,
		}
	})

	raw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_skills", "")
	resp := decodeResp[getAgentChatEntryData](t, raw)
	if resp.Error {
		t.Fatalf("GET /ticket/agent-chats/entry: %+v", resp)
	}
	if len(resp.Data.Chat.LoadedSkills) != 1 || resp.Data.Chat.LoadedSkills[0] != "browse:browse" {
		t.Fatalf("loadedSkills = %+v, want [browse:browse]", resp.Data.Chat.LoadedSkills)
	}
	if !strings.Contains(raw.Body.String(), `"loadedSkills":["browse:browse"]`) {
		t.Fatalf("entry body = %s, want loadedSkills array", raw.Body.String())
	}

	emptyRaw := serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_skills_empty", "")
	empty := decodeResp[getAgentChatEntryData](t, emptyRaw)
	if empty.Error {
		t.Fatalf("GET empty entry: %+v", empty)
	}
	if empty.Data.Chat.LoadedSkills == nil || len(empty.Data.Chat.LoadedSkills) != 0 {
		t.Fatalf("empty loadedSkills = %#v, want non-nil empty array", empty.Data.Chat.LoadedSkills)
	}
	if !strings.Contains(emptyRaw.Body.String(), `"loadedSkills":[]`) {
		t.Fatalf("empty entry body = %s, want loadedSkills []", emptyRaw.Body.String())
	}
}

func TestAgentChatLoadedSkillsSurvivesRestartAndRemovalDropsState(t *testing.T) {
	prepare(t)
	engine := newRouter()
	withSpawnAgentRig(t, newFakeLauncher(), &fakeTerminal{})
	oc := newWebFakeOpenCode(t)
	installWebServiceFile(t, oc)
	seedPagedWebAgentChat(t, "ses_web_skills_persist", time.Date(2026, 12, 31, 9, 2, 0, 0, time.UTC))
	oc.set(func(f *webFakeOpenCode) {
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_skills_persist", Directory: "/work"}}
		f.messagePages["ses_web_skills_persist"] = map[string]string{
			"": `{"data":[{"id":"msg_skill","time":{"created":2000},"type":"assistant","content":[{"type":"tool","id":"call_1","name":"skill","state":{"status":"completed","input":{"id":"ticketbox"}}}]}],"cursor":{"next":""}}`,
		}
	})

	first := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_skills_persist", ""))
	if first.Error || len(first.Data.Chat.LoadedSkills) != 1 || first.Data.Chat.LoadedSkills[0] != "ticketbox" {
		t.Fatalf("first entry = %+v, want loaded ticketbox", first)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.messageStatus = http.StatusInternalServerError
		f.sessions = nil
	})
	retained := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_skills_persist", ""))
	if retained.Error || len(retained.Data.Chat.LoadedSkills) != 1 || retained.Data.Chat.LoadedSkills[0] != "ticketbox" {
		t.Fatalf("entry after opencode failure = %+v, want retained ticketbox", retained)
	}

	removed := decodeResp[removeAgentChatData](t, serve(t, engine, http.MethodPost, "/ticket/agent-chats/remove", `{"sessionId":"ses_web_skills_persist"}`))
	if removed.Error {
		t.Fatalf("remove Agent Chat: %+v", removed)
	}
	if _, found, err := ticket.FindAgentChatRow(miso.EmptyRail(), testDB, "ses_web_skills_persist"); err != nil || found {
		t.Fatalf("row after removal found=%v err=%v, want deleted", found, err)
	}
	oc.set(func(f *webFakeOpenCode) {
		f.messageStatus = 0
		f.sessions = []webFakeOpenCodeSession{{ID: "ses_web_skills_persist", Directory: "/work"}}
	})
	reattached := decodeResp[getAgentChatEntryData](t, serve(t, engine, http.MethodGet, "/ticket/agent-chats/entry?sessionId=ses_web_skills_persist", ""))
	if !reattached.Error || reattached.ErrorCode != ticket.ErrCodeAgentChatNotFound {
		t.Fatalf("entry after removal = %+v, want %s", reattached, ticket.ErrCodeAgentChatNotFound)
	}
}
