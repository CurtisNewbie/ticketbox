package main

/*
#cgo darwin LDFLAGS: -framework AppKit
void ticketboxInstallKeyMuteGuard(void *window);
*/
import "C"

import "unsafe"

func installKeyMuteGuard(window unsafe.Pointer) {
	C.ticketboxInstallKeyMuteGuard(window)
}
