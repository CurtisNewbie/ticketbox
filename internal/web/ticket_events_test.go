// Seam: web HTTP handlers — GET /ticket/events and Ticket mutation endpoints through the miso gin
// router over real HTTP requests.
package web

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

type ticketSubscriber struct {
	resp   *http.Response
	cancel context.CancelFunc
	lines  chan string
	done   chan struct{}
	once   sync.Once
}

func openTicketEvents(t *testing.T, baseURL string) *ticketSubscriber {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/ticket/events", nil)
	if err != nil {
		cancel()
		t.Fatalf("build events request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		t.Fatalf("GET /ticket/events: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()
		t.Fatalf("GET /ticket/events status = %d, body %q, want 200", resp.StatusCode, string(body))
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		resp.Body.Close()
		cancel()
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}

	sub := &ticketSubscriber{
		resp:   resp,
		cancel: cancel,
		lines:  make(chan string, 32),
		done:   make(chan struct{}),
	}
	go func() {
		defer close(sub.done)
		defer close(sub.lines)
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			select {
			case sub.lines <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	t.Cleanup(sub.close)
	return sub
}

func (s *ticketSubscriber) close() {
	s.once.Do(func() {
		s.cancel()
		_ = s.resp.Body.Close()
		<-s.done
	})
}

func assertNoTicketEvent(t *testing.T, sub *ticketSubscriber, wait time.Duration) {
	t.Helper()
	select {
	case line, ok := <-sub.lines:
		if !ok {
			t.Fatal("SSE stream closed unexpectedly")
		}
		t.Fatalf("unexpected SSE line: %q", line)
	case <-time.After(wait):
	}
}

func expectTicketsChanged(t *testing.T, sub *ticketSubscriber) {
	t.Helper()
	const wantEvent = "tickets-changed"
	timeout := time.After(2 * time.Second)
	event := ""
	data := ""
	for {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatal("SSE stream closed before tickets-changed event")
			}
			switch {
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			case line == "" && data != "":
				if event != wantEvent {
					t.Fatalf("event = %q, want %q", event, wantEvent)
				}
				return
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s event", wantEvent)
		}
	}
}

func postHTTP(t *testing.T, baseURL, path, body string) (int, []byte) {
	t.Helper()
	res, err := http.Post(baseURL+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read POST %s response: %v", path, err)
	}
	return res.StatusCode, raw
}

func postExpectResult(t *testing.T, baseURL, path, body string) miso.GnResp[any] {
	t.Helper()
	status, raw := postHTTP(t, baseURL, path, body)
	if status != http.StatusOK {
		t.Fatalf("POST %s status = %d, body %q, want 200", path, status, string(raw))
	}
	var resp miso.GnResp[any]
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode POST %s response %q: %v", path, string(raw), err)
	}
	return resp
}

func postExpectOK(t *testing.T, baseURL, path, body string) {
	t.Helper()
	resp := postExpectResult(t, baseURL, path, body)
	if resp.Error {
		t.Fatalf("POST %s error response: code %q msg %q", path, resp.ErrorCode, resp.Msg)
	}
}

func postExpectError(t *testing.T, baseURL, path, body string) {
	t.Helper()
	resp := postExpectResult(t, baseURL, path, body)
	if !resp.Error {
		t.Fatalf("POST %s error = false, want error response", path)
	}
}

func newTicketServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(newRouter())
	srv.Config.ConnState = func(conn net.Conn, state http.ConnState) {
		if state != http.StateNew {
			return
		}
		if tcp, ok := conn.(*net.TCPConn); ok {
			_ = tcp.SetWriteBuffer(4096)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

func createTicketViaHTTP(t *testing.T, baseURL, status string) ticket.Entry {
	t.Helper()
	home := ensureWebHomeOption(t, "ticketbox")
	body := fmt.Sprintf(`{"title":"t","home":%q,"description":"d","status":%q}`, home, status)
	statusCode, raw := postHTTP(t, baseURL, "/ticket/create", body)
	if statusCode != http.StatusOK {
		t.Fatalf("POST /ticket/create status = %d, body %q, want 200", statusCode, string(raw))
	}
	var resp miso.GnResp[ticket.Entry]
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode create response %q: %v", string(raw), err)
	}
	if resp.Error {
		t.Fatalf("create ticket error response: code %q msg %q", resp.ErrorCode, resp.Msg)
	}
	return resp.Data
}

func TestTicketEventsOpensStreamAndDeliversOnCreate(t *testing.T) {
	prepare(t)
	home := ensureWebHomeOption(t, "ticketbox")
	srv := newTicketServer(t)

	sub := openTicketEvents(t, srv.URL)
	assertNoTicketEvent(t, sub, 100*time.Millisecond)
	postExpectError(t, srv.URL, "/ticket/create", fmt.Sprintf(`{"title":"Space","home":%q,"description":"The box lists tickets.","status":"done"}`, home))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/create", fmt.Sprintf(`{"title":"Ship the box","home":%q,"description":"The box lists tickets.","status":"ready"}`, home))
	expectTicketsChanged(t, sub)
	assertNoTicketEvent(t, sub, 50*time.Millisecond)
}

func TestTicketEventsDeliversToEverySubscriber(t *testing.T) {
	prepare(t)
	home := ensureWebHomeOption(t, "ticketbox")
	srv := newTicketServer(t)

	first := openTicketEvents(t, srv.URL)
	second := openTicketEvents(t, srv.URL)
	postExpectOK(t, srv.URL, "/ticket/create", fmt.Sprintf(`{"title":"Ship the box","home":%q,"description":"The box lists tickets.","status":"ready"}`, home))
	expectTicketsChanged(t, first)
	expectTicketsChanged(t, second)
}

func TestTicketEventsStopsOnDisconnect(t *testing.T) {
	prepare(t)
	srv := httptest.NewServer(newRouter())

	baseline := ticket.TicketChangeSubscriberCount()
	sub := openTicketEvents(t, srv.URL)
	if got := ticket.TicketChangeSubscriberCount(); got != baseline+1 {
		t.Fatalf("subscriber count while connected = %d, want %d", got, baseline+1)
	}
	sub.cancel()
	_ = sub.resp.Body.Close()

	closed := make(chan struct{})
	go func() {
		srv.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("SSE handler stayed open after client disconnect")
	}
	if got := ticket.TicketChangeSubscriberCount(); got != baseline {
		t.Fatalf("subscriber count after disconnect = %d, want %d", got, baseline)
	}
}

func TestTicketEventsSlowSubscriberDoesNotBlockMutation(t *testing.T) {
	prepare(t)
	srv := newTicketServer(t)

	seeded := createTicketViaHTTP(t, srv.URL, ticket.StatusDraft)
	addr := strings.TrimPrefix(srv.URL, "http://")
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if tcp, ok := conn.(*net.TCPConn); ok {
		if err := tcp.SetReadBuffer(1024); err != nil {
			t.Fatalf("set read buffer: %v", err)
		}
	}
	if _, err := fmt.Fprintf(conn, "GET /ticket/events HTTP/1.1\r\nHost: %s\r\nConnection: keep-alive\r\n\r\n", addr); err != nil {
		t.Fatalf("write events request: %v", err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), &http.Request{Method: http.MethodGet})
	if err != nil {
		t.Fatalf("read events headers: %v", err)
	}
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("events response = %d %q, want text/event-stream", resp.StatusCode, resp.Header.Get("Content-Type"))
	}

	client := srv.Client()
	client.Timeout = 2 * time.Second
	body := fmt.Sprintf(`{"id":%q,"title":"t","home":"ticketbox","description":"d"}`, seeded.RecordId)
	for i := 0; i < 600; i++ {
		res, err := client.Post(srv.URL+"/ticket/update", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("mutation %d blocked by slow subscriber: %v", i, err)
		}
		_, _ = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("mutation %d status = %d, want 200", i, res.StatusCode)
		}
	}
}

