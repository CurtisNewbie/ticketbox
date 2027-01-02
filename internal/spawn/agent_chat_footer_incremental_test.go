// Seam: Spawn Agent Chat entry boundary with the httptest fake OpenCode HTTP server and the
// injectable footer cache clock — stale/expired refreshes fetch newest message pages until a
// cached message id overlap, replace completed contributions and derive usage without double
// counting.
package spawn

import (
	"testing"
	"time"
)

func TestGetAgentChatEntryIncrementalFooterRefreshStopsAtCachedOverlap(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_incremental", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_stream","type":"assistant","time":{"created":3000},"model":{"id":"stream-model"},"tokens":{"input":50,"output":999}}
			],"cursor":{"next":"p1"}}`,
			"p1": `{"data":[
				{"id":"msg_done2","type":"assistant","time":{"created":2000,"completed":5000},"model":{"id":"model-2"},"tokens":{"input":10,"output":20,"reasoning":5,"cache":{"read":4,"write":1}}}
			],"cursor":{"next":"p2"}}`,
			"p2": `{"data":[
				{"id":"msg_done1","type":"assistant","time":{"created":100,"completed":400},"model":{"id":"model-1"},"tokens":{"input":1,"output":2}}
			],"cursor":{"next":""}}`,
		}
	})
	first, err := GetAgentChatEntry(rail, db, checker, "ses_footer_incremental")
	if err != nil {
		t.Fatalf("first GetAgentChatEntry: %v", err)
	}
	if first.SessionUsage == nil || first.SessionUsage.Responses != 2 || first.SessionUsage.OutputTokens != 27 ||
		first.SessionUsage.InputTokens != 11 || first.SessionUsage.CacheReadTokens != 4 ||
		first.SessionUsage.CacheWriteTokens != 1 || first.SessionUsage.DurationMs != 3300 {
		t.Fatalf("first sessionUsage = %+v, want 2 responses output 27 input 11 cacheRead 4 cacheWrite 1 duration 3300", first.SessionUsage)
	}
	if first.LastResponse == nil || first.LastResponse.ModelId != "model-2" || first.LastResponse.DurationMs != 3000 || first.LastResponse.OutputTokens != 27 {
		t.Fatalf("first lastResponse = %+v, want model-2/3000/27", first.LastResponse)
	}
	if requests := lastResponseMessageRequests(oc); len(requests) != 3 {
		t.Fatalf("first message requests = %+v, want three pages", requests)
	}

	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_stream","type":"assistant","time":{"created":3000,"completed":8000},"model":{"id":"stream-model"},"tokens":{"input":30,"output":40,"reasoning":5,"cache":{"read":6,"write":2}}}
			],"cursor":{"next":"p1"}}`,
			"p1": `{"data":[
				{"id":"msg_done2","type":"assistant","time":{"created":2000,"completed":5000},"model":{"id":"model-2"},"tokens":{"input":10,"output":20,"reasoning":5,"cache":{"read":4,"write":1}}}
			],"cursor":{"next":"p2"}}`,
			"p2": `{"data":[
				{"id":"msg_done1","type":"assistant","time":{"created":100,"completed":400},"model":{"id":"model-1"},"tokens":{"input":1,"output":2}}
			],"cursor":{"next":""}}`,
		}
	})
	now = now.Add(31 * time.Second)
	second, err := GetAgentChatEntry(rail, db, checker, "ses_footer_incremental")
	if err != nil {
		t.Fatalf("second GetAgentChatEntry: %v", err)
	}
	if second.ContextUsage == nil || second.ContextUsage.UsedTokens != 200 {
		t.Fatalf("second contextUsage = %+v, want 200", second.ContextUsage)
	}
	if second.SessionUsage == nil || second.SessionUsage.Responses != 3 || second.SessionUsage.OutputTokens != 72 ||
		second.SessionUsage.InputTokens != 41 || second.SessionUsage.CacheReadTokens != 10 ||
		second.SessionUsage.CacheWriteTokens != 3 || second.SessionUsage.DurationMs != 8300 {
		t.Fatalf("second sessionUsage = %+v, want 3 responses output 72 input 41 cacheRead 10 cacheWrite 3 duration 8300", second.SessionUsage)
	}
	if second.LastResponse == nil || second.LastResponse.ModelId != "stream-model" || second.LastResponse.DurationMs != 5000 || second.LastResponse.OutputTokens != 72 {
		t.Fatalf("second lastResponse = %+v, want stream-model/5000/72", second.LastResponse)
	}
	requests := lastResponseMessageRequests(oc)
	if len(requests) != 1 {
		t.Fatalf("incremental message requests = %+v, want newest overlap page only", requests)
	}
	if requests[0].Query != "" {
		t.Fatalf("incremental message query = %q, want root page", requests[0].Query)
	}
}

