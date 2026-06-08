package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework CoreGraphics -framework Carbon -framework AppKit

#include <CoreGraphics/CoreGraphics.h>
#import <AppKit/AppKit.h>

// pasteboardChangeCount returns NSPasteboard.changeCount — a monotonic
// counter macOS increments every time the clipboard contents change.
// Polling this is the reliable way to detect when a synthetic Cmd+C has
// actually landed, rather than using a fixed sleep.
static long pasteboardChangeCount(void) {
    return (long)[[NSPasteboard generalPasteboard] changeCount];
}

// sendCmdC posts a synthetic Cmd+C keystroke to the focused application
// using the CGEvent API. Runs inside the calling process — so it uses our
// own Accessibility permission grant, not osascript's (which would be a
// separate identity macOS hasn't authorized).
//
// Key codes (kVK_*):
//   kVK_Command = 0x37 (55)
//   kVK_ANSI_C  = 0x08 (8)
static void sendCmdC(void) {
    // Private event source: state independent from the live HID keyboard, so
    // any modifier the user is still holding (notably Opt from Opt+C) is NOT
    // merged into our synthetic event. Without this, focused apps see
    // Cmd+Opt+C and ring the system bell.
    CGEventSourceRef src = CGEventSourceCreate(kCGEventSourceStatePrivate);

    CGEventRef cDown = CGEventCreateKeyboardEvent(src, (CGKeyCode)8, true);
    CGEventRef cUp   = CGEventCreateKeyboardEvent(src, (CGKeyCode)8, false);
    // Explicitly set ONLY the Command flag — overrides any inherited state.
    CGEventSetFlags(cDown, kCGEventFlagMaskCommand);
    CGEventSetFlags(cUp,   kCGEventFlagMaskCommand);

    CGEventPost(kCGSessionEventTap, cDown);
    CGEventPost(kCGSessionEventTap, cUp);

    CFRelease(cDown);
    CFRelease(cUp);
    if (src) CFRelease(src);
}
*/
import "C"

// SendSystemCopy posts a synthetic Cmd+C from within this process. Used by
// the daemon right before reading the clipboard, so the user's current
// selection becomes the clipboard contents. Runs under vibecopy's own
// Accessibility grant — no osascript subprocess, no second permission to
// chase.
func SendSystemCopy() {
	C.sendCmdC()
}

// PasteboardChangeCount returns NSPasteboard.changeCount. Use this to detect
// when a synthetic Cmd+C has actually landed (count increments) instead of
// guessing with a fixed sleep.
func PasteboardChangeCount() int64 {
	return int64(C.pasteboardChangeCount())
}
