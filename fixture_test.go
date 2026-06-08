package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "regenerate golden files from current formatter output")

// TestFixtures iterates every testdata/*.txt file, auto-detects its content
// type, formats it, and compares the result against testdata/*.golden.
// Run with -update to regenerate all golden files after an intentional change.
func TestFixtures(t *testing.T) {
	inputs, err := filepath.Glob("testdata/*.txt")
	if err != nil {
		t.Fatalf("glob testdata: %v", err)
	}
	if len(inputs) == 0 {
		t.Fatal("no fixture files found in testdata/")
	}

	for _, inputPath := range inputs {
		name := strings.TrimSuffix(filepath.Base(inputPath), ".txt")
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(inputPath)
			if err != nil {
				t.Fatalf("read %s: %v", inputPath, err)
			}

			opts := DefaultFormatOptions()
			opts.ContentType = DetectContentType(string(raw))
			got := NewFormatter(opts).Format(string(raw))

			goldenPath := filepath.Join("testdata", name+".golden")

			if *update {
				if err := os.WriteFile(goldenPath, []byte(got), 0644); err != nil {
					t.Fatalf("write golden %s: %v", goldenPath, err)
				}
				t.Logf("updated %s", goldenPath)
				return
			}

			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("golden file missing — run with -update to create it: %v", err)
			}

			if got != string(want) {
				t.Errorf("output mismatch for %s\ngot:\n%q\nwant:\n%q", name, got, string(want))
			}
		})
	}
}
