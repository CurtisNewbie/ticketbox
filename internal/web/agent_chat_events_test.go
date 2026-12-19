// Seam: web HTTP handlers — GET /ticket/events agent-chat SSE frames through the miso gin router over
// real HTTP requests.
package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func nextTicketEvent(t *testing.T, sub *ticketSubscriber) (string, string) {
	t.Helper()
	timeout := time.After(2 * time.Second)
	event := ""
	data := ""
	for {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatal("SSE stream closed before expected event")
			}
			switch {
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			case line == "" && data != "":
				return event, data
			}
		case <-timeout:
			t.Fatal("timed out waiting for SSE event")
		}
	}
}

func TestTicketEventsEmitsAgentChatDeltaAndRefresh(t *testing.T) {
	prepare(t)
	srv := newTicketServer(t)
	sub := openTicketEvents(t, srv.URL)

	ticket.NotifyAgentChatDelta("ses_a", "msg_1", 0, "Hel")
	ticket.NotifyAgentChatDelta("ses_a", "msg_1", 1, "lo")
	ticket.NotifyAgentChatRefresh("ses_a")

	event, data := nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat {
		t.Fatalf("first event = %q, want %q", event, ticket.EventAgentChat)
	}
	var delta struct {
		SessionId          string  `json:"sessionId"`
		Type               string  `json:"type"`
		AssistantMessageId string  `json:"assistantMessageId"`
		Ordinal            *int    `json:"ordinal"`
		Delta              *string `json:"delta"`
	}
	if err := json.Unmarshal([]byte(data), &delta); err != nil {
		t.Fatalf("decode delta %q: %v", data, err)
	}
	if delta.SessionId != "ses_a" || delta.Type != "delta" || delta.AssistantMessageId != "msg_1" ||
		delta.Ordinal == nil || *delta.Ordinal != 0 || delta.Delta == nil || *delta.Delta != "Hel" {
		t.Fatalf("delta payload = %s, want ses_a delta msg_1 ordinal 0 Hel", data)
	}
	var deltaKeys map[string]any
	if err := json.Unmarshal([]byte(data), &deltaKeys); err != nil {
		t.Fatalf("decode delta keys %q: %v", data, err)
	}
	if len(deltaKeys) != 5 {
		t.Fatalf("delta keys = %v, want exactly sessionId, type, assistantMessageId, ordinal, delta", deltaKeys)
	}

	event, data = nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat {
		t.Fatalf("second event = %q, want %q", event, ticket.EventAgentChat)
	}
	if !strings.Contains(data, `"ordinal":1`) || !strings.Contains(data, `"delta":"lo"`) {
		t.Fatalf("second delta payload = %s, want ordinal 1 lo", data)
	}

	event, data = nextTicketEvent(t, sub)
	if event != ticket.EventAgentChat {
		t.Fatalf("third event = %q, want %q", event, ticket.EventAgentChat)
	}
	var refresh map[string]any
	if err := json.Unmarshal([]byte(data), &refresh); err != nil {
		t.Fatalf("decode refresh %q: %v", data, err)
	}
	if len(refresh) != 2 || refresh["sessionId"] != "ses_a" || refresh["type"] != "refresh" {
		t.Fatalf("refresh payload = %s, want only sessionId ses_a and type refresh", data)
	}
}
