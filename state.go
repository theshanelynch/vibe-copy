package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// OpRecord captures what happened during a single Opt+C invocation.
// The preview fields are capped to 200 chars to keep state.json small.
type OpRecord struct {
	ID              string    `json:"id"`
	Type            string    `json:"type"`
	OriginalBytes   int       `json:"original_bytes"`
	CleanedBytes    int       `json:"cleaned_bytes"`
	SavedBytes      int       `json:"saved_bytes"`
	Timestamp       time.Time `json:"timestamp"`
	OriginalPreview string    `json:"original_preview"`
	CleanedPreview  string    `json:"cleaned_preview"`
}

// State is written by the Go daemon to ~/.cache/vibecopy/state.json
// after every Opt+C action. The Swift menu bar reads it via FSEvents.
type State struct {
	Running   bool       `json:"running"`
	StartedAt time.Time  `json:"started_at"`
	LastOps   []OpRecord `json:"last_ops"`
}

// Control is written by the Swift menu bar to ~/.cache/vibecopy/control.json
// when the user pauses or requests a revert.
type Control struct {
	Paused             bool   `json:"paused"`
	RevertRequestedID  string `json:"revert_requested_id"`
}

const (
	maxPreviewChars = 200
	maxOps          = 5
	cacheDir        = ".cache/vibecopy"
)

// vibecopyStateDir returns the ~/.cache/vibecopy directory path and
// ensures it exists.
func vibecopyStateDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home dir: %w", err)
	}
	dir := filepath.Join(home, cacheDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", dir, err)
	}
	return dir, nil
}

// WriteState atomically writes s to ~/.cache/vibecopy/state.json.
// "Atomically" means: write to a .tmp file, then rename over the target.
// This guarantees the reader never sees a partial write.
func WriteState(s State) error {
	dir, err := vibecopyStateDir()
	if err != nil {
		return err
	}
	dst := filepath.Join(dir, "state.json")
	tmp := dst + ".tmp"

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write tmp: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		return fmt.Errorf("rename state: %w", err)
	}
	return nil
}

// ReadControl reads ~/.cache/vibecopy/control.json. If the file does not
// exist it returns a zero-value Control (not paused, no revert request) and
// a nil error — missing file is normal on first run.
func ReadControl() (Control, error) {
	dir, err := vibecopyStateDir()
	if err != nil {
		return Control{}, err
	}
	path := filepath.Join(dir, "control.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Control{}, nil
	}
	if err != nil {
		return Control{}, fmt.Errorf("read control: %w", err)
	}
	var c Control
	if err := json.Unmarshal(data, &c); err != nil {
		return Control{}, fmt.Errorf("parse control: %w", err)
	}
	return c, nil
}

// WriteControl atomically writes c to ~/.cache/vibecopy/control.json.
func WriteControl(c Control) error {
	dir, err := vibecopyStateDir()
	if err != nil {
		return err
	}
	dst := filepath.Join(dir, "control.json")
	tmp := dst + ".tmp"

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal control: %w", err)
	}
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write tmp: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		return fmt.Errorf("rename control: %w", err)
	}
	return nil
}

// ClearRevertRequest writes control.json back with RevertRequestedID cleared.
func ClearRevertRequest(c Control) error {
	c.RevertRequestedID = ""
	return WriteControl(c)
}

// truncatePreview returns at most maxPreviewChars bytes of s (rune-safe).
func truncatePreview(s string) string {
	runes := []rune(s)
	if len(runes) <= maxPreviewChars {
		return s
	}
	return string(runes[:maxPreviewChars])
}

// appendOp appends op to the ring buffer, keeping at most maxOps entries.
func appendOp(ops []OpRecord, op OpRecord) []OpRecord {
	ops = append(ops, op)
	if len(ops) > maxOps {
		ops = ops[len(ops)-maxOps:]
	}
	return ops
}