func TestGetAgentChatEntryIncrementalFooterRefreshHandlesMultiPageBurst(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_burst", time.Date(2026, 12, 29, 9, 1, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_base1","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"base"},"tokens":{"input":1,"output":1}}
			],"cursor":{"next":"p1"}}`,
			"p1": `{"data":[
				{"id":"msg_base0","type":"assistant","time":{"created":100,"completed":200},"model":{"id":"base"},"tokens":{"input":1,"output":1}}
			],"cursor":{"next":""}}`,
		}
	})
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_burst"); err != nil {
		t.Fatalf("first GetAgentChatEntry: %v", err)
	}
	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_b4","type":"assistant","time":{"created":4000,"completed":5000},"model":{"id":"burst"},"tokens":{"input":10,"output":10}},
				{"id":"msg_b3","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"burst"},"tokens":{"input":10,"output":10}}
			],"cursor":{"next":"p1"}}`,
			"p1": `{"data":[
				{"id":"msg_b2","type":"assistant","time":{"created":2000,"completed":3000},"model":{"id":"burst"},"tokens":{"input":10,"output":10}},
				{"id":"msg_b1","type":"assistant","time":{"created":1500,"completed":2500},"model":{"id":"burst"},"tokens":{"input":10,"output":10}}
			],"cursor":{"next":"p2"}}`,
			"p2": `{"data":[
				{"id":"msg_base1","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"base"},"tokens":{"input":1,"output":1}},
				{"id":"msg_base0","type":"assistant","time":{"created":100,"completed":200},"model":{"id":"base"},"tokens":{"input":1,"output":1}}
			],"cursor":{"next":""}}`,
		}
	})
	now = now.Add(31 * time.Second)
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_burst")
	if err != nil {
		t.Fatalf("second GetAgentChatEntry: %v", err)
	}
	if entry.SessionUsage == nil || entry.SessionUsage.Responses != 6 || entry.SessionUsage.OutputTokens != 42 ||
		entry.SessionUsage.InputTokens != 42 || entry.SessionUsage.DurationMs != 5100 {
		t.Fatalf("burst sessionUsage = %+v, want 6 responses output 42 input 42 duration 5100", entry.SessionUsage)
	}
	if entry.LastResponse == nil || entry.LastResponse.ModelId != "burst" || entry.LastResponse.DurationMs != 1000 || entry.LastResponse.OutputTokens != 42 {
		t.Fatalf("burst lastResponse = %+v, want burst/1000/42", entry.LastResponse)
	}
	requests := lastResponseMessageRequests(oc)
	if len(requests) != 3 || requests[0].Query != "" || requests[1].Query != "cursor=p1" || requests[2].Query != "cursor=p2" {
		t.Fatalf("burst message requests = %+v, want root, cursor=p1 and overlap cursor=p2", requests)
	}
}

func TestGetAgentChatEntryIncrementalFooterRefreshRebuildsWithoutOverlap(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_rebuild", time.Date(2026, 12, 29, 9, 2, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_old_a","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":50}}
			],"cursor":{"next":""}}`,
		}
	})
	first, err := GetAgentChatEntry(rail, db, checker, "ses_footer_rebuild")
	if err != nil {
		t.Fatalf("first GetAgentChatEntry: %v", err)
	}
	if first.SessionUsage == nil || first.SessionUsage.OutputTokens != 50 {
		t.Fatalf("first sessionUsage = %+v, want outputTokens 50", first.SessionUsage)
	}
	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_new_b","type":"assistant","time":{"created":5000,"completed":6000},"model":{"id":"new"},"tokens":{"input":3,"output":4}}
			],"cursor":{"next":"p1"}}`,
			"p1": `{"data":[
				{"id":"msg_new_a","type":"assistant","time":{"created":3000,"completed":4000},"model":{"id":"new"},"tokens":{"input":2,"output":6}}
			],"cursor":{"next":""}}`,
		}
	})
	now = now.Add(31 * time.Second)
	second, err := GetAgentChatEntry(rail, db, checker, "ses_footer_rebuild")
	if err != nil {
		t.Fatalf("second GetAgentChatEntry: %v", err)
	}
	if second.SessionUsage == nil || second.SessionUsage.Responses != 2 || second.SessionUsage.OutputTokens != 10 ||
		second.SessionUsage.InputTokens != 5 || second.SessionUsage.DurationMs != 2000 {
		t.Fatalf("rebuild sessionUsage = %+v, want 2 responses output 10 input 5 duration 2000", second.SessionUsage)
	}
	if second.LastResponse == nil || second.LastResponse.ModelId != "new" || second.LastResponse.OutputTokens != 10 {
		t.Fatalf("rebuild lastResponse = %+v, want new/10", second.LastResponse)
	}
	if requests := lastResponseMessageRequests(oc); len(requests) != 2 {
		t.Fatalf("rebuild message requests = %+v, want full two-page walk", requests)
	}
}

