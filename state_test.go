package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// setTestCacheDir overrides the HOME so state/control files go to a temp dir.
// It returns the temp dir and a cleanup function.
func setTestCacheDir(t *testing.T) (string, func()) {
	t.Helper()
	tmpHome := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpHome)
	cleanup := func() { os.Setenv("HOME", origHome) }
	return tmpHome, cleanup
}

// TestWriteStateAtomic verifies that WriteState writes via a .tmp file and
// renames into place (i.e., the final file contains valid JSON and no .tmp
// file is left behind).
func TestWriteStateAtomic(t *testing.T) {
	home, cleanup := setTestCacheDir(t)
	defer cleanup()

	s := State{
		Running:   true,
		StartedAt: time.Now(),
		LastOps:   []OpRecord{},
	}
	if err := WriteState(s); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	dst := filepath.Join(home, cacheDir, "state.json")
	tmp := dst + ".tmp"

	// Final file must exist and be valid JSON.
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("state.json missing: %v", err)
	}
	var got State
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("state.json not valid JSON: %v", err)
	}
	if !got.Running {
		t.Errorf("expected running=true, got false")
	}

	// .tmp file must NOT remain after a successful write.
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Errorf(".tmp file still present after WriteState")
	}
}

// TestRingBufferCap verifies that appendOp never exceeds maxOps entries.
func TestRingBufferCap(t *testing.T) {
	var ops []OpRecord
	for i := 0; i < maxOps+3; i++ {
		op := OpRecord{
			ID:        generateID(),
			Type:      "Code",
			Timestamp: time.Now(),
		}
		ops = appendOp(ops, op)
	}
	if len(ops) != maxOps {
		t.Errorf("ring buffer has %d entries, want %d", len(ops), maxOps)
	}
}

// TestReadControlMissing verifies that ReadControl returns a zero-value
// Control (not paused, no revert ID) when the control file doesn't exist.
func TestReadControlMissing(t *testing.T) {
	_, cleanup := setTestCacheDir(t)
	defer cleanup()

	ctrl, err := ReadControl()
	if err != nil {
		t.Fatalf("ReadControl: unexpected error: %v", err)
	}
	if ctrl.Paused {
		t.Errorf("expected Paused=false for missing control file")
	}
	if ctrl.RevertRequestedID != "" {
		t.Errorf("expected empty RevertRequestedID, got %q", ctrl.RevertRequestedID)
	}
}

// TestReadControlPaused verifies that ReadControl correctly parses a
// control.json with paused: true.
func TestReadControlPaused(t *testing.T) {
	home, cleanup := setTestCacheDir(t)
	defer cleanup()

	dir := filepath.Join(home, cacheDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := `{"paused": true, "revert_requested_id": ""}`
	if err := os.WriteFile(filepath.Join(dir, "control.json"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	ctrl, err := ReadControl()
	if err != nil {
		t.Fatalf("ReadControl: %v", err)
	}
	if !ctrl.Paused {
		t.Errorf("expected Paused=true")
	}
}

// TestRevertFlowSemantics verifies that ClearRevertRequest clears the
// RevertRequestedID field while leaving other fields intact.
func TestRevertFlowSemantics(t *testing.T) {
	_, cleanup := setTestCacheDir(t)
	defer cleanup()

	// Write a control file with a revert request.
	original := Control{Paused: false, RevertRequestedID: "abc123"}
	if err := WriteControl(original); err != nil {
		t.Fatalf("WriteControl: %v", err)
	}

	// Clear the revert request.
	if err := ClearRevertRequest(original); err != nil {
		t.Fatalf("ClearRevertRequest: %v", err)
	}

	// Read back and verify.
	got, err := ReadControl()
	if err != nil {
		t.Fatalf("ReadControl after clear: %v", err)
	}
	if got.RevertRequestedID != "" {
		t.Errorf("expected empty RevertRequestedID after clear, got %q", got.RevertRequestedID)
	}
	if got.Paused != false {
		t.Errorf("Paused field changed unexpectedly")
	}
}
