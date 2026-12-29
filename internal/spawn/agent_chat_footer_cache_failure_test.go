// Seam: Spawn Agent Chat entry boundary with the httptest fake OpenCode HTTP server and the
// injectable footer cache clock — cached footer components survive transient OpenCode failures,
// uncached transient failures keep the entry error flags, and definitive failures clear only the
// affected cached component.
package spawn

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func seedFooterFailureCache(t *testing.T, oc *fakeOpenCode, sessionId string) {
	t.Helper()
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}],"cursor":{"next":""}}`,
		}
	})
}

func TestGetAgentChatEntryFooterCacheServesCachedComponentOnTransientFailure(t *testing.T) {
	cases := []struct {
		name            string
		breakContext    bool
		breakMessage    bool
		wantContext     int64
		wantSessionOut  int64
		wantLastModelId string
	}{
		{name: "both transient", breakContext: true, breakMessage: true, wantContext: 100, wantSessionOut: 10, wantLastModelId: "old"},
		{name: "context transient message refreshed", breakContext: true, wantContext: 100, wantSessionOut: 15, wantLastModelId: "new"},
		{name: "message transient context refreshed", breakMessage: true, wantContext: 200, wantSessionOut: 10, wantLastModelId: "old"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_footer_transient", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
			now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
			fixAgentChatFooterClock(t, &now)
			seedFooterFailureCache(t, oc, "ses_footer_transient")
			if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_transient"); err != nil {
				t.Fatalf("prime GetAgentChatEntry: %v", err)
			}
			oc.resetRequests()
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[
						{"id":"msg_new","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"new"},"tokens":{"output":5}},
						{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}
					],"cursor":{"next":""}}`,
				}
				if c.breakContext {
					f.contextUsageStatus = http.StatusServiceUnavailable
				}
				if c.breakMessage {
					f.messageStatus = http.StatusInternalServerError
				}
			})
			now = now.Add(31 * time.Second)
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_transient")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if entry.ContextUsage == nil || entry.ContextUsage.UsedTokens != c.wantContext || entry.ContextUsageError {
				t.Fatalf("contextUsage = %+v error=%v, want %d without error", entry.ContextUsage, entry.ContextUsageError, c.wantContext)
			}
			if entry.LastResponse == nil || entry.LastResponse.ModelId != c.wantLastModelId {
				t.Fatalf("lastResponse = %+v, want model %s", entry.LastResponse, c.wantLastModelId)
			}
			if entry.SessionUsage == nil || entry.SessionUsage.OutputTokens != c.wantSessionOut || entry.SessionUsageError {
				t.Fatalf("sessionUsage = %+v error=%v, want outputTokens %d without error", entry.SessionUsage, entry.SessionUsageError, c.wantSessionOut)
			}
			if requests := footerOpenCodeRequests(oc); len(requests) != 2 {
				t.Fatalf("footer requests = %+v, want context and message refresh attempts", requests)
			}
		})
	}
}

