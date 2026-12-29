// Seam: Spawn Agent Chat entry boundary with the httptest fake OpenCode HTTP server and the
// injectable footer cache clock — messages without OpenCode ids force full-history rebuilds so
// repeated refreshes keep their usage once without double counting.
package spawn

import (
	"testing"
	"time"
)

func TestGetAgentChatEntryFooterRefreshRebuildsWithIDLessMessages(t *testing.T) {
	t.Run("changed ID-less message replaces snapshot", func(t *testing.T) {
		rail, db, _, checker, oc := newSessionStatusFixture(t)
		seedPagingAgentChat(t, db, "ses_footer_idless_changed", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
		now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
		fixAgentChatFooterClock(t, &now)
		oc.set(func(f *fakeOpenCode) {
			f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
			f.messagePages = map[string]string{
				"": `{"data":[
					{"id":"msg_known","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"known"},"tokens":{"output":5}},
					{"type":"assistant","time":{"created":2000,"completed":3000},"model":{"id":"idless"},"tokens":{"output":10}}
				],"cursor":{"next":""}}`,
			}
		})
		first, err := GetAgentChatEntry(rail, db, checker, "ses_footer_idless_changed")
		if err != nil {
			t.Fatalf("first GetAgentChatEntry: %v", err)
		}
		if first.SessionUsage == nil || first.SessionUsage.Responses != 2 || first.SessionUsage.OutputTokens != 15 {
			t.Fatalf("first sessionUsage = %+v, want 2 responses output 15", first.SessionUsage)
		}
		oc.resetRequests()
		oc.set(func(f *fakeOpenCode) {
			f.messagePages = map[string]string{
				"": `{"data":[
					{"id":"msg_known","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"known"},"tokens":{"output":5}},
					{"type":"assistant","time":{"created":2000,"completed":3000},"model":{"id":"idless"},"tokens":{"output":7}}
				],"cursor":{"next":""}}`,
			}
		})
		now = now.Add(31 * time.Second)
		second, err := GetAgentChatEntry(rail, db, checker, "ses_footer_idless_changed")
		if err != nil {
			t.Fatalf("second GetAgentChatEntry: %v", err)
		}
		if second.SessionUsage == nil || second.SessionUsage.Responses != 2 || second.SessionUsage.OutputTokens != 12 {
			t.Fatalf("second sessionUsage = %+v, want rebuilt 2 responses output 12", second.SessionUsage)
		}
	})

	t.Run("previously cached ID-less message forces full rebuild", func(t *testing.T) {
		rail, db, _, checker, oc := newSessionStatusFixture(t)
		seedPagingAgentChat(t, db, "ses_footer_idless_removed", time.Date(2026, 12, 29, 9, 1, 0, 0, time.UTC))
		now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
		fixAgentChatFooterClock(t, &now)
		oc.set(func(f *fakeOpenCode) {
			f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
			f.messagePages = map[string]string{
				"": `{"data":[
					{"id":"msg_known","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"known"},"tokens":{"output":5}},
					{"type":"assistant","time":{"created":2000,"completed":3000},"model":{"id":"idless"},"tokens":{"output":10}}
				],"cursor":{"next":""}}`,
			}
		})
		if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_idless_removed"); err != nil {
			t.Fatalf("first GetAgentChatEntry: %v", err)
		}
		oc.resetRequests()
		oc.set(func(f *fakeOpenCode) {
			f.messagePages = map[string]string{
				"": `{"data":[
					{"id":"msg_known","type":"assistant","time":{"created":1000,"completed":2000},"model":{"id":"known"},"tokens":{"output":5}}
				],"cursor":{"next":""}}`,
			}
		})
		now = now.Add(31 * time.Second)
		second, err := GetAgentChatEntry(rail, db, checker, "ses_footer_idless_removed")
		if err != nil {
			t.Fatalf("second GetAgentChatEntry: %v", err)
		}
		if second.SessionUsage == nil || second.SessionUsage.Responses != 1 || second.SessionUsage.OutputTokens != 5 {
			t.Fatalf("second sessionUsage = %+v, want rebuilt 1 response output 5", second.SessionUsage)
		}
	})
}
