// Seam: Spawn Agent Chat entry boundary with the httptest fake OpenCode HTTP server — direct
// send, command, compact and abort actions mark the cached footer stats stale so the next entry
// refreshes, while the actions themselves make no footer-stat requests.
package spawn

import (
	"strings"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func TestAgentChatDirectActionsMarkFooterCacheStaleForNextEntryRefresh(t *testing.T) {
	cases := []struct {
		name   string
		action func(rail miso.Rail, db *gorm.DB, sessionId string) error
	}{
		{
			name: "send prompt",
			action: func(rail miso.Rail, db *gorm.DB, sessionId string) error {
				_, err := SendAgentChatMessage(rail, db, sessionId, "hello", "", nil)
				return err
			},
		},
		{
			name: "send command",
			action: func(rail miso.Rail, db *gorm.DB, sessionId string) error {
				_, err := SendAgentChatMessage(rail, db, sessionId, "/review", "", nil)
				return err
			},
		},
		{
			name: "send compact",
			action: func(rail miso.Rail, db *gorm.DB, sessionId string) error {
				_, err := SendAgentChatMessage(rail, db, sessionId, "/compact", "", nil)
				return err
			},
		},
		{
			name: "abort",
			action: func(rail miso.Rail, db *gorm.DB, sessionId string) error {
				_, err := AbortAgentChat(rail, db, sessionId, false)
				return err
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			seedPagingAgentChat(t, db, "ses_footer_action", time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[{"id":"msg_1","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}],"cursor":{"next":""}}`,
				}
				f.sessions = []fakeOpenCodeSession{{ID: "ses_footer_action", Directory: "/work"}}
				f.active = []string{"ses_footer_action"}
			})
			if _, err := GetAgentChatEntry(rail, db, checker, "ses_footer_action"); err != nil {
				t.Fatalf("prime GetAgentChatEntry: %v", err)
			}
			oc.resetRequests()
			if err := c.action(rail, db, "ses_footer_action"); err != nil {
				t.Fatalf("action: %v", err)
			}
			for _, req := range footerOpenCodeRequests(oc) {
				if strings.HasSuffix(req.Path, "/context/usage") {
					t.Fatalf("action context usage requests = %+v, want none", footerOpenCodeRequests(oc))
				}
			}

			oc.resetRequests()
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":200,"window":{"limit":1000}}}`
				f.messagePages = map[string]string{
					"": `{"data":[
						{"id":"msg_2","type":"assistant","time":{"created":3000,"completed":4000},"tokens":{"output":7}},
						{"id":"msg_1","type":"assistant","time":{"created":1000,"completed":2000},"tokens":{"output":5}}
					],"cursor":{"next":""}}`,
				}
			})
			entry, err := GetAgentChatEntry(rail, db, checker, "ses_footer_action")
			if err != nil {
				t.Fatalf("second GetAgentChatEntry: %v", err)
			}
			if entry.ContextUsage == nil || entry.ContextUsage.UsedTokens != 200 {
				t.Fatalf("second contextUsage = %+v, want refreshed 200", entry.ContextUsage)
			}
			if entry.SessionUsage == nil || entry.SessionUsage.OutputTokens != 12 {
				t.Fatalf("second sessionUsage = %+v, want refreshed outputTokens 12", entry.SessionUsage)
			}
			contextRequests := 0
			messageRequests := 0
			for _, req := range footerOpenCodeRequests(oc) {
				if strings.HasSuffix(req.Path, "/context/usage") {
					contextRequests++
				} else if strings.HasSuffix(req.Path, "/message") {
					messageRequests++
				}
			}
			if contextRequests != 1 || messageRequests < 1 {
				t.Fatalf("refresh footer requests = %+v, want one context usage and message refresh", footerOpenCodeRequests(oc))
			}
			if entry.SessionId != "ses_footer_action" {
				t.Fatalf("entry sessionId = %q, want preserved", entry.SessionId)
			}
		})
	}
}
