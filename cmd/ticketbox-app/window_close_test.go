// Seam: desktop app window close policy — pure Go close-request decision invoked by the native window delegate.
package main

import "testing"

func TestShouldCloseWindowMiniaturizesAndRefusesClose(t *testing.T) {
	calls := 0
	quitCalled := false
	setQuitHook(func() { quitCalled = true })
	defer setQuitHook(nil)
	proceed := shouldCloseWindow(func() { calls++ })
	if calls != 1 {
		t.Fatalf("miniaturize callback calls = %d, want 1", calls)
	}
	if proceed {
		t.Fatal("shouldCloseWindow() = true, want false (native close must not proceed)")
	}
	if quitCalled {
		t.Fatal("shouldCloseWindow() invoked quit hook, want quit hook not invoked")
	}
}
