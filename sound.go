package main

/*
#cgo LDFLAGS: -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <dispatch/dispatch.h>
#include <dlfcn.h>
#include <stdbool.h>

static bool askForSound(void) {
	void *tcc = dlopen("/System/Library/PrivateFrameworks/TCC.framework/TCC", RTLD_NOW);
	if (!tcc) return true;
	void (*request)(CFStringRef, CFDictionaryRef, void (^)(bool)) = dlsym(tcc, "TCCAccessRequest");
	if (!request) return true;
	__block bool allowed = false;
	dispatch_semaphore_t answered = dispatch_semaphore_create(0);
	request(CFSTR("kTCCServiceAudioCapture"), NULL, ^(bool ok) {
		allowed = ok;
		dispatch_semaphore_signal(answered);
	});
	dispatch_semaphore_wait(answered, DISPATCH_TIME_FOREVER);
	return allowed;
}
*/
import "C"

// askForSound shows the macOS prompt the first time and waits for the answer.
// cava never asks: without the permission it opens System Settings and exits.
func askForSound() bool { return bool(C.askForSound()) }