func TestGetAgentChatEntryFooterCacheTransientPresenceAndCycleFallback(t *testing.T) {
	t.Run("cached snapshot without token usage survives transient message failure", func(t *testing.T) {
		rail, db, _, checker, oc := newSessionStatusFixture(t)
		seedPagingAgentChat(t, db, "ses_footer_no_tokens", time.Date(2026, 12, 29, 9, 3, 0, 0, time.UTC))
		now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
		fixAgentChatFooterClock(t, &now)
		oc.set(func(f *fakeOpenCode) {
			f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
			f.messagePages = map[string]string{
				"": `{"data":[{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":3000},"model":{"id":"m"}}],"cursor":{"next":""}}`,
			}
		})
		if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_no_tokens"); err != nil {
			t.Fatalf("prime GetAgentChatEntry: %v", err)
		}
		oc.resetRequests()
		oc.set(func(f *fakeOpenCode) { f.messageStatus = http.StatusInternalServerError })
		now = now.Add(31 * time.Second)
		entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_no_tokens")
		if err != nil {
			t.Fatalf("GetAgentChatEntry: %v", err)
		}
		if entry.LastResponse == nil || entry.LastResponse.ModelId != "m" || entry.LastResponse.DurationMs != 2000 {
			t.Fatalf("lastResponse = %+v, want cached m/2000", entry.LastResponse)
		}
		if entry.SessionUsage == nil || entry.SessionUsage.Responses != 0 || entry.SessionUsage.DurationMs != 2000 || entry.SessionUsageError {
			t.Fatalf("sessionUsage = %+v error=%v, want cached duration-only usage without error", entry.SessionUsage, entry.SessionUsageError)
		}
	})

	t.Run("cached snapshot without stats reports transient session usage error", func(t *testing.T) {
		rail, db, _, checker, oc := newSessionStatusFixture(t)
		seedPagingAgentChat(t, db, "ses_footer_no_stats", time.Date(2026, 12, 29, 9, 4, 0, 0, time.UTC))
		now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
		fixAgentChatFooterClock(t, &now)
		oc.set(func(f *fakeOpenCode) {
			f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
			f.messagePages = map[string]string{
				"": `{"data":[{"id":"msg_user","type":"user","time":{"created":100}}],"cursor":{"next":""}}`,
			}
		})
		if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_no_stats"); err != nil {
			t.Fatalf("prime GetAgentChatEntry: %v", err)
		}
		oc.resetRequests()
		oc.set(func(f *fakeOpenCode) { f.messageStatus = http.StatusInternalServerError })
		now = now.Add(31 * time.Second)
		entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_no_stats")
		if err != nil {
			t.Fatalf("GetAgentChatEntry: %v", err)
		}
		if entry.LastResponse != nil || entry.SessionUsage != nil || !entry.SessionUsageError {
			t.Fatalf("message stats = %+v/%+v error=%v, want absent with sessionUsageError", entry.LastResponse, entry.SessionUsage, entry.SessionUsageError)
		}
	})

	t.Run("cursor cycle without cached stats returns existing cycle result", func(t *testing.T) {
		rail, db, _, checker, oc := newSessionStatusFixture(t)
		seedPagingAgentChat(t, db, "ses_footer_cycle_empty", time.Date(2026, 12, 29, 9, 5, 0, 0, time.UTC))
		now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
		fixAgentChatFooterClock(t, &now)
		oc.set(func(f *fakeOpenCode) {
			f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
			f.messagePages = map[string]string{
				"": `{"data":[{"id":"msg_user","type":"user","time":{"created":100}}],"cursor":{"next":""}}`,
			}
		})
		if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle_empty"); err != nil {
			t.Fatalf("prime GetAgentChatEntry: %v", err)
		}
		oc.resetRequests()
		oc.set(func(f *fakeOpenCode) {
			f.messagePages = map[string]string{
				"":     `{"data":[{"id":"msg_extra","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"extra"},"tokens":{"output":20}}],"cursor":{"next":"loop"}}`,
				"loop": `{"data":[{"id":"msg_more","type":"assistant","time":{"created":2000,"completed":3000},"model":{"id":"more"},"tokens":{"output":30}}],"cursor":{"next":"loop"}}`,
			}
		})
		now = now.Add(31 * time.Second)
		entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle_empty")
		if err != nil {
			t.Fatalf("GetAgentChatEntry: %v", err)
		}
		if entry.LastResponse == nil || entry.LastResponse.ModelId != "extra" || entry.LastResponse.OutputTokens != 20 {
			t.Fatalf("cycle lastResponse = %+v, want existing cycle result extra/20", entry.LastResponse)
		}
		if entry.SessionUsage != nil || entry.SessionUsageError {
			t.Fatalf("cycle sessionUsage = %+v error=%v, want absent without error", entry.SessionUsage, entry.SessionUsageError)
		}
	})
}

