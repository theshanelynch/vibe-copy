package main

import (
	"testing"
)

func TestSummarize(t *testing.T) {
	tests := []struct {
		name      string
		ct        ContentType
		origBytes int
		newBytes  int
		expected  string
	}{
		{
			name:      "Code with size shrink",
			ct:        Code,
			origBytes: 1200,
			newBytes:  950,
			expected:  "cleaned 1200B → 950B (saved 250B)",
		},
		{
			name:      "Prose with no size change",
			ct:        Prose,
			origBytes: 100,
			newBytes:  100,
			expected:  "trimmed whitespace, no size change",
		},
		{
			name:      "Password with size shrink",
			ct:        Password,
			origBytes: 500,
			newBytes:  420,
			expected:  "reassembled into single token (420 chars)",
		},
		{
			name:      "JSON with size growth",
			ct:        JSON,
			origBytes: 300,
			newBytes:  350,
			expected:  "expanded 300B → 350B",
		},
		{
			name:      "CSV with size shrink",
			ct:        CSV,
			origBytes: 800,
			newBytes:  650,
			expected:  "cleaned 800B → 650B (saved 150B)",
		},
		{
			name:      "Slack with size shrink",
			ct:        Slack,
			origBytes: 600,
			newBytes:  480,
			expected:  "cleaned 600B → 480B (saved 120B)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := summarize(tt.ct, tt.origBytes, tt.newBytes)
			if result != tt.expected {
				t.Errorf("got %q, want %q", result, tt.expected)
			}
		})
	}
}
