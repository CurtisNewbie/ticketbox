// Seam: Spawn Agent Chat entry boundary (GetAgentChatEntry) — OpenCode SessionTurn lastResponse duration, speed and incremental footer-cache history against the httptest fake OpenCode service.
package spawn

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGetAgentChatEntryLastResponseMatchesOpenCodeTurnForReproducedSession(t *testing.T) {
	rail, db, _, checker, oc := newSessionStatusFixture(t)
	seedPagingAgentChat(t, db, "ses_last_response_turn_repro", time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC))
	oc.set(func(f *fakeOpenCode) {
		f.messagePages = map[string]string{
			"": `{"data":[{"id":"a9_stream","type":"assistant","time":{"created":1798882990000},"model":{"id":"in-flight-model"},"tokens":{"output":999}},{"id":"a8","type":"assistant","time":{"created":1798882985132,"firstToken":1798882989047,"streamed":1798882989768,"completed":1798882989843},"model":{"id":"k3.2-flash"},"tokens":{"input":20,"output":103,"reasoning":36}},{"id":"a7","type":"assistant","time":{"created":1798882962463,"firstToken":1798882963263,"streamed":1798882970785,"completed":1798882970835},"model":{"id":"k3.2-flash"},"tokens":{"input":10,"output":610,"reasoning":26}},{"id":"a6","type":"assistant","time":{"created":1798882956513,"firstToken":1798882957313,"streamed":1798882962313,"completed":1798882962363},"model":{"id":"k3.2-flash"},"tokens":{"input":10,"output":860,"reasoning":140}},{"id":"a5","type":"assistant","time":{"created":1798882950263,"firstToken":1798882951063,"streamed":1798882956363,"completed":1798882956413},"model":{"id":"k3.2-flash"},"tokens":{"input":10,"output":750,"reasoning":110}},{"id":"a4","type":"assistant","time":{"created":1798882943213,"firstToken":1798882944013,"streamed":1798882950113,"completed":1798882950163},"model":{"id":"k3.2-flash"},"tokens":{"input":10,"output":900,"reasoning":130}},{"id":"a3","type":"assistant","time":{"created":1798882937463,"firstToken":1798882938263,"streamed":1798882943063,"completed":1798882943113},"model":{"id":"k3.2-flash"},"tokens":{"input":10,"output":650,"reasoning":100}},{"id":"a2","type":"assistant","time":{"created":1798882931413,"firstToken":1798882932213,"streamed":1798882937313,"completed":1798882937363},"model":{"id":"k3.2-flash"},"tokens":{"input":10,"output":800,"reasoning":120}},{"id":"a1","type":"assistant","time":{"created":1798882926263,"firstToken":1798882927063,"streamed":1798882931263,"completed":1798882931313},"model":{"id":"k3.2-flash"},"tokens":{"input":10,"output":700,"reasoning":100}},{"id":"u_turn","type":"user","time":{"created":1798882925263}}],"cursor":{"next":""}}`,
		}
	})

	entry, err := GetAgentChatEntry(rail, db, checker, "ses_last_response_turn_repro")
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	wantLast := `{"modelId":"k3.2-flash","durationMs":64580,"outputTokens":6135,"speedDurationMs":38743}`
	if got := agentChatEntryLastResponseJSON(t, entry); got != wantLast {
		t.Fatalf("lastResponse = %s, want %s", got, wantLast)
	}
	wantUsage := `{"responses":8,"outputTokens":6135,"inputTokens":90,"durationMs":48683}`
	if got := agentChatEntrySessionUsageJSON(t, entry); got != wantUsage {
		t.Fatalf("sessionUsage = %s, want %s", got, wantUsage)
	}
}