func TestGetAgentChatEntryFooterCacheOneCompletedComponentRefreshesFreshness(t *testing.T) {
	cases := []struct {
		name          string
		breakContext  bool
		breakMessage  bool
		wantContext   int64
		wantSession   int64
		wantLastModel string
	}{
		{name: "context transient message succeeds", breakContext: true, wantContext: 100, wantSession: 15, wantLastModel: "new"},
		{name: "message transient context succeeds", breakMessage: true, wantContext: 200, wantSession: 10, wantLastModel: "old"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_footer_one_complete", time.Date(2026, 12, 29, 9, 6, 0, 0, time.UTC))
			now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
			fixAgentChatFooterClock(t, &now)
			seedFooterFailureCache(t, oc, "ses_footer_one_complete")
			if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_one_complete"); err != nil {
				t.Fatalf("prime GetAgentChatEntry: %v", err)
			}
			oc.resetRequests()
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[
						{"id":"msg_new","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"new"},"tokens":{"output":5}},
						{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}
					],"cursor":{"next":""}}`,
				}
				if c.breakContext {
					f.contextUsageStatus = http.StatusServiceUnavailable
				}
				if c.breakMessage {
					f.messageStatus = http.StatusInternalServerError
				}
			})
			now = now.Add(31 * time.Second)
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_one_complete")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if entry.ContextUsage == nil || entry.ContextUsage.UsedTokens != c.wantContext || entry.ContextUsageError {
				t.Fatalf("contextUsage = %+v error=%v, want %d without error", entry.ContextUsage, entry.ContextUsageError, c.wantContext)
			}
			if entry.LastResponse == nil || entry.LastResponse.ModelId != c.wantLastModel {
				t.Fatalf("lastResponse = %+v, want model %s", entry.LastResponse, c.wantLastModel)
			}
			if entry.SessionUsage == nil || entry.SessionUsage.OutputTokens != c.wantSession || entry.SessionUsageError {
				t.Fatalf("sessionUsage = %+v error=%v, want outputTokens %d without error", entry.SessionUsage, entry.SessionUsageError, c.wantSession)
			}
			oc.resetRequests()
			repeat, err := GetAgentChatEntry(rail, db, checker, "ses_footer_one_complete")
			if err != nil {
				t.Fatalf("repeat GetAgentChatEntry: %v", err)
			}
			retryRequests := footerOpenCodeRequests(oc)
			if len(retryRequests) != 1 {
				t.Fatalf("repeat footer requests = %+v, want only failed component retried", retryRequests)
			}
			wantRetrySuffix := "/message"
			if c.breakContext {
				wantRetrySuffix = "/context/usage"
			}
			if !strings.HasSuffix(retryRequests[0].Path, wantRetrySuffix) {
				t.Fatalf("repeat footer request = %+v, want %s retry only", retryRequests[0], wantRetrySuffix)
			}
			if repeat.ContextUsage == nil || repeat.ContextUsage.UsedTokens != c.wantContext || repeat.ContextUsageError {
				t.Fatalf("repeat contextUsage = %+v error=%v, want %d without error", repeat.ContextUsage, repeat.ContextUsageError, c.wantContext)
			}
			if repeat.LastResponse == nil || repeat.LastResponse.ModelId != c.wantLastModel || repeat.SessionUsage == nil || repeat.SessionUsage.OutputTokens != c.wantSession || repeat.SessionUsageError {
				t.Fatalf("repeat message stats = %+v/%+v error=%v, want cached %s/%d without error", repeat.LastResponse, repeat.SessionUsage, repeat.SessionUsageError, c.wantLastModel, c.wantSession)
			}

			oc.resetRequests()
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageStatus = 0
				f.messageStatus = 0
			})
			recovered, err := GetAgentChatEntry(rail, db, checker, "ses_footer_one_complete")
			if err != nil {
				t.Fatalf("recovered GetAgentChatEntry: %v", err)
			}
			recoverRequests := footerOpenCodeRequests(oc)
			if len(recoverRequests) != 1 || !strings.HasSuffix(recoverRequests[0].Path, wantRetrySuffix) {
				t.Fatalf("recovery footer requests = %+v, want only failed component retried", recoverRequests)
			}
			if recovered.ContextUsage == nil || recovered.ContextUsage.UsedTokens != 200 || recovered.ContextUsageError {
				t.Fatalf("recovered contextUsage = %+v error=%v, want 200 without error", recovered.ContextUsage, recovered.ContextUsageError)
			}
			if recovered.LastResponse == nil || recovered.LastResponse.ModelId != "new" || recovered.SessionUsage == nil || recovered.SessionUsage.OutputTokens != 15 || recovered.SessionUsageError {
				t.Fatalf("recovered message stats = %+v/%+v error=%v, want new/15 without error", recovered.LastResponse, recovered.SessionUsage, recovered.SessionUsageError)
			}
			oc.resetRequests()
			settled, err := GetAgentChatEntry(rail, db, checker, "ses_footer_one_complete")
			if err != nil {
				t.Fatalf("settled GetAgentChatEntry: %v", err)
			}
			if requests := footerOpenCodeRequests(oc); len(requests) != 0 {
				t.Fatalf("settled footer requests = %+v, want both components fresh", requests)
			}
			if settled.ContextUsage == nil || settled.ContextUsage.UsedTokens != 200 || settled.SessionUsage == nil || settled.SessionUsage.OutputTokens != 15 {
				t.Fatalf("settled entry = %+v, want fresh context 200 and session 15", settled)
			}
		})
	}
}

func TestGetAgentChatEntryFooterCacheRetriesOnlyFailedComponentOnUncachedSession(t *testing.T) {
	cases := []struct {
		name             string
		breakContext     bool
		breakMessage     bool
		wantRetrySuffix  string
		wantContextError bool
		wantSessionError bool
	}{
		{name: "context transient", breakContext: true, wantRetrySuffix: "/context/usage", wantContextError: true},
		{name: "message transient", breakMessage: true, wantRetrySuffix: "/message", wantSessionError: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_footer_uncached_partial", time.Date(2026, 12, 29, 9, 7, 0, 0, time.UTC))
			now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
			fixAgentChatFooterClock(t, &now)
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}],"cursor":{"next":""}}`,
				}
				if c.breakContext {
					f.contextUsageStatus = http.StatusServiceUnavailable
				}
				if c.breakMessage {
					f.messageStatus = http.StatusInternalServerError
				}
			})
			first, err := GetAgentChatEntry(rail, db, checker, "ses_footer_uncached_partial")
			if err != nil {
				t.Fatalf("first GetAgentChatEntry: %v", err)
			}
			if c.breakContext {
				if first.ContextUsage != nil || !first.ContextUsageError {
					t.Fatalf("first contextUsage = %+v error=%v, want absent with error", first.ContextUsage, first.ContextUsageError)
				}
			} else if first.ContextUsage == nil || first.ContextUsage.UsedTokens != 100 || first.ContextUsageError {
				t.Fatalf("first contextUsage = %+v error=%v, want 100 without error", first.ContextUsage, first.ContextUsageError)
			}
			if c.breakMessage {
				if first.LastResponse != nil || first.SessionUsage != nil || !first.SessionUsageError {
					t.Fatalf("first message stats = %+v/%+v error=%v, want absent with error", first.LastResponse, first.SessionUsage, first.SessionUsageError)
				}
			} else if first.LastResponse == nil || first.LastResponse.ModelId != "old" || first.SessionUsage == nil || first.SessionUsage.OutputTokens != 10 || first.SessionUsageError {
				t.Fatalf("first message stats = %+v/%+v error=%v, want cached old/10 without error", first.LastResponse, first.SessionUsage, first.SessionUsageError)
			}
			if requests := footerOpenCodeRequests(oc); len(requests) != 2 {
				t.Fatalf("first footer requests = %+v, want context and message attempts", requests)
			}

			oc.resetRequests()
			second, err := GetAgentChatEntry(rail, db, checker, "ses_footer_uncached_partial")
			if err != nil {
				t.Fatalf("second GetAgentChatEntry: %v", err)
			}
			secondRequests := footerOpenCodeRequests(oc)
			if len(secondRequests) != 1 || !strings.HasSuffix(secondRequests[0].Path, c.wantRetrySuffix) {
				t.Fatalf("second footer requests = %+v, want only %s retry", secondRequests, c.wantRetrySuffix)
			}
			if second.ContextUsageError != c.wantContextError {
				t.Fatalf("second contextUsage = %+v error=%v, want contextUsageError %v", second.ContextUsage, second.ContextUsageError, c.wantContextError)
			}
			if !c.wantContextError && (second.ContextUsage == nil || second.ContextUsage.UsedTokens != 100) {
				t.Fatalf("second contextUsage = %+v, want cached 100", second.ContextUsage)
			}
			if second.SessionUsageError != c.wantSessionError {
				t.Fatalf("second sessionUsage = %+v error=%v, want sessionUsageError %v", second.SessionUsage, second.SessionUsageError, c.wantSessionError)
			}
			if !c.wantSessionError && (second.LastResponse == nil || second.LastResponse.ModelId != "old" || second.SessionUsage == nil || second.SessionUsage.OutputTokens != 10) {
				t.Fatalf("second message stats = %+v/%+v, want cached old/10", second.LastResponse, second.SessionUsage)
			}
		})
	}
}

