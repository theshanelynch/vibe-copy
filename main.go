package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	// Define command line flags
	typeStr := flag.String("type", "auto", "Content type: auto, code, prose, json, csv, password")
	noPreview := flag.Bool("no-preview", false, "Skip preview, copy directly")
	reveal := flag.Bool("reveal", false, "Show passwords in preview")
	version := flag.Bool("version", false, "Show version")

	flag.Parse()

	if *version {
		fmt.Println("vibecopy v0.1.0")
		os.Exit(0)
	}

	// Parse content type flag
	contentType := parseContentType(*typeStr)

	// Create format options
	opts := DefaultFormatOptions()
	opts.ContentType = contentType

	// Initialize clipboard manager
	clipMgr := &ClipboardManager{}

	// Read current clipboard content
	original, err := clipMgr.Read()
	if err != nil {
		log.Fatalf("Error reading clipboard: %v", err)
	}

	if original == "" {
		fmt.Println("Clipboard is empty")
		os.Exit(0)
	}

	// Show preview if enabled
	if !*noPreview {
		showPreview(original, opts, *reveal)
	} else {
		// Just process and copy
		formatter := NewFormatter(opts)
		formatted := formatter.Format(original)
		err = clipMgr.Write(formatted)
		if err != nil {
			log.Fatalf("Error writing to clipboard: %v", err)
		}
		fmt.Println("✓ Content copied to clipboard")
	}
}

// parseContentType converts string to ContentType
func parseContentType(typeStr string) ContentType {
	switch strings.ToLower(typeStr) {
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
	default:
		return Auto
	}
}

// showPreview displays an interactive preview of formatting changes
func showPreview(original string, opts FormatOptions, reveal bool) {
	// Detect content type if auto
	detectedType := opts.ContentType
	if detectedType == Auto {
		detectedType = DetectContentType(original)
	}

	// Create formatter with initial type
	opts.ContentType = detectedType
	formatter := NewFormatter(opts)
	formatted := formatter.Format(original)

	// Display preview
	clearScreen()
	fmt.Println("╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║              VIBECOPY - Smart Clipboard Formatter              ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Show content type
	fmt.Printf("Content Type: %s\n", detectedType)
	if detectedType == Password && !reveal {
		fmt.Printf("Preview:      %s\n", MaskText(formatted))
	} else {
		fmt.Printf("Preview:\n")
		printPreview(formatted)
	}

	fmt.Println()
	fmt.Println("Actions:")
	fmt.Println("  [C]ode    [P]rose    [J]SON    [S]V    [ENTER] Copy    [ESC] Cancel")
	fmt.Println()

	// Read user input
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.ToLower(strings.TrimSpace(input))

		switch input {
		case "c":
			opts.ContentType = Code
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			clearScreen()
			fmt.Printf("Content Type: Code\nPreview:\n")
			printPreview(formatted)
			fmt.Println("\n[C]ode    [P]rose    [J]SON    [S]V    [ENTER] Copy    [ESC] Cancel")
			fmt.Println()

		case "p":
			opts.ContentType = Prose
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			clearScreen()
			fmt.Printf("Content Type: Prose\nPreview:\n")
			printPreview(formatted)
			fmt.Println("\n[C]ode    [P]rose    [J]SON    [S]V    [ENTER] Copy    [ESC] Cancel")
			fmt.Println()

		case "j":
			opts.ContentType = JSON
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			clearScreen()
			fmt.Printf("Content Type: JSON\nPreview:\n")
			printPreview(formatted)
			fmt.Println("\n[C]ode    [P]rose    [J]SON    [S]V    [ENTER] Copy    [ESC] Cancel")
			fmt.Println()

		case "s":
			opts.ContentType = CSV
			formatter = NewFormatter(opts)
			formatted = formatter.Format(original)
			clearScreen()
			fmt.Printf("Content Type: CSV\nPreview:\n")
			printPreview(formatted)
			fmt.Println("\n[C]ode    [P]rose    [J]SON    [S]V    [ENTER] Copy    [ESC] Cancel")
			fmt.Println()

		case "", "enter", "\n":
			// Copy to clipboard
			clipMgr := &ClipboardManager{}
			err := clipMgr.Write(formatted)
			if err != nil {
				fmt.Printf("Error copying to clipboard: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("\n✓ Content copied to clipboard")
			os.Exit(0)

		case "escape", "esc", "q":
			fmt.Println("\n✗ Cancelled")
			os.Exit(0)

		default:
			if input == "" {
				fmt.Println("✓ Content copied to clipboard")
				clipMgr := &ClipboardManager{}
				err := clipMgr.Write(formatted)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					os.Exit(1)
				}
				os.Exit(0)
			}
		}
	}
}

// printPreview displays formatted text with line wrapping
func printPreview(text string) {
	lines := strings.Split(text, "\n")
	maxLines := 10
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines = append(lines, "[... truncated ...]")
	}

	for _, line := range lines {
		if len(line) > 80 {
			fmt.Printf("  %s...\n", line[:77])
		} else {
			fmt.Printf("  %s\n", line)
		}
	}
}

// clearScreen clears the terminal screen (ANSI escape code)
func clearScreen() {
	fmt.Print("\033[H\033[2J")
}