func TestGetAgentChatEntryLastResponseTurnInputBoundaries(t *testing.T) {
	cases := []struct {
		name string
		page string
		want string
	}{
		{
			name: "non-legacy first input after idle wins over later steer user",
			page: `{"data":[{"id":"a_target","type":"assistant","time":{"created":6000,"firstToken":6500,"streamed":9500,"completed":20000},"model":{"id":"m-b2"},"tokens":{"output":20,"reasoning":5}},{"id":"u_steer","type":"user","time":{"created":5000}},{"id":"a_mid","type":"assistant","time":{"created":3500,"firstToken":3600,"streamed":4100,"completed":4500},"model":{"id":"m-old-step"},"tokens":{"output":10,"reasoning":2}},{"id":"s_after","type":"synthetic","time":{"created":3000}},{"id":"idle_1","type":"idle","time":{"created":2000}},{"id":"u_before","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			want: `{"modelId":"m-b2","durationMs":17000,"outputTokens":37,"speedDurationMs":3500}`,
		},
		{
			name: "non-legacy idle reached with no input after falls back to target created and slices from history start",
			page: `{"data":[{"id":"a_target","type":"assistant","time":{"created":4000,"firstToken":4100,"streamed":5100,"completed":9000},"model":{"id":"m-b2b"},"tokens":{"output":8,"reasoning":2}},{"id":"idle_1","type":"idle","time":{"created":1000}},{"id":"a_old","type":"assistant","time":{"created":600,"firstToken":610,"streamed":710,"completed":800},"model":{"id":"m-old"},"tokens":{"output":3}},{"id":"u_old","type":"user","time":{"created":500}}],"cursor":{"next":""}}`,
			want: `{"modelId":"m-b2b","durationMs":5000,"outputTokens":13,"speedDurationMs":1100}`,
		},
		{
			name: "legacy nearest synthetic input wins",
			page: `{"data":[{"id":"a_target","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":5100,"completed":9000},"model":{"id":"m-legacy"},"tokens":{"output":10,"reasoning":2}},{"id":"s1","type":"synthetic","time":{"created":2000}},{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1510,"streamed":1610,"completed":1800},"model":{"id":"m-a1"},"tokens":{"output":4}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			want: `{"modelId":"m-legacy","durationMs":7000,"outputTokens":12,"speedDurationMs":2000}`,
		},
		{
			name: "idle before prompt disables legacy so input walks past later prompt to first after idle",
			page: `{"data":[{"id":"a_target","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":5100,"completed":9000},"model":{"id":"m-nonlegacy"},"tokens":{"output":10,"reasoning":2}},{"id":"s1","type":"synthetic","time":{"created":2000}},{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1510,"streamed":1610,"completed":1800},"model":{"id":"m-a1"},"tokens":{"output":4}},{"id":"u1","type":"user","time":{"created":1000}},{"id":"idle_0","type":"idle","time":{"created":900}}],"cursor":{"next":""}}`,
			want: `{"modelId":"m-nonlegacy","durationMs":8000,"outputTokens":16,"speedDurationMs":2100}`,
		},
		{
			name: "idle newer than target still disables legacy across full history",
			page: `{"data":[{"id":"idle_new","type":"idle","time":{"created":6000}},{"id":"a_target","type":"assistant","time":{"created":2000,"firstToken":2100,"streamed":3100,"completed":5000},"model":{"id":"m-after"},"tokens":{"output":5,"reasoning":1}},{"id":"u2","type":"user","time":{"created":1500}},{"id":"a_early","type":"assistant","time":{"created":1100,"firstToken":1110,"streamed":1210,"completed":1300},"model":{"id":"m-early"},"tokens":{"output":3}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			want: `{"modelId":"m-after","durationMs":4000,"outputTokens":9,"speedDurationMs":1100}`,
		},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			sessionId := fmt.Sprintf("ses_turn_bound_%d", i)
			seedPagingAgentChat(t, db, sessionId, time.Date(2027, 1, 2, 11, 0, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) {
				f.messagePages = map[string]string{"": c.page}
			})
			entry, err := GetAgentChatEntry(rail, db, checker, sessionId)
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if got := agentChatEntryLastResponseJSON(t, entry); got != c.want {
				t.Fatalf("lastResponse = %s, want %s", got, c.want)
			}
		})
	}
}

func TestGetAgentChatEntryLastResponseTurnStreamWindows(t *testing.T) {
	cases := []struct {
		name string
		page string
		want string
	}{
		{name: "decode window excludes first-token wait", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":6000,"firstToken":7000,"streamed":9000,"completed":9100},"model":{"id":"m-dec"},"tokens":{"output":30,"reasoning":5}},{"id":"s1","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"tokens":{"output":50,"reasoning":10}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-dec","durationMs":8100,"outputTokens":95,"speedDurationMs":4000}`},
		{name: "absent and null firstToken use request window", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":6000,"firstToken":null,"streamed":9000,"completed":9100},"model":{"id":"m-req"},"tokens":{"output":30}},{"id":"s1","type":"assistant","time":{"created":2000,"streamed":5000,"completed":5100},"tokens":{"output":40}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-req","durationMs":8100,"outputTokens":70,"speedDurationMs":6000}`},
		{name: "content absent with positive reasoning not hidden", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h1"},"tokens":{"output":10,"reasoning":100}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h1","durationMs":4100,"outputTokens":110,"speedDurationMs":2000}`},
		{name: "content null with positive reasoning not hidden", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h2"},"tokens":{"output":10,"reasoning":100},"content":null},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h2","durationMs":4100,"outputTokens":110,"speedDurationMs":2000}`},
		{name: "content empty array with positive reasoning hidden", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h3"},"tokens":{"output":10,"reasoning":100},"content":[]},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h3","durationMs":4100,"outputTokens":110,"speedDurationMs":3000}`},
		{name: "equal reasoning text length not hidden", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h4"},"tokens":{"output":10,"reasoning":5},"content":[{"type":"reasoning","text":"abcde"},{"type":"text","text":""}]},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h4","durationMs":4100,"outputTokens":15,"speedDurationMs":2000}`},
		{name: "short reasoning text hidden and text parts ignored", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h5"},"tokens":{"output":10,"reasoning":6},"content":[{"type":"reasoning","text":"abcd"},{"type":"text","text":"lots of non reasoning text that must not count"}]},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h5","durationMs":4100,"outputTokens":16,"speedDurationMs":3000}`},
		{name: "utf16 surrogate pair two units equal reasoning not hidden", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h6"},"tokens":{"output":10,"reasoning":2},"content":[{"type":"reasoning","text":"😀"}]},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h6","durationMs":4100,"outputTokens":12,"speedDurationMs":2000}`},
		{name: "utf16 surrogate pair two units less than three reasoning hidden", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h7"},"tokens":{"output":10,"reasoning":3},"content":[{"type":"reasoning","text":"😀"}]},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h7","durationMs":4100,"outputTokens":13,"speedDurationMs":3000}`},
		{name: "reasoning part missing text counts zero", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":5100},"model":{"id":"m-h8"},"tokens":{"output":5,"reasoning":2},"content":[{"type":"reasoning"}]},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-h8","durationMs":4100,"outputTokens":7,"speedDurationMs":3000}`},
		{name: "burst guard exact 3000 uses decode", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":4000,"completed":4100},"model":{"id":"m-b3000"},"tokens":{"output":3000,"reasoning":0}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-b3000","durationMs":3100,"outputTokens":3000,"speedDurationMs":1000}`},
		{name: "burst guard 3001 over 1000ms uses request", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":4000,"completed":4100},"model":{"id":"m-b3001"},"tokens":{"output":3001,"reasoning":0}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-b3001","durationMs":3100,"outputTokens":3001,"speedDurationMs":2000}`},
		{name: "streamed before firstToken decode zero falls to burst request", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":4500,"streamed":4000,"completed":5100},"model":{"id":"m-z1"},"tokens":{"output":15,"reasoning":5}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-z1","durationMs":4100,"outputTokens":20,"speedDurationMs":2000}`},
		{name: "streamed before created request zero omits speed", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":5000,"streamed":4000,"completed":6000},"model":{"id":"m-z2"},"tokens":{"output":20}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-z2","durationMs":5000,"outputTokens":20}`},
		{name: "missing streamed on earlier turn step suppresses speed", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":2100,"streamed":3100,"completed":3200},"model":{"id":"m-ns"},"tokens":{"output":20}},{"id":"s1","type":"assistant","time":{"created":1500,"completed":1600},"tokens":{"output":10,"reasoning":5}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-ns","durationMs":2200,"outputTokens":35}`},
		{name: "null streamed on earlier turn step suppresses speed", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":2100,"streamed":3100,"completed":3200},"model":{"id":"m-nsn"},"tokens":{"output":20}},{"id":"s1","type":"assistant","time":{"created":1500,"streamed":null,"completed":1600},"tokens":{"output":10}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-nsn","durationMs":2200,"outputTokens":30}`},
		{name: "negative unclamped step tokens sum below zero omits tokens and speed", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":2100,"streamed":3100,"completed":3200},"model":{"id":"m-neg"},"tokens":{"output":5,"reasoning":0}},{"id":"s1","type":"assistant","time":{"created":1200,"firstToken":1250,"streamed":1450,"completed":1500},"tokens":{"output":-10,"reasoning":2}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-neg","durationMs":2200}`},
		{name: "negative output unclamped sum positive emits tokens and speed", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":2100,"streamed":3100,"completed":3200},"model":{"id":"m-unclamp"},"tokens":{"output":10,"reasoning":0}},{"id":"s1","type":"assistant","time":{"created":1200,"firstToken":1250,"streamed":1450,"completed":1500},"tokens":{"output":-5,"reasoning":20}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-unclamp","durationMs":2200,"outputTokens":25,"speedDurationMs":1200}`},
		{name: "incomplete intermediate assistant step counts in turn steps", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":4100,"completed":5000},"model":{"id":"m-inter"},"tokens":{"output":8}},{"id":"s1","type":"assistant","time":{"created":1200,"firstToken":1250,"streamed":2250},"tokens":{"output":7}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`, want: `{"modelId":"m-inter","durationMs":4000,"outputTokens":15,"speedDurationMs":2000}`},
		{name: "duration clamped to zero and no other field omits lastResponse", page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"completed":3000},"model":{"id":"  "},"tokens":{"output":0,"reasoning":0}},{"id":"u1","type":"user","time":{"created":999999}}],"cursor":{"next":""}}`, want: ``},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			sessionId := fmt.Sprintf("ses_turn_window_%d", i)
			seedPagingAgentChat(t, db, sessionId, time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) {
				f.messagePages = map[string]string{"": c.page}
			})
			entry, err := GetAgentChatEntry(rail, db, checker, sessionId)
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if got := agentChatEntryLastResponseJSON(t, entry); got != c.want {
				t.Fatalf("lastResponse = %s, want %s", got, c.want)
			}
		})
	}
}

func TestGetAgentChatEntryLastResponseZeroTimestampsRemainPresent(t *testing.T) {
	cases := []struct {
		name string
		page string
		want string
	}{
		{
			name: "streamed zero is present and contributes zero window without suppressing turn speed",
			page: `{"data":[{"id":"s2","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":5100,"completed":5200},"model":{"id":"m-zero-streamed"},"tokens":{"output":30}},{"id":"s1","type":"assistant","time":{"created":2000,"streamed":0,"completed":2500},"tokens":{"output":10}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			want: `{"modelId":"m-zero-streamed","durationMs":4200,"outputTokens":40,"speedDurationMs":2000}`,
		},
		{
			name: "firstToken zero is present and used in decode window",
			page: `{"data":[{"id":"s2","type":"assistant","time":{"created":2000,"firstToken":0,"streamed":5000,"completed":5100},"model":{"id":"m-zero-ft"},"tokens":{"output":10}},{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			want: `{"modelId":"m-zero-ft","durationMs":4100,"outputTokens":10,"speedDurationMs":5000}`,
		},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			sessionId := fmt.Sprintf("ses_turn_zero_presence_%d", i)
			seedPagingAgentChat(t, db, sessionId, time.Date(2027, 1, 2, 12, 30, 0, 0, time.UTC))
			oc.set(func(f *fakeOpenCode) {
				f.messagePages = map[string]string{"": c.page}
			})
			entry, err := GetAgentChatEntry(rail, db, checker, sessionId)
			if err != nil {
				t.Fatalf("GetAgentChatEntry: %v", err)
			}
			if got := agentChatEntryLastResponseJSON(t, entry); got != c.want {
				t.Fatalf("lastResponse = %s, want %s", got, c.want)
			}
		})
	}
}

func TestGetAgentChatEntryIncrementalLastResponseMatchesUncachedWalk(t *testing.T) {
	cases := []struct {
		tag            string
		pagesV1        map[string]string
		pagesV2        map[string]string
		wantFirstLast  string
		wantFirstUsage string
		wantLast       string
		wantUsage      string
		incrQueries    []string
		fullQueries    []string
		repeats        int
	}{
		{
			tag: "cross_overlap_turn",
			pagesV1: map[string]string{
				"":   `{"data":[{"id":"a2","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":4100,"completed":4200},"model":{"id":"m1"},"tokens":{"input":10,"output":20,"reasoning":5}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1600,"streamed":2100,"completed":2200},"model":{"id":"m1"},"tokens":{"input":10,"output":10,"reasoning":2}}],"cursor":{"next":"p2"}}`,
				"p2": `{"data":[{"id":"u_turn","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			pagesV2: map[string]string{
				"":   `{"data":[{"id":"a3","type":"assistant","time":{"created":5000,"firstToken":5100,"streamed":7100,"completed":7200},"model":{"id":"m2"},"tokens":{"input":10,"output":30}},{"id":"a2","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":4100,"completed":4200},"model":{"id":"m1"},"tokens":{"input":10,"output":20,"reasoning":5}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1600,"streamed":2100,"completed":2200},"model":{"id":"m1"},"tokens":{"input":10,"output":10,"reasoning":2}}],"cursor":{"next":"p2"}}`,
				"p2": `{"data":[{"id":"u_turn","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			wantFirstLast:  `{"modelId":"m1","durationMs":3200,"outputTokens":37,"speedDurationMs":1500}`,
			wantFirstUsage: `{"responses":2,"outputTokens":37,"inputTokens":20,"durationMs":1900}`,
			wantLast:       `{"modelId":"m2","durationMs":6200,"outputTokens":67,"speedDurationMs":3500}`,
			wantUsage:      `{"responses":3,"outputTokens":67,"inputTokens":30,"durationMs":4100}`,
			incrQueries:    []string{""},
			fullQueries:    []string{"", "cursor=p1", "cursor=p2"},
			repeats:        1,
		},
		{
			tag: "idle_only_in_cached_older_page",
			pagesV1: map[string]string{
				"":   `{"data":[{"id":"u_steer","type":"user","time":{"created":2500}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1600,"streamed":2100,"completed":2200},"model":{"id":"m-a1"},"tokens":{"input":5,"output":10,"reasoning":2}},{"id":"u_start","type":"user","time":{"created":1000}}],"cursor":{"next":"p2"}}`,
				"p2": `{"data":[{"id":"idle_old","type":"idle","time":{"created":500}},{"id":"u_old","type":"user","time":{"created":100}}],"cursor":{"next":""}}`,
			},
			pagesV2: map[string]string{
				"":   `{"data":[{"id":"a2","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":5100,"completed":5200},"model":{"id":"m-idle-cached"},"tokens":{"input":6,"output":20,"reasoning":5}},{"id":"u_steer","type":"user","time":{"created":2500}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1600,"streamed":2100,"completed":2200},"model":{"id":"m-a1"},"tokens":{"input":5,"output":10,"reasoning":2}},{"id":"u_start","type":"user","time":{"created":1000}}],"cursor":{"next":"p2"}}`,
				"p2": `{"data":[{"id":"idle_old","type":"idle","time":{"created":500}},{"id":"u_old","type":"user","time":{"created":100}}],"cursor":{"next":""}}`,
			},
			wantFirstLast:  `{"modelId":"m-a1","durationMs":1200,"outputTokens":12,"speedDurationMs":500}`,
			wantFirstUsage: `{"responses":1,"outputTokens":12,"inputTokens":5,"durationMs":700}`,
			wantLast:       `{"modelId":"m-idle-cached","durationMs":4200,"outputTokens":37,"speedDurationMs":2500}`,
			wantUsage:      `{"responses":2,"outputTokens":37,"inputTokens":11,"durationMs":2900}`,
			incrQueries:    []string{""},
			fullQueries:    []string{"", "cursor=p1", "cursor=p2"},
			repeats:        1,
		},
		{
			tag: "idle_arrives_on_newer_page",
			pagesV1: map[string]string{
				"":   `{"data":[{"id":"a1","type":"assistant","time":{"created":2100,"firstToken":2200,"streamed":2500,"completed":2600},"model":{"id":"m-a1"},"tokens":{"input":4,"output":10,"reasoning":1}}],"cursor":{"next":"p2"}}`,
				"p2": `{"data":[{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			pagesV2: map[string]string{
				"":   `{"data":[{"id":"a_target","type":"assistant","time":{"created":3000,"firstToken":3100,"streamed":5100,"completed":5200},"model":{"id":"m-idle-arrive"},"tokens":{"input":8,"output":20,"reasoning":5}},{"id":"idle_new","type":"idle","time":{"created":2700}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"a1","type":"assistant","time":{"created":2100,"firstToken":2200,"streamed":2500,"completed":2600},"model":{"id":"m-a1"},"tokens":{"input":4,"output":10,"reasoning":1}}],"cursor":{"next":"p2"}}`,
				"p2": `{"data":[{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			wantFirstLast:  `{"modelId":"m-a1","durationMs":1600,"outputTokens":11,"speedDurationMs":300}`,
			wantFirstUsage: `{"responses":1,"outputTokens":11,"inputTokens":4,"durationMs":500}`,
			wantLast:       `{"modelId":"m-idle-arrive","durationMs":2200,"outputTokens":36,"speedDurationMs":2300}`,
			wantUsage:      `{"responses":2,"outputTokens":36,"inputTokens":12,"durationMs":2700}`,
			incrQueries:    []string{"", "cursor=p1"},
			fullQueries:    []string{"", "cursor=p1", "cursor=p2"},
			repeats:        1,
		},
		{
			tag: "in_flight_step_completes_once",
			pagesV1: map[string]string{
				"":   `{"data":[{"id":"a_inflight","type":"assistant","time":{"created":3000},"model":{"id":"m-flight"},"tokens":{"output":5}},{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1600,"streamed":2600,"completed":2700},"model":{"id":"m-old"},"tokens":{"input":3,"output":10}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			pagesV2: map[string]string{
				"":   `{"data":[{"id":"a_inflight","type":"assistant","time":{"created":3000,"firstToken":3200,"streamed":4700,"completed":4800},"model":{"id":"m-flight"},"tokens":{"input":7,"output":50}},{"id":"a1","type":"assistant","time":{"created":1500,"firstToken":1600,"streamed":2600,"completed":2700},"model":{"id":"m-old"},"tokens":{"input":3,"output":10}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"u1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			wantFirstLast:  `{"modelId":"m-old","durationMs":1700,"outputTokens":10,"speedDurationMs":1000}`,
			wantFirstUsage: `{"responses":1,"outputTokens":10,"inputTokens":3,"durationMs":1200}`,
			wantLast:       `{"modelId":"m-flight","durationMs":3800,"outputTokens":60,"speedDurationMs":2500}`,
			wantUsage:      `{"responses":2,"outputTokens":60,"inputTokens":10,"durationMs":3000}`,
			incrQueries:    []string{""},
			fullQueries:    []string{"", "cursor=p1"},
			repeats:        2,
		},
		{
			tag: "tied_and_non_monotonic_created",
			pagesV1: map[string]string{
				"":   `{"data":[{"id":"u_same","type":"user","time":{"created":5000}},{"id":"a_prev","type":"assistant","time":{"created":2000,"firstToken":2100,"streamed":3100,"completed":3200},"model":{"id":"m-t0"},"tokens":{"input":2,"output":4}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"u_p1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			pagesV2: map[string]string{
				"":   `{"data":[{"id":"a_target","type":"assistant","time":{"created":5000,"firstToken":5100,"streamed":6100,"completed":6500},"model":{"id":"m-tie"},"tokens":{"input":3,"output":20}},{"id":"s_same","type":"synthetic","time":{"created":4000}}],"cursor":{"next":"p1"}}`,
				"p1": `{"data":[{"id":"u_same","type":"user","time":{"created":5000}},{"id":"a_prev","type":"assistant","time":{"created":2000,"firstToken":2100,"streamed":3100,"completed":3200},"model":{"id":"m-t0"},"tokens":{"input":2,"output":4}}],"cursor":{"next":"p2"}}`,
				"p2": `{"data":[{"id":"u_p1","type":"user","time":{"created":1000}}],"cursor":{"next":""}}`,
			},
			wantFirstLast:  `{"modelId":"m-t0","durationMs":2200,"outputTokens":4,"speedDurationMs":1000}`,
			wantFirstUsage: `{"responses":1,"outputTokens":4,"inputTokens":2,"durationMs":1200}`,
			wantLast:       `{"modelId":"m-tie","durationMs":2500,"outputTokens":20,"speedDurationMs":1000}`,
			wantUsage:      `{"responses":2,"outputTokens":24,"inputTokens":5,"durationMs":2700}`,
			incrQueries:    []string{"", "cursor=p1"},
			fullQueries:    []string{"", "cursor=p1", "cursor=p2"},
			repeats:        3,
		},
	}
	for _, c := range cases {
		t.Run(c.tag, func(t *testing.T) {
			rail, db, _, checker, oc := newSessionStatusFixture(t)
			incrID := "ses_ti_" + c.tag + "_incr"
			fullID := "ses_ti_" + c.tag + "_full"
			seedPagingAgentChat(t, db, incrID, time.Date(2027, 1, 2, 13, 0, 0, 0, time.UTC))
			seedPagingAgentChat(t, db, fullID, time.Date(2027, 1, 2, 13, 1, 0, 0, time.UTC))
			now := time.Date(2027, 1, 2, 14, 0, 0, 0, time.UTC)
			fixAgentChatFooterClock(t, &now)
			oc.set(func(f *fakeOpenCode) {
				f.contextUsageBody = `{"data":{"estimatedTotal":100,"window":{"limit":1000}}}`
				f.messagePages = c.pagesV1
			})

			first, err := GetAgentChatEntry(rail, db, checker, incrID)
			if err != nil {
				t.Fatalf("first GetAgentChatEntry: %v", err)
			}
			if got := agentChatEntryLastResponseJSON(t, first); got != c.wantFirstLast {
				t.Fatalf("first lastResponse = %s, want %s", got, c.wantFirstLast)
			}
			if got := agentChatEntrySessionUsageJSON(t, first); got != c.wantFirstUsage {
				t.Fatalf("first sessionUsage = %s, want %s", got, c.wantFirstUsage)
			}

			oc.set(func(f *fakeOpenCode) { f.messagePages = c.pagesV2 })
			now = now.Add(31 * time.Second)
			oc.resetRequests()
			incr, err := GetAgentChatEntry(rail, db, checker, incrID)
			if err != nil {
				t.Fatalf("incremental GetAgentChatEntry: %v", err)
			}
			assertTurnMessageQueries(t, oc, c.incrQueries)
			if got := agentChatEntryLastResponseJSON(t, incr); got != c.wantLast {
				t.Fatalf("incremental lastResponse = %s, want %s", got, c.wantLast)
			}
			if got := agentChatEntrySessionUsageJSON(t, incr); got != c.wantUsage {
				t.Fatalf("incremental sessionUsage = %s, want %s", got, c.wantUsage)
			}

			oc.resetRequests()
			full, err := GetAgentChatEntry(rail, db, checker, fullID)
			if err != nil {
				t.Fatalf("uncached full GetAgentChatEntry: %v", err)
			}
			assertTurnMessageQueries(t, oc, c.fullQueries)
			if got := agentChatEntryLastResponseJSON(t, full); got != c.wantLast {
				t.Fatalf("uncached full lastResponse = %s, want %s", got, c.wantLast)
			}
			if got := agentChatEntrySessionUsageJSON(t, full); got != c.wantUsage {
				t.Fatalf("uncached full sessionUsage = %s, want %s", got, c.wantUsage)
			}

			for r := 0; r < c.repeats; r++ {
				now = now.Add(31 * time.Second)
				oc.resetRequests()
				repeat, err := GetAgentChatEntry(rail, db, checker, incrID)
				if err != nil {
					t.Fatalf("repeat %d GetAgentChatEntry: %v", r, err)
				}
				assertTurnMessageQueries(t, oc, []string{""})
				if got := agentChatEntryLastResponseJSON(t, repeat); got != c.wantLast {
					t.Fatalf("repeat %d lastResponse = %s, want %s", r, got, c.wantLast)
				}
				if got := agentChatEntrySessionUsageJSON(t, repeat); got != c.wantUsage {
					t.Fatalf("repeat %d sessionUsage = %s, want %s", r, got, c.wantUsage)
				}
			}
		})
	}
}

func assertTurnMessageQueries(t *testing.T, oc *fakeOpenCode, want []string) {
	t.Helper()
	requests := lastResponseMessageRequests(oc)
	if len(requests) != len(want) {
		t.Fatalf("message requests = %+v, want queries %v", requests, want)
	}
	for i, req := range requests {
		if req.Query != want[i] {
			t.Fatalf("message request %d query = %q, want %q (all %v)", i, req.Query, want[i], requests)
		}
	}
}

func TestGetAgentChatEntryPartialWalkFallbackDeduplicatesRepeatedMessageIDs(t *testing.T) {
	rail, db, _, checker, _ := newSessionStatusFixture(t)
	sessionId := "ses_last_response_turn_partial_dup"
	seedPagingAgentChat(t, db, sessionId, time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC))
	step := `{"id":"a2","type":"assistant","time":{"created":2000,"firstToken":3000,"streamed":5000,"completed":6000},"model":{"id":"m-dup"},"tokens":{"input":7,"output":40,"reasoning":20}}`
	pages := map[string]string{
		"":   `{"data":[` + step + `],"cursor":{"next":"p2"}}`,
		"p2": `{"data":[` + step + `],"cursor":{"next":"p3"}}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/context/usage"):
			_, _ = w.Write([]byte(`{"data":{"estimatedTotal":172738,"window":{"limit":1000000}}}`))
		case strings.HasPrefix(r.URL.Path, "/api/session/") && strings.HasSuffix(r.URL.Path, "/message"):
			cursor := r.URL.Query().Get("cursor")
			if cursor == "p3" {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			body, ok := pages[cursor]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(body))
		case r.URL.Path == "/api/session":
			_, _ = w.Write([]byte(`{"data":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	writeServiceFile(t, os.Getenv("HOME"), srv.URL, "secret-pass")

	entry, err := GetAgentChatEntry(rail, db, checker, sessionId)
	if err != nil {
		t.Fatalf("GetAgentChatEntry: %v", err)
	}
	if entry.ContextUsage == nil || entry.ContextUsage.UsedTokens != 172738 || entry.ContextUsageError {
		t.Fatalf("contextUsage = %+v error=%v, want 172738/1000000 without error", entry.ContextUsage, entry.ContextUsageError)
	}
	if !entry.SessionUsageError || entry.SessionUsage != nil {
		t.Fatalf("sessionUsage = %+v error=%v, want absent with sessionUsageError", entry.SessionUsage, entry.SessionUsageError)
	}
	wantLast := `{"modelId":"m-dup","durationMs":4000,"outputTokens":60,"speedDurationMs":2000}`
	if got := agentChatEntryLastResponseJSON(t, entry); got != wantLast {
		t.Fatalf("partial lastResponse = %s, want %s", got, wantLast)
	}
}