func TestTicketEventsDeliversOnUpdateOnlyWhenSuccessful(t *testing.T) {
	prepare(t)
	home := ensureWebHomeOption(t, "ticketbox")
	portal := ensureWebHomeOption(t, "portal")
	srv := newTicketServer(t)

	seeded := createTicketViaHTTP(t, srv.URL, ticket.StatusDraft)
	sub := openTicketEvents(t, srv.URL)
	postExpectError(t, srv.URL, "/ticket/update", fmt.Sprintf(`{"id":%q,"title":"   ","home":%q,"description":"d"}`, seeded.RecordId, home))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/update", fmt.Sprintf(`{"id":%q,"title":"Edited","home":%q,"description":"d"}`, seeded.RecordId, portal))
	expectTicketsChanged(t, sub)
}

func TestTicketEventsDeliversOnStatusOnlyWhenSuccessful(t *testing.T) {
	prepare(t)
	srv := newTicketServer(t)

	seeded := createTicketViaHTTP(t, srv.URL, ticket.StatusDraft)
	sub := openTicketEvents(t, srv.URL)
	postExpectError(t, srv.URL, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"done"}`, seeded.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"ready"}`, seeded.RecordId))
	expectTicketsChanged(t, sub)
}

func TestTicketEventsDeliversOnDeleteAndRestoreOnlyWhenRowChanges(t *testing.T) {
	prepare(t)
	srv := newTicketServer(t)

	live := createTicketViaHTTP(t, srv.URL, ticket.StatusReady)
	unflagged := createTicketViaHTTP(t, srv.URL, ticket.StatusDraft)
	flagged := createTicketViaHTTP(t, srv.URL, ticket.StatusDraft)
	postExpectOK(t, srv.URL, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, flagged.RecordId))

	sub := openTicketEvents(t, srv.URL)
	postExpectError(t, srv.URL, "/ticket/delete", `{"id":"424242"}`)
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, live.RecordId))
	expectTicketsChanged(t, sub)
	postExpectOK(t, srv.URL, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, live.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectError(t, srv.URL, "/ticket/restore", `{"id":"424242"}`)
	assertNoTicketEvent(t, sub, 100*time.Millisecond)
	postExpectOK(t, srv.URL, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, unflagged.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, live.RecordId))
	expectTicketsChanged(t, sub)
	postExpectOK(t, srv.URL, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, live.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, flagged.RecordId))
	expectTicketsChanged(t, sub)
	postExpectOK(t, srv.URL, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, flagged.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)
}

func TestTicketEventsDeliversOnCommentOnlyWhenSuccessful(t *testing.T) {
	prepare(t)
	srv := newTicketServer(t)

	seeded := createTicketViaHTTP(t, srv.URL, ticket.StatusDraft)
	sub := openTicketEvents(t, srv.URL)
	postExpectError(t, srv.URL, "/ticket/comment", fmt.Sprintf(`{"id":%q,"content":"   "}`, seeded.RecordId))
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/comment", fmt.Sprintf(`{"id":%q,"content":"note"}`, seeded.RecordId))
	expectTicketsChanged(t, sub)
}
