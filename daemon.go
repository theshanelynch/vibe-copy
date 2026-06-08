package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.design/x/hotkey"
	"golang.design/x/hotkey/mainthread"
)

// RunDaemon is the entry point for `vibecopy --daemon`. Wraps the actual
// daemon main in mainthread.Init because Carbon hotkey APIs must run on the
// process's main OS thread.
func RunDaemon() {
	mainthread.Init(daemonMain)
}

func daemonMain() {
	log.SetPrefix("vibecopy[daemon] ")
	log.SetFlags(log.LstdFlags)

	// Check accessibility permission. If not granted, show the native
	// system prompt and BLOCK here polling until the user grants. This
	// keeps the daemon running in one process — no launchd restart loop,
	// no sticky-prompt confusion. When the grant lands we fire a
	// "now active" notification and proceed to register the hotkey.
	if !IsAccessibilityTrusted(false) {
		log.Println("accessibility not granted — showing native system prompt")
		IsAccessibilityTrusted(true) // triggers macOS's native prompt
		log.Println("waiting for permission (poll every 500ms, timeout 5 min)…")
		if !waitForAccessibility(5 * time.Minute) {
			log.Println("timed out waiting for permission — exiting")
			os.Exit(1)
		}
		log.Println("permission granted")
		_ = Notify("Vibecopy", "Ready", "Opt+C will now clean your clipboard. You can close the permission prompt.")
	}

	log.Println("starting — registering Opt+C global hotkey...")
	hk := hotkey.New([]hotkey.Modifier{hotkey.ModOption}, hotkey.KeyC)
	if err := hk.Register(); err != nil {
		log.Printf("hotkey register failed: %v", err)
		log.Println("trust check passed but Carbon registration failed — possible Input Monitoring requirement")
		os.Exit(1)
	}
	defer hk.Unregister()
	log.Println("ready — Opt+C will clean the clipboard")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	cm := &ClipboardManager{}

	for {
		select {
		case <-hk.Keydown():
			handleHotkey(cm)
		case <-sigCh:
			log.Println("shutting down")
			return
		}
	}
}

// maxClipboardBytes caps how much content vibecopy will process per Opt+C.
// Larger clipboards (logs, transcripts, file dumps) are likely accidental
// and shouldn't lock up the daemon's read/format/write cycle.
const maxClipboardBytes = 5 * 1024 * 1024 // 5 MB

// handleHotkey runs the read → detect → format → write → notify loop.
// Logs errors but never crashes the daemon — a bad clipboard read should
// not take down the hotkey listener.
func handleHotkey(cm *ClipboardManager) {
	// Fire Cmd+C against the focused app so any selection becomes the
	// clipboard before we read it. If nothing is selected, this is a no-op
	// and we operate on whatever was already on the clipboard.
	triggerSystemCopy()

	original, err := cm.Read()
	if err != nil {
		// Most common reason on macOS: clipboard holds non-text data
		// (image, file ref). Silent skip — not an error from the user's POV.
		log.Printf("clipboard read skipped (likely non-text): %v", err)
		return
	}
	if original == "" {
		// Silent skip — don't fire a notification for empty clipboard.
		return
	}
	if len(original) > maxClipboardBytes {
		log.Printf("clipboard too large (%d bytes > %d limit) — skipping format",
			len(original), maxClipboardBytes)
		_ = Notify("Vibecopy", "Skipped",
			fmt.Sprintf("Clipboard too large (%dKB) — left unchanged",
				len(original)/1024))
		return
	}

	detected := DetectContentType(original)
	opts := DefaultFormatOptions()
	opts.ContentType = detected
	formatted := NewFormatter(opts).Format(original)

	if err := cm.Write(formatted); err != nil {
		log.Printf("clipboard write error: %v", err)
		return
	}

	subtitle := detected.String()
	body := summarize(detected, len(original), len(formatted))

	log.Printf("cleaned %s · %d → %d bytes", subtitle, len(original), len(formatted))
	if err := Notify("vibecopy", subtitle, body); err != nil {
		log.Printf("notify error: %v", err)
	}
}

// waitForAccessibility polls IsAccessibilityTrusted at 500ms until trusted
// or the timeout elapses. Returns true when trust is granted.
func waitForAccessibility(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		if IsAccessibilityTrusted(false) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		<-ticker.C
	}
}

// triggerSystemCopy posts a synthetic Cmd+C from inside this process via
// CGEventPost (see sendcopy.go). Runs under our own Accessibility grant,
// not osascript's — so the user only ever has to authorize Vibecopy.
// Waits for NSPasteboard.changeCount to increment OR until a short timeout,
// whichever first — far more reliable than a fixed sleep across varied apps.
func triggerSystemCopy() {
	before := PasteboardChangeCount()
	SendSystemCopy()
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if PasteboardChangeCount() != before {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Timeout — no selection or app didn't respond. Continue anyway; the
	// daemon will operate on whatever's currently on the clipboard.
}

// summarize builds the notification body — short, factual, content-type aware.
func summarize(ct ContentType, origBytes, newBytes int) string {
	delta := origBytes - newBytes
	switch {
	case ct == Password:
		return fmt.Sprintf("reassembled into single token (%d chars)", newBytes)
	case delta > 0:
		return fmt.Sprintf("cleaned %dB → %dB (saved %dB)", origBytes, newBytes, delta)
	case delta < 0:
		return fmt.Sprintf("expanded %dB → %dB", origBytes, newBytes)
	default:
		return "trimmed whitespace, no size change"
	}
}
