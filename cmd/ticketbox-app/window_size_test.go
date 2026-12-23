// Seam: desktop app window size persistence — pure Go file path, JSON, validation, fallback, atomic save and exit-save hook behavior.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowSizePath(t *testing.T) {
	home := t.TempDir()
	got := windowSizePath(home)
	want := filepath.Join(home, ".ticketbox", "window.json")
	if got != want {
		t.Fatalf("windowSizePath(%q) = %q, want %q", home, got, want)
	}
}

func TestSaveLoadWindowSizeRoundTrip(t *testing.T) {
	path := windowSizePath(t.TempDir())
	want := windowSize{Width: 1030, Height: 720}
	if err := saveWindowSize(path, want); err != nil {
		t.Fatalf("saveWindowSize() error = %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", path, err)
	}
	var fields map[string]int
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("saved JSON %q is invalid: %v", raw, err)
	}
	if len(fields) != 2 || fields["width"] != 1030 || fields["height"] != 720 {
		t.Fatalf("saved JSON %q = %v, want only width=1030 height=720", raw, fields)
	}
	got := loadWindowSize(path, 2000, 1200)
	if got != want {
		t.Fatalf("loadWindowSize() = %+v, want %+v", got, want)
	}
}

func TestLoadWindowSizeMissingFileFallsBackToDefault(t *testing.T) {
	path := windowSizePath(t.TempDir())
	got := loadWindowSize(path, 2000, 1200)
	if got != defaultWindowSize {
		t.Fatalf("loadWindowSize(missing) = %+v, want default %+v", got, defaultWindowSize)
	}
}

func TestLoadWindowSizeMalformedJSONFallsBackToDefault(t *testing.T) {
	cases := map[string]string{
		"truncated":     `{"width": 900,`,
		"not object":    `[900, 700]`,
		"float width":   `{"width": 900.5, "height": 700}`,
		"missing field": `{"width": 900}`,
		"string field":  `{"width": "900", "height": 700}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			path := windowSizePath(t.TempDir())
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			got := loadWindowSize(path, 2000, 1200)
			if got != defaultWindowSize {
				t.Fatalf("loadWindowSize(%q) = %+v, want default %+v", body, got, defaultWindowSize)
			}
		})
	}
}

func TestLoadWindowSizeUndersizedFallsBackToDefault(t *testing.T) {
	cases := map[string]windowSize{
		"zero width":       {Width: 0, Height: 800},
		"zero height":      {Width: 800, Height: 0},
		"negative width":   {Width: -100, Height: 800},
		"width below min":  {Width: 199, Height: 800},
		"height below min": {Width: 800, Height: 199},
	}
	for name, size := range cases {
		t.Run(name, func(t *testing.T) {
			path := windowSizePath(t.TempDir())
			if err := saveWindowSize(path, size); err != nil {
				t.Fatal(err)
			}
			got := loadWindowSize(path, 2000, 1200)
			if got != defaultWindowSize {
				t.Fatalf("loadWindowSize(%+v) = %+v, want default %+v", size, got, defaultWindowSize)
			}
		})
	}
	path := windowSizePath(t.TempDir())
	edge := windowSize{Width: 200, Height: 200}
	if err := saveWindowSize(path, edge); err != nil {
		t.Fatal(err)
	}
	if got := loadWindowSize(path, 2000, 1200); got != edge {
		t.Fatalf("loadWindowSize(200x200) = %+v, want %+v", got, edge)
	}
}

func TestLoadWindowSizeOversizedForScreenFallsBackToDefault(t *testing.T) {
	cases := map[string]windowSize{
		"wider than screen":  {Width: 1441, Height: 800},
		"taller than screen": {Width: 1200, Height: 876},
	}
	for name, size := range cases {
		t.Run(name, func(t *testing.T) {
			path := windowSizePath(t.TempDir())
			if err := saveWindowSize(path, size); err != nil {
				t.Fatal(err)
			}
			got := loadWindowSize(path, 1440, 875)
			if got != defaultWindowSize {
				t.Fatalf("loadWindowSize(%+v, screen 1440x875) = %+v, want default %+v", size, got, defaultWindowSize)
			}
		})
	}
	path := windowSizePath(t.TempDir())
	edge := windowSize{Width: 1440, Height: 875}
	if err := saveWindowSize(path, edge); err != nil {
		t.Fatal(err)
	}
	if got := loadWindowSize(path, 1440, 875); got != edge {
		t.Fatalf("loadWindowSize(exact screen fit) = %+v, want %+v", got, edge)
	}
}

func TestLoadWindowSizeUnreadablePathFallsBackToDefault(t *testing.T) {
	path := windowSizePath(t.TempDir())
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	got := loadWindowSize(path, 2000, 1200)
	if got != defaultWindowSize {
		t.Fatalf("loadWindowSize(directory at path) = %+v, want default %+v", got, defaultWindowSize)
	}
}

func TestSaveWindowSizeAtomicReplace(t *testing.T) {
	path := windowSizePath(t.TempDir())
	if err := saveWindowSize(path, windowSize{Width: 900, Height: 700}); err != nil {
		t.Fatal(err)
	}
	want := windowSize{Width: 1100, Height: 750}
	if err := saveWindowSize(path, want); err != nil {
		t.Fatal(err)
	}
	got := loadWindowSize(path, 2000, 1200)
	if got != want {
		t.Fatalf("loadWindowSize(after replace) = %+v, want %+v", got, want)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if len(names) != 1 || names[0] != "window.json" {
		t.Fatalf("data dir entries = %v, want only [window.json]", names)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("window.json permissions = %o, want 600", info.Mode().Perm())
	}
}

func TestInvokeWindowExitSaveCallsRegisteredHook(t *testing.T) {
	invokeWindowExitSave()
	calls := 0
	setWindowExitSave(func() { calls++ })
	t.Cleanup(func() { setWindowExitSave(nil) })
	invokeWindowExitSave()
	if calls != 1 {
		t.Fatalf("invokeWindowExitSave() calls = %d, want 1", calls)
	}
	setWindowExitSave(nil)
	invokeWindowExitSave()
	if calls != 1 {
		t.Fatalf("invokeWindowExitSave() after clear calls = %d, want 1", calls)
	}
}

func TestSaveWindowSizeWriteFailureReturnsError(t *testing.T) {
	homeFile := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(homeFile, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := windowSizePath(homeFile)
	if err := saveWindowSize(path, windowSize{Width: 900, Height: 700}); err == nil {
		t.Fatal("saveWindowSize() error = nil, want error")
	}
}
