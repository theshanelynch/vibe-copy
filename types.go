package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
)

// ContentType represents the detected or specified content type
type ContentType int

const (
	Auto ContentType = iota
	Code
	Prose
	JSON
	CSV
	Password
	Slack
)

// String returns the string representation of ContentType
func (ct ContentType) String() string {
	switch ct {
	case Code:
		return "Code"
	case Prose:
		return "Prose"
	case JSON:
		return "JSON"
	case CSV:
		return "CSV"
	case Password:
		return "Password"
	case Slack:
		return "Slack"
	default:
		return "Auto"
	}
}

// codePatterns are compiled once at package init.
var codePatterns = []*regexp.Regexp{
	regexp.MustCompile(`\{[^}]+\}`),        // curly braces with content
	regexp.MustCompile(`\([^)]+\)`),        // parentheses with content
	regexp.MustCompile(`function\s+\w+`),   // JS/TS function declarations
	regexp.MustCompile(`const\s+\w+\s*=`), // variable declarations
	regexp.MustCompile(`def\s+\w+`),        // Python functions
	regexp.MustCompile(`class\s+\w+`),      // class declarations
	regexp.MustCompile(`if\s*\(`),          // if statements
	regexp.MustCompile(`for\s*\(`),         // for loops
	regexp.MustCompile(`=>`),               // arrow functions
	regexp.MustCompile(`(?m)^\t`),          // tab-indented line
	regexp.MustCompile(`(?m)^ {2,}\S`),     // 2+ space indent followed by non-space
}

// DetectContentType analyzes text and returns the likely content type
func DetectContentType(text string) ContentType {
	// Structured formats first — avoids misclassifying compact JSON or CSV as tokens.
	if isJSON(text) {
		return JSON
	}
	if isCSV(text) {
		return CSV
	}

	// Password/token: no spaces, no commas (tokens never contain commas),
	// and has character-class mix when joined. Newlines are allowed to cover
	// multi-line JWTs split at column 80.
	if !strings.Contains(text, " ") && !strings.Contains(text, ",") &&
		hasCharClassMix(strings.ReplaceAll(text, "\n", "")) {
		return Password
	}

	if isCode(text) {
		return Code
	}

	if isSlack(text) {
		return Slack
	}

	return Prose
}

// isSlack returns true if text carries Slack-specific markup: colon-emoji
// shortcodes (`:wave:`), @mentions, or #channel references.
// Requires at least two distinct signals to reduce false positives.
func isSlack(text string) bool {
	emojiRe := regexp.MustCompile(`:[a-z][a-z0-9_-]+:`)
	mentionRe := regexp.MustCompile(`@[A-Za-z0-9._-]+`)
	channelRe := regexp.MustCompile(`#[a-z][a-z0-9_-]+`)

	signals := 0
	if len(emojiRe.FindAllString(text, -1)) >= 2 {
		signals++
	}
	if mentionRe.MatchString(text) {
		signals++
	}
	if channelRe.MatchString(text) {
		signals++
	}
	return signals >= 2
}

// hasCharClassMix returns true if text has at least 3 of: uppercase, lowercase,
// digit, special char — and is at least 16 chars long. Used for token detection.
func hasCharClassMix(text string) bool {
	text = strings.TrimSpace(text)
	if len(text) < 16 {
		return false
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range text {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r):
			hasSpecial = true
		}
	}

	score := 0
	for _, b := range []bool{hasUpper, hasLower, hasDigit, hasSpecial} {
		if b {
			score++
		}
	}
	return score >= 3
}

// isJSON returns true if text is valid JSON (uses stdlib parser).
func isJSON(text string) bool {
	text = strings.TrimSpace(text)
	if len(text) == 0 {
		return false
	}
	return json.Valid([]byte(text))
}

// isCSV returns true if text looks like delimited data.
// Requires ≥2 lines, ≥2 separators per line, and consistent counts.
func isCSV(text string) bool {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) < 2 {
		return false
	}

	firstCommas := strings.Count(lines[0], ",")
	firstTabs := strings.Count(lines[0], "\t")

	// Require ≥2 separators on the first line to avoid matching function
	// signatures or similar code that happens to have consistent comma counts.
	if firstCommas < 2 && firstTabs < 2 {
		return false
	}

	for i := 1; i < len(lines) && i < 4; i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		if firstCommas >= 2 && strings.Count(lines[i], ",") != firstCommas {
			return false
		}
		if firstTabs >= 2 && strings.Count(lines[i], "\t") != firstTabs {
			return false
		}
	}

	return true
}

// isCode returns true if text contains common programming patterns.
func isCode(text string) bool {
	for _, re := range codePatterns {
		if re.MatchString(text) {
			return true
		}
	}
	return hasLineNumbers(text)
}

// hasLineNumbers detects line-number prefixes (Gemini / IDE copy style).
// Requires >20% of lines to match to avoid false-positives on short prose.
func hasLineNumbers(text string) bool {
	// "1 code" — digit, space, non-space. Excludes "1." and "1)" (prose lists).
	lineNumRe := regexp.MustCompile(`^\d+ [^ ]`)
	pipeRe := regexp.MustCompile(`^\|\s+`)

	lines := strings.Split(text, "\n")
	count := 0
	for _, line := range lines {
		if lineNumRe.MatchString(line) || pipeRe.MatchString(line) {
			count++
		}
	}
	return count > 0 && float64(count)/float64(len(lines)) > 0.2
}

// FormatOptions holds options for formatting
type FormatOptions struct {
	ContentType       ContentType
	RemoveLineNumbers bool
}

// DefaultFormatOptions returns sensible defaults
func DefaultFormatOptions() FormatOptions {
	return FormatOptions{
		ContentType:       Auto,
		RemoveLineNumbers: true,
	}
}
