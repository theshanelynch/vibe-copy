package main

import (
	"strings"
	"testing"
)

func TestBuildNotificationScript(t *testing.T) {
	tests := []struct {
		name           string
		title          string
		subtitle       string
		body           string
		shouldContain  []string
		shouldNotMatch string
	}{
		{
			name:     "Plain ASCII title/subtitle/body",
			title:    "vibecopy",
			subtitle: "Code",
			body:     "cleaned 1200B → 950B (saved 250B)",
			shouldContain: []string{
				`display notification "cleaned 1200B → 950B (saved 250B)" with title "vibecopy" subtitle "Code"`,
			},
		},
		{
			name:     "Body with double quotes",
			title:    "vibecopy",
			subtitle: "JSON",
			body:     `expanded {"key": "value"}`,
			shouldContain: []string{
				`display notification "expanded {'key': 'value'}" with title "vibecopy" subtitle "JSON"`,
			},
		},
		{
			name:     "Body with newlines",
			title:    "vibecopy",
			subtitle: "Prose",
			body:     "Line one\nLine two\nLine three",
			shouldContain: []string{
				`display notification "Line one · Line two · Line three" with title "vibecopy" subtitle "Prose"`,
			},
		},
		{
			name:     "Empty subtitle",
			title:    "vibecopy",
			subtitle: "",
			body:     "test notification",
			shouldContain: []string{
				`display notification "test notification" with title "vibecopy" subtitle ""`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildNotificationScript(tt.title, tt.subtitle, tt.body)

			for _, expected := range tt.shouldContain {
				if !strings.Contains(result, expected) {
					t.Errorf("script missing expected substring:\ngot: %q\nexpected to contain: %q", result, expected)
				}
			}
		})
	}
}
