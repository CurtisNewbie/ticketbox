package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	defaultWindowWidth  = 1200
	defaultWindowHeight = 800
	minWindowWidth      = 200
	minWindowHeight     = 200
)

type windowSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

var defaultWindowSize = windowSize{Width: defaultWindowWidth, Height: defaultWindowHeight}

var (
	windowExitMu   sync.Mutex
	windowExitSave func()
)

func windowSizePath(home string) string {
	return filepath.Join(home, ".ticketbox", "window.json")
}

func loadWindowSize(path string, screenWidth, screenHeight int) windowSize {
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultWindowSize
	}
	var size windowSize
	if err := json.Unmarshal(data, &size); err != nil {
		return defaultWindowSize
	}
	if !usableWindowSize(size, screenWidth, screenHeight) {
		return defaultWindowSize
	}
	return size
}

func usableWindowSize(size windowSize, screenWidth, screenHeight int) bool {
	return size.Width >= minWindowWidth && size.Height >= minWindowHeight &&
		size.Width <= screenWidth && size.Height <= screenHeight
}

func setWindowExitSave(fn func()) {
	windowExitMu.Lock()
	windowExitSave = fn
	windowExitMu.Unlock()
}

func invokeWindowExitSave() {
	windowExitMu.Lock()
	fn := windowExitSave
	windowExitMu.Unlock()
	if fn != nil {
		fn()
	}
}

func saveWindowSize(path string, size windowSize) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create window size directory: %w", err)
	}
	data, err := json.Marshal(size)
	if err != nil {
		return fmt.Errorf("encode window size: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".window-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary window size file: %w", err)
	}
	tmpName := tmp.Name()
	renamed := false
	defer func() {
		if !renamed {
			os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("set window size file permissions: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write window size file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close window size file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace window size file: %w", err)
	}
	renamed = true
	return nil
}
