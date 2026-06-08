package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework AppKit

#import <Foundation/Foundation.h>
#import <AppKit/AppKit.h>

// postNotification fires a native macOS user notification attributed to the
// currently-running .app bundle. When invoked from inside Vibecopy.app the
// notification's icon and click-attribution land on Vibecopy, not Script
// Editor. NSUserNotificationCenter is deprecated in favor of
// UNUserNotificationCenter, but UN requires code signing + entitlements;
// NS works for unsigned local builds and remains functional on macOS 14+.
static void postNotification(const char *title, const char *subtitle, const char *body) {
    @autoreleasepool {
        NSUserNotification *n = [[NSUserNotification alloc] init];
        if (title)    n.title           = [NSString stringWithUTF8String:title];
        if (subtitle && strlen(subtitle) > 0)
                       n.subtitle        = [NSString stringWithUTF8String:subtitle];
        if (body)     n.informativeText = [NSString stringWithUTF8String:body];
        [[NSUserNotificationCenter defaultUserNotificationCenter] deliverNotification:n];
    }
}
*/
import "C"
import (
	"fmt"
	"strings"
	"unsafe"
)

// buildNotificationScript is retained for unit tests; it constructs the
// escaped string we would pass to osascript if we were still using it.
// The runtime path no longer uses osascript.
func buildNotificationScript(title, subtitle, body string) string {
	esc := func(s string) string {
		s = strings.ReplaceAll(s, `"`, `'`)
		s = strings.ReplaceAll(s, "\n", " · ")
		return s
	}
	return fmt.Sprintf(`display notification "%s" with title "%s" subtitle "%s"`,
		esc(body), esc(title), esc(subtitle))
}

// Notify posts a native macOS user notification via NSUserNotificationCenter.
// Because the call is made from inside the Vibecopy.app process, the
// notification is attributed to Vibecopy — no external tools, no Script
// Editor jank on click.
func Notify(title, subtitle, body string) error {
	ct := C.CString(title)
	cs := C.CString(subtitle)
	cb := C.CString(body)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cs))
	defer C.free(unsafe.Pointer(cb))
	C.postNotification(ct, cs, cb)
	return nil
}
