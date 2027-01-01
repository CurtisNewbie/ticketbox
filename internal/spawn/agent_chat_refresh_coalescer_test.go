package spawn

import (
	"testing"
	"time"
)

// Seam: server Agent Chat refresh coalescer event output.
func TestAgentChatRefreshCoalescerSlidesWindowToNewestEvent(t *testing.T) {
	emitted := make(chan string, 8)
	coalescer := newAgentChatRefreshCoalescer(400*time.Millisecond, func(sessionId string) {
		emitted <- sessionId
	})
	defer coalescer.stop()

	coalescer.notify("ses_a")
	if got := <-emitted; got != "ses_a" {
		t.Fatalf("leading event = %q, want ses_a", got)
	}
	time.Sleep(150 * time.Millisecond)
	coalescer.notify("ses_a")
	time.Sleep(150 * time.Millisecond)
	coalescer.notify("ses_a")

	select {
	case extra := <-emitted:
		t.Fatalf("unexpected refresh %q before the window ended after the newest event", extra)
	case <-time.After(100 * time.Millisecond):
	}
	select {
	case trailing := <-emitted:
		if trailing != "ses_a" {
			t.Fatalf("trailing event = %q, want ses_a", trailing)
		}
	case <-time.After(800 * time.Millisecond):
		t.Fatal("timed out waiting for trailing refresh")
	}
	select {
	case extra := <-emitted:
		t.Fatalf("unexpected extra refresh %q after trailing", extra)
	case <-time.After(200 * time.Millisecond):
	}
}
