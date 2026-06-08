package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

// isLaunchedFromAppBundle returns true when argv[0] resolves to a path
// inside a .app bundle's Contents/MacOS directory — the way macOS launches
// an .app via Finder, `open`, or Launchpad. In that case there's no terminal
// for CLI mode, so the right default is daemon mode.
func isLaunchedFromAppBundle() bool {
	return strings.Contains(os.Args[0], ".app/Contents/MacOS/")
}

func main() {
	// Define command line flags
	typeStr := flag.String("type", "auto", "Content type: auto, code, prose, json, csv, password")
	noPreview := flag.Bool("no-preview", false, "Skip preview, copy directly")
	printOut := flag.Bool("print", false, "Print formatted output to stdout instead of copying to clipboard")
	reveal := flag.Bool("reveal", false, "Show passwords in preview")
	version := flag.Bool("version", false, "Show version")
	fixtureName := flag.String("fixture", "", "Use a named test fixture instead of clipboard (use --list-fixtures to see options)")
	listFix := flag.Bool("list-fixtures", false, "List available test fixtures")
	daemonMode := flag.Bool("daemon", false, "Run as background daemon — register Opt+C globally, clean clipboard on hotkey")

	flag.Parse()

	// When the user double-clicks Vibecopy.app (or `open Vibecopy.app`),
	// there's no terminal and no flags — default to daemon mode.
	if *daemonMode || (isLaunchedFromAppBundle() && len(os.Args) == 1) {
		RunDaemon()
		return
	}

	if *version {
		fmt.Println("vibecopy v0.1.0")
		os.Exit(0)
	}

	if *listFix {
		listFixtures()
		os.Exit(0)
	}

	// Parse content type flag
	contentType := parseContentType(*typeStr)

	// Create format options
	opts := DefaultFormatOptions()
	opts.ContentType = contentType

	var original string

	if *fixtureName != "" {
		content, err := loadFixture(*fixtureName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			listFixtures()
			os.Exit(1)
		}
		original = content
	} else {
		// Initialize clipboard manager
		clipMgr := &ClipboardManager{}

		// Read current clipboard content
		var err error
		original, err = clipMgr.Read()
		if err != nil {
			log.Fatalf("Error reading clipboard: %v", err)
		}

		if original == "" {
			fmt.Println("Clipboard is empty")
			os.Exit(0)
		}
	}

	// --print: format and emit to stdout, no clipboard, no preview
	if *printOut {
		formatter := NewFormatter(opts)
		fmt.Print(formatter.Format(original))
		return
	}

	// Show preview if enabled
	if !*noPreview {
		showPreview(original, opts, *reveal)
	} else {
		formatter := NewFormatter(opts)
		formatted := formatter.Format(original)
		if err := (&ClipboardManager{}).Write(formatted); err != nil {
			log.Fatalf("Error writing to clipboard: %v", err)
		}
		fmt.Println("✓ Content copied to clipboard")
	}
}

// parseContentType converts string to ContentType
func parseContentType(typeStr string) ContentType {
	switch typeStr {
	case "code":
		return Code
	case "prose":
		return Prose
	case "json":
		return JSON
	case "csv":
		return CSV
	case "password":
		return Password
	case "slack":
		return Slack
	default:
		return Auto
	}
}

// showPreview displays an interactive preview of formatting changes
func showPreview(original string, opts FormatOptions, reveal bool) {
	detectedType := opts.ContentType
	if detectedType == Auto {
		detectedType = DetectContentType(original)
	}
	opts.ContentType = detectedType
	formatter := NewFormatter(opts)
	formatted := formatter.Format(original)

	renderPreview(formatted, detectedType, reveal)

	// Raw mode so ESC/ENTER register as single keystrokes without needing Enter
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		log.Fatalf("terminal raw mode: %v", err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	buf := make([]byte, 3)
	for {
		n, _ := os.Stdin.Read(buf)
		if n == 0 {
			continue
		}
		key := buf[0]

		switch {
		case key == 0x1b: // ESC
			term.Restore(int(os.Stdin.Fd()), oldState)
			fmt.Println("\r\n✗ Cancelled")
			os.Exit(0)

		case key == '\r' || key == '\n': // ENTER
			// Drain any remaining buffered input before restoring to avoid
			// the terminal replaying keystrokes into the shell after exit.
			drainStdin()
			term.Restore(int(os.Stdin.Fd()), oldState)
			clipMgr := &ClipboardManager{}
			if err := clipMgr.Write(formatted); err != nil {
				fmt.Printf("\r\nError copying to clipboard: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("\r\n✓ Content copied to clipboard")
			os.Exit(0)

		case key == 'c' || key == 'C':
			opts.ContentType = Code
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			renderPreview(formatted, Code, reveal)

		case key == 'p' || key == 'P':
			opts.ContentType = Prose
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			renderPreview(formatted, Prose, reveal)

		case key == 'j' || key == 'J':
			opts.ContentType = JSON
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			renderPreview(formatted, JSON, reveal)

		case key == 'v' || key == 'V':
			opts.ContentType = CSV
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			renderPreview(formatted, CSV, reveal)

		case key == 'l' || key == 'L':
			opts.ContentType = Slack
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			renderPreview(formatted, Slack, reveal)

		case key == 'q' || key == 'Q':
			term.Restore(int(os.Stdin.Fd()), oldState)
			fmt.Println("\r\n✗ Cancelled")
			os.Exit(0)
		}
	}
}

func renderPreview(formatted string, ct ContentType, reveal bool) {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w < 20 {
		w = 80
	}

	clearScreen()

	inner := w - 2 // columns between │ and │

	// Top border
	fmt.Printf("┌%s┐\n", strings.Repeat("─", inner))

	// Content — wrap at inner width, pad each line to fill the box
	text := formatted
	if ct == Password && !reveal {
		text = MaskText(formatted)
	}
	for _, line := range strings.Split(text, "\n") {
		runes := []rune(line)
		for len(runes) > inner {
			fmt.Printf("│%s│\n", string(runes[:inner]))
			runes = runes[inner:]
		}
		pad := inner - len(runes)
		if pad < 0 {
			pad = 0
		}
		fmt.Printf("│%s%s│\n", string(runes), strings.Repeat(" ", pad))
	}

	// Bottom border
	fmt.Printf("└%s┘\n", strings.Repeat("─", inner))

	// Footer: type name embedded alongside keybinds
	fmt.Printf(" vibecopy · %-8s [c]ode  [p]rose  [j]son  [v]csv  [l]ack    ↵ copy  esc quit\n", ct)
}


// clearScreen clears the terminal screen (ANSI escape code)
func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

// drainStdin discards any bytes already sitting in stdin's buffer.
// Called before restoring the terminal after a raw-mode session so that
// buffered keystrokes don't leak into the parent shell as commands.
func drainStdin() {
	// Set stdin non-blocking, read until empty, then restore blocking.
	// On macOS/Linux we use a zero-timeout select via a 1-byte peek.
	buf := make([]byte, 64)
	// os.Stdin is already in raw mode here, so reads are non-blocking enough
	// that a quick drain loop clears any queued bytes without blocking.
	for {
		os.Stdin.SetReadDeadline(time.Now())
		n, _ := os.Stdin.Read(buf)
		if n == 0 {
			break
		}
	}
	// Clear the deadline so subsequent reads block normally.
	os.Stdin.SetReadDeadline(time.Time{})
}
