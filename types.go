package main

import (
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
	default:
		return "Auto"
	}
}

// DetectContentType analyzes text and returns the likely content type
func DetectContentType(text string) ContentType {
	// Check for password/token (high entropy, single-line, no spaces)
	if isHighEntropy(text) && !strings.Contains(text, " ") && !strings.Contains(text, "\n") {
		return Password
	}

	// Check for JSON
	if isJSON(text) {
		return JSON
	}

	// Check for CSV
	if isCSV(text) {
		return CSV
	}

	// Check for code (common patterns)
	if isCode(text) {
		return Code
	}

	// Default to prose
	return Prose
}

// isHighEntropy checks if text looks like a token/password
// High entropy = mixed case, special chars, no natural language
func isHighEntropy(text string) bool {
	text = strings.TrimSpace(text)
	if len(text) < 16 {
		return false
	}

	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, r := range text {
		if unicode.IsUpper(r) {
			hasUpper = true
		}
		if unicode.IsLower(r) {
			hasLower = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r) {
			hasSpecial = true
		}
	}

	// If it has mixed case + digits + special chars, likely a token
	entropyScore := 0
	if hasUpper {
		entropyScore++
	}
	if hasLower {
		entropyScore++
	}
	if hasDigit {
		entropyScore++
	}
	if hasSpecial {
		entropyScore++
	}

	return entropyScore >= 3
}

// isJSON checks if text is valid JSON
func isJSON(text string) bool {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "{") && !strings.HasPrefix(text, "[") {
		return false
	}
	if !strings.HasSuffix(text, "}") && !strings.HasSuffix(text, "]") {
		return false
	}
	return true
}

// isCSV checks if text looks like CSV data
func isCSV(text string) bool {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) < 2 {
		return false
	}

	// Check if lines have consistent comma/tab separation
	firstLineCommas := strings.Count(lines[0], ",")
	firstLineTabs := strings.Count(lines[0], "\t")

	if firstLineCommas == 0 && firstLineTabs == 0 {
		return false
	}

	// Check consistency across a few lines
	for i := 1; i < len(lines) && i < 3; i++ {
		commaCount := strings.Count(lines[i], ",")
		tabCount := strings.Count(lines[i], "\t")

		if firstLineCommas > 0 && commaCount != firstLineCommas {
			return false
		}
		if firstLineTabs > 0 && tabCount != firstLineTabs {
			return false
		}
	}

	return true
}

// isCode checks if text looks like code
func isCode(text string) bool {
	// Common code indicators
	codePatterns := []string{
		`\{.*\}`,           // Curly braces
		`\(.*\)`,           // Parentheses
		`function\s+\w+`,   // Function declarations
		`const\s+\w+\s*=`,  // Variable declarations
		`def\s+\w+`,        // Python functions
		`class\s+\w+`,      // Class declarations
		`if\s*\(`,          // If statements
		`for\s*\(`,         // For loops
		`=>`,               // Arrow functions
		`\\n\s{2,}`,        // Indentation (2+ spaces)
		`\\t`,              // Tab indentation
	}

	for _, pattern := range codePatterns {
		if matched, _ := regexp.MatchString(pattern, text); matched {
			return true
		}
	}

	// Check for line number patterns (indicates code)
	if hasLineNumbers(text) {
		return true
	}

	return false
}

// hasLineNumbers detects if text has line number markers
func hasLineNumbers(text string) bool {
	// Common line number patterns: "1 ", "42   ", "| 1 "
	lineNumberPattern := regexp.MustCompile(`^\d+\s+`)
	pipePattern := regexp.MustCompile(`^\|\s+`)

	lines := strings.Split(text, "\n")
	numberCount := 0

	for _, line := range lines {
		if lineNumberPattern.MatchString(line) || pipePattern.MatchString(line) {
			numberCount++
		}
	}

	// If more than 30% of lines have numbers, likely line-numbered code
	return numberCount > 0 && float64(numberCount)/float64(len(lines)) > 0.2
}

// FormatOptions holds options for formatting
type FormatOptions struct {
	ContentType  ContentType
	MaskPasswords bool
	RemoveLineNumbers bool
}

// DefaultFormatOptions returns sensible defaults
func DefaultFormatOptions() FormatOptions {
	return FormatOptions{
		ContentType: Auto,
		MaskPasswords: true,
		RemoveLineNumbers: true,
	}
}
