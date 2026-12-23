package main

/*
#cgo darwin LDFLAGS: -framework AppKit -framework WebKit
void ticketboxInstallFilePickerDelegate(void *window);
int ticketboxFilePickerDelegateReady(void *window);
void *ticketboxCreateAutoreleasePool(void);
void ticketboxDrainAutoreleasePool(void *pool);
*/
import "C"

import "unsafe"

func setupWebViewFilePicker(window unsafe.Pointer) {
	C.ticketboxInstallFilePickerDelegate(window)
}

func filePickerDelegateReady(window unsafe.Pointer) bool {
	return C.ticketboxFilePickerDelegateReady(window) == 1
}

func createAutoreleasePool() unsafe.Pointer {
	return C.ticketboxCreateAutoreleasePool()
}

func drainAutoreleasePool(pool unsafe.Pointer) {
	C.ticketboxDrainAutoreleasePool(pool)
}