func TestGetAgentChatEntryIncrementalFooterRefreshRetainsLastResponseWhileStreaming(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_stream", time.Date(2026, 12, 29, 9, 3, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_stream","type":"assistant","time":{"created":2000},"model":{"id":"stream"},"tokens":{"output":999}},
				{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}
			],"cursor":{"next":"p1"}}`,
			"p1": `{"data":[
				{"id":"msg_older","type":"assistant","time":{"created":100,"completed":200},"model":{"id":"older"},"tokens":{"output":5}}
			],"cursor":{"next":""}}`,
		}
	})
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_stream"); err != nil {
		t.Fatalf("first GetAgentChatEntry: %v", err)
	}
	oc.resetRequests()
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_stream","type":"assistant","time":{"created":2000},"model":{"id":"stream"},"tokens":{"output":999}},
				{"id":"msg_new_user","type":"user","time":{"created":2500}}
			],"cursor":{"next":"p1"}}`,
		}
	})
	now = now.Add(31 * time.Second)
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_stream")
	if err != nil {
		t.Fatalf("second GetAgentChatEntry: %v", err)
	}
	if entry.LastResponse == nil || entry.LastResponse.ModelId != "old" || entry.LastResponse.OutputTokens != 15 {
		t.Fatalf("streaming lastResponse = %+v, want retained old/15", entry.LastResponse)
	}
	if entry.SessionUsage == nil || entry.SessionUsage.Responses != 2 || entry.SessionUsage.OutputTokens != 15 {
		t.Fatalf("streaming sessionUsage = %+v, want cached 2 responses output 15", entry.SessionUsage)
	}
	if requests := lastResponseMessageRequests(oc); len(requests) != 1 {
		t.Fatalf("streaming message requests = %+v, want root overlap page only", requests)
	}
}

func TestGetAgentChatEntryIncrementalFooterRefreshCursorCyclePreservesCachedStats(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_footer_cycle", time.Date(2026, 12, 29, 9, 4, 0, 0, time.UTC))
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	fixAgentChatFooterClock(t, &now)
	oc.set(func(f *fakeOpenCode) {
		f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
		f.messagePages = map[string]string{
			"": `{"data":[
				{"id":"msg_done","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"old"},"tokens":{"output":10}}
			],"cursor":{"next":""}}`,
		}
	})
	if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle"); err != nil {
		t.Fatalf("first GetAgentChatEntry: %v", err)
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
	entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_cycle")
	if err != nil {
		t.Fatalf("second GetAgentChatEntry: %v", err)
	}
	if entry.LastResponse == nil || entry.LastResponse.ModelId != "old" || entry.LastResponse.OutputTokens != 10 {
		t.Fatalf("cycle lastResponse = %+v, want cached old/10", entry.LastResponse)
	}
	if entry.SessionUsage == nil || entry.SessionUsage.Responses != 1 || entry.SessionUsage.OutputTokens != 10 {
		t.Fatalf("cycle sessionUsage = %+v, want cached 1 response output 10", entry.SessionUsage)
	}
	if entry.SessionUsageError {
		t.Fatal("cycle sessionUsageError = true, want false")
	}
	if requests := lastResponseMessageRequests(oc); len(requests) != 2 {
		t.Fatalf("cycle message requests = %+v, want two pages before cycle stops", requests)
	}
}
