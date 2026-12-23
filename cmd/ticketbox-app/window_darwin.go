package main

/*
#cgo darwin LDFLAGS: -framework AppKit
void ticketboxVisibleScreenSize(void *window, int *width, int *height);
void ticketboxObserveWindowSize(void *window);
int ticketboxObservedWindowSize(int *width, int *height);
*/
import "C"

import "unsafe"

func visibleScreenSize(window unsafe.Pointer) (int, int) {
	var width, height C.int
	C.ticketboxVisibleScreenSize(window, &width, &height)
	return int(width), int(height)
}

func observeWindowSize(window unsafe.Pointer) {
	C.ticketboxObserveWindowSize(window)
}

func observedWindowSize() (windowSize, bool) {
	var width, height C.int
	if C.ticketboxObservedWindowSize(&width, &height) == 0 {
		return windowSize{}, false
	}
	return windowSize{Width: int(width), Height: int(height)}, true
}

//export ticketboxOnWindowSizeTerminate
func ticketboxOnWindowSizeTerminate() {
	invokeWindowExitSave()
}
