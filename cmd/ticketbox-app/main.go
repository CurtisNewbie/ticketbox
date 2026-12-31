package main

import (
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	webview "github.com/webview/webview_go"
)

const (
	windowTitle    = "ticketbox"
	enableDevTools = false
)

func main() {
	opts, err := defaultSupervisorOptions()
	if err != nil {
		runWindow(launchResult{errorPage: errorPageHTML("ticketbox failed to start: " + err.Error() + ".")}, "")
		return
	}

	sup := newSupervisor(opts)
	defer sup.stop()
	setQuitHook(sup.stop)
	handleSignals(sup)

	runWindow(sup.launch(), sup.backendURL())
}

func newAppWebView() webview.WebView {
	w := webview.New(enableDevTools)
	setupWebViewFilePicker(w.Window())
	setupWebViewCertificateTrust(w.Window())
	installKeyMuteGuard(w.Window())
	return w
}

func runWindow(result launchResult, url string) {
	w := newAppWebView()
	defer w.Destroy()
	registerTerminationHook()
	installMainMenu()
	installWindowClosePolicy(w.Window())
	w.SetTitle(windowTitle)

	sizePath, pathErr := windowSizeFilePath()
	size := defaultWindowSize
	if pathErr == nil {
		screenWidth, screenHeight := visibleScreenSize(w.Window())
		size = loadWindowSize(sizePath, screenWidth, screenHeight)
	} else {
		log.Printf("ticketbox-app: resolve window size file: %v", pathErr)
	}
	w.SetSize(size.Width, size.Height, webview.HintNone)
	observeWindowSize(w.Window())

	var saveSize func()
	if pathErr == nil {
		var once sync.Once
		saveSize = func() {
			once.Do(func() {
				observed, ok := observedWindowSize()
				if !ok {
					return
				}
				if err := saveWindowSize(sizePath, observed); err != nil {
					log.Printf("ticketbox-app: save window size: %v", err)
				}
			})
		}
		setWindowExitSave(saveSize)
		defer setWindowExitSave(nil)
	}

	if result.ready {
		w.Navigate(url)
	} else {
		w.SetHtml(result.errorPage)
	}
	w.Run()
	if saveSize != nil {
		saveSize()
	}
}

func windowSizeFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return windowSizePath(home), nil
}

func handleSignals(sup *supervisor) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigs
		invokeWindowExitSave()
		sup.stop()
		os.Exit(0)
	}()
}
