// Seam: desktop app web-view file picker — child-process main-thread probe creates the real
// web view, runs the shared picker setup, and asserts the retained UI delegate handles the
// WebKit open-panel callback.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	filePickerProbeEnv     = "TICKETBOX_FILE_PICKER_PROBE"
	filePickerProbeReady   = "filepicker_ready=1"
	filePickerProbeMissing = "filepicker_ready=0"
	filePickerProbeTimeout = 30 * time.Second
)

func TestMain(m *testing.M) {
	if os.Getenv(filePickerProbeEnv) == "1" {
		os.Exit(runFilePickerProbe())
	}
	os.Exit(m.Run())
}

func runFilePickerProbe() int {
	runtime.LockOSThread()
	pool := createAutoreleasePool()
	w := newAppWebView()
	drainAutoreleasePool(pool)
	ready := filePickerDelegateReady(w.Window())
	w.Destroy()
	if !ready {
		fmt.Println(filePickerProbeMissing)
		return 1
	}
	fmt.Println(filePickerProbeReady)
	return 0
}

func TestWebViewFilePickerDelegateRetained(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), filePickerProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), filePickerProbeEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("file picker probe failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), filePickerProbeReady) {
		t.Fatalf("file picker probe reported missing delegate:\n%s", out)
	}
}
