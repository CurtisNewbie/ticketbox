package main

/*
#cgo darwin LDFLAGS: -framework AppKit -framework WebKit
void ticketboxInstallCertificateTrustDelegate(void *window);
*/
import "C"

import "unsafe"

func setupWebViewCertificateTrust(window unsafe.Pointer) {
	C.ticketboxInstallCertificateTrustDelegate(window)
}
