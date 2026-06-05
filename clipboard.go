package main

import (
	"fmt"
	"github.com/atotto/clipboard"
)

// ClipboardManager handles reading and writing to the system clipboard
type ClipboardManager struct{}

// Read gets current clipboard content
func (cm *ClipboardManager) Read() (string, error) {
	content, err := clipboard.ReadAll()
	if err != nil {
		return "", fmt.Errorf("failed to read clipboard: %w", err)
	}
	return content, nil
}

// Write puts content onto the clipboard
func (cm *ClipboardManager) Write(content string) error {
	err := clipboard.WriteAll(content)
	if err != nil {
		return fmt.Errorf("failed to write to clipboard: %w", err)
	}
	return nil
}

// ProcessClipboard reads clipboard, formats it, and writes back
func (cm *ClipboardManager) ProcessClipboard(opts FormatOptions) (string, string, error) {
	// Read current clipboard
	original, err := cm.Read()
	if err != nil {
		return "", "", err
	}

	// Format the content
	formatter := NewFormatter(opts)
	formatted := formatter.Format(original)

	// Write back to clipboard
	err = cm.Write(formatted)
	if err != nil {
		return original, formatted, err
	}

	return original, formatted, nil
}
