package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework ApplicationServices

#include <ApplicationServices/ApplicationServices.h>

// requestAXPermission checks whether the calling process is trusted for
// accessibility. If not, passing kAXTrustedCheckOptionPrompt=true makes
// macOS automatically add the app to the Accessibility list AND show the
// native system prompt offering "Open System Settings". Returns whether
// the process is currently trusted (which on first call is almost always
// false — the user has to grant via the prompt and restart).
static int requestAXPermission(int promptUser) {
    CFStringRef key = kAXTrustedCheckOptionPrompt;
    CFBooleanRef value = promptUser ? kCFBooleanTrue : kCFBooleanFalse;
    CFDictionaryRef options = CFDictionaryCreate(NULL,
        (const void**)&key, (const void**)&value, 1,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    Boolean trusted = AXIsProcessTrustedWithOptions(options);
    CFRelease(options);
    return trusted ? 1 : 0;
}
*/
import "C"

// IsAccessibilityTrusted returns true if the calling process is trusted for
// the macOS Accessibility API (global hotkeys, synthetic keystrokes, etc.).
// Passing promptUser=true makes macOS auto-add this app to the Accessibility
// list (no manual + button required) and show the native permission prompt.
func IsAccessibilityTrusted(promptUser bool) bool {
	p := C.int(0)
	if promptUser {
		p = 1
	}
	return C.requestAXPermission(p) == 1
}