func TestGetAgentChatEntryFooterCacheCursorCycleRetriesOnlyMessageComponent(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_cycle_retry", time.Date(2026, 12, 29, 9, 8, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	seedFooterFailureCache(t, oc, "ses_footer_cycle_retry")
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle_retry"); err != nil {
		t.Fatalf("prime GetAgentChatEntry: %v", err)
	}
	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"":     `{"data":[{"id":"msg_extra","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"extra"},"tokens":{"output":20}}],"cursor":{"next":"loop"}}`,
			"loop": `{"data":[{"id":"msg_more","type":"assistant","time":{"created":2000,"completed":3000},"model":{"id":"more"},"tokens":{"output":30}}],"cursor":{"next":"loop"}}`,
		}
	})
	now = now.Add(31 * time.Second)
	cycleEntry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle_retry")
	if err != nil {
		t.Fatalf("cycle GetAgentChatEntry: %v", err)
	}
	if cycleEntry.ContextUsage == nil || cycleEntry.ContextUsage.UsedTokens != 200 || cycleEntry.ContextUsageError {
		t.Fatalf("cycle contextUsage = %+v error=%v, want advanced 200 without error", cycleEntry.ContextUsage, cycleEntry.ContextUsageError)
	}
	if cycleEntry.LastResponse == nil || cycleEntry.LastResponse.ModelId != "old" || cycleEntry.SessionUsage == nil || cycleEntry.SessionUsage.OutputTokens != 10 || cycleEntry.SessionUsageError {
		t.Fatalf("cycle message stats = %+v/%+v error=%v, want preserved old/10 without error", cycleEntry.LastResponse, cycleEntry.SessionUsage, cycleEntry.SessionUsageError)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 3 {
		t.Fatalf("cycle footer requests = %+v, want context and two message pages", requests)
	}

	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_new","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"new"},"tokens":{"output":5}},
				{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}
			],"cursor":{"next":""}}`,
		}
	})
	retryEntry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle_retry")
	if err != nil {
		t.Fatalf("retry GetAgentChatEntry: %v", err)
	}
	retryRequests := footerOpenCodeRequests(oc)
	if len(retryRequests) != 1 || !strings.HasSuffix(retryRequests[0].Path, "/message") {
		t.Fatalf("retry footer requests = %+v, want only message retry", retryRequests)
	}
	if retryEntry.ContextUsage == nil || retryEntry.ContextUsage.UsedTokens != 200 || retryEntry.ContextUsageError {
		t.Fatalf("retry contextUsage = %+v error=%v, want cached 200 without error", retryEntry.ContextUsage, retryEntry.ContextUsageError)
	}
	if retryEntry.LastResponse == nil || retryEntry.LastResponse.ModelId != "new" || retryEntry.SessionUsage == nil || retryEntry.SessionUsage.OutputTokens != 15 || retryEntry.SessionUsageError {
		t.Fatalf("retry message stats = %+v/%+v error=%v, want refreshed new/15 without error", retryEntry.LastResponse, retryEntry.SessionUsage, retryEntry.SessionUsageError)
	}
	oc.resetRequests()
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle_retry"); err != nil {
		t.Fatalf("fresh GetAgentChatEntry: %v", err)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 0 {
		t.Fatalf("fresh footer requests = %+v, want both components fresh", requests)
	}
}

func TestGetAgentChatEntryFooterCacheKeepsUncachedTransientFailureBehavior(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_uncached_fail", time.Date(2026, 12, 29, 9, 1, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageStatus = http.StatusServiceUnavailable
		f.messageStatus = http.StatusInternalServerError
	})
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_uncached_fail")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.ContextUsage != nil || !entry.ContextUsageError {
		t.Fatalf("contextUsage = %+v error=%v, want absent with error", entry.ContextUsage, entry.ContextUsageError)
	}
	if entry.LastResponse != nil || entry.SessionUsage != nil || !entry.SessionUsageError {
		t.Fatalf("message stats = %+v/%+v error=%v, want absent with error", entry.LastResponse, entry.SessionUsage, entry.SessionUsageError)
	}
	if requests := footerOpenCodeRequests(oc); len(requests) != 2 {
		t.Fatalf("footer requests = %+v, want context and message attempts", requests)
	}
}

func TestGetAgentChatEntryFooterCacheClearsCachedComponentOnDefinitiveFailure(t *testing.T) {
	cases := []struct {
		name         string
		breakContext bool
		breakMessage bool
	}{
		{name: "definitive context", breakContext: true},
		{name: "definitive message", breakMessage: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_footer_definitive", time.Date(2026, 12, 29, 9, 2, 0, 0, time.UTC))
			now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
			fixAgentChatFooterClock(t, &now)
			seedFooterFailureCache(t, oc, "ses_footer_definitive")
			if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_definitive"); err != nil {
				t.Fatalf("prime GetAgentChatEntry: %v", err)
			}
			oc.resetRequests()
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[
						{"id":"msg_new","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"new"},"tokens":{"output":5}},
						{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}
					],"cursor":{"next":""}}`,
				}
				if c.breakContext {
					f.contextUsageStatus = http.StatusNotFound
				}
				if c.breakMessage {
					f.messageStatus = http.StatusNotFound
				}
			})
			now = now.Add(31 * time.Second)
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_definitive")
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			raw := agentChatEntryJSON(t, entry)
			if c.breakContext {
				if entry.ContextUsage != nil || entry.ContextUsageError || strings.Contains(raw, `"contextUsage"`) || strings.Contains(raw, `"contextUsageError"`) {
					t.Fatalf("entry JSON = %s, want contextUsage cleared without error", raw)
				}
				if entry.LastResponse == nil || entry.LastResponse.ModelId != "new" {
					t.Fatalf("lastResponse = %+v, want refreshed new", entry.LastResponse)
				}
			} else {
				if entry.LastResponse != nil || entry.SessionUsage != nil || entry.SessionUsageError || strings.Contains(raw, `"lastResponse"`) || strings.Contains(raw, `"sessionUsage"`) || strings.Contains(raw, `"sessionUsageError"`) {
					t.Fatalf("entry JSON = %s, want message stats cleared without error", raw)
				}
				if entry.ContextUsage == nil || entry.ContextUsage.UsedTokens != 200 {
					t.Fatalf("contextUsage = %+v, want refreshed 200", entry.ContextUsage)
				}
			}
			if requests := footerOpenCodeRequests(oc); len(requests) != 2 {
				t.Fatalf("footer requests = %+v, want context and message refresh attempts", requests)
			}
			oc.resetRequests()
			again, err := GetAgentChatEntry(rail, db, checker, "ses_footer_definitive")
			if err != nil {
				t.Fatalf("repeat GetAgentChatEntry: %v", err)
			}
			if requests := footerOpenCodeRequests(oc); len(requests) != 0 {
				t.Fatalf("repeat footer requests = %+v, want fresh cleared/refreshed cache", requests)
			}
			if c.breakContext && again.ContextUsage != nil {
				t.Fatalf("repeat contextUsage = %+v, want cleared cached component", again.ContextUsage)
			}
			if c.breakMessage && again.SessionUsage != nil {
				t.Fatalf("repeat sessionUsage = %+v, want cleared cached component", again.SessionUsage)
			}
		})
	}
}
