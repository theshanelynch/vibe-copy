package main

import (
	"regexp"
	"strings"
)

// Formatter handles text cleaning based on content type
type Formatter struct {
	opts FormatOptions
}

// NewFormatter creates a new formatter with given options
func NewFormatter(opts FormatOptions) *Formatter {
	return &Formatter{opts: opts}
}

// Format applies whitespace stripping and formatting rules
func (f *Formatter) Format(text string) string {
	// Detect content type if auto
	contentType := f.opts.ContentType
	if contentType == Auto {
		contentType = DetectContentType(text)
	}

	// Apply type-specific formatting
	switch contentType {
	case Code:
		return f.formatCode(text)
	case JSON:
		return f.formatJSON(text)
	case CSV:
		return f.formatCSV(text)
	case Password:
		return f.formatPassword(text)
	case Prose:
		return f.formatProse(text)
	default:
		return f.formatProse(text)
	}
}

// formatCode handles code block formatting
func (f *Formatter) formatCode(text string) string {
	text = strings.TrimSpace(text)

	// Remove line numbers if enabled
	if f.opts.RemoveLineNumbers {
		text = removeLineNumbers(text)
	}

	lines := strings.Split(text, "\n")

	// Find common block indentation (min of indented lines, only if ≥2 share it)
	minIndent := findCommonBlockIndent(lines)

	// Process each line
	var result []string
	for _, line := range lines {
		// Remove trailing whitespace
		line = strings.TrimRight(line, " \t")

		// Remove leading indentation down to minimum
		if minIndent > 0 && strings.HasPrefix(line, strings.Repeat(" ", minIndent)) {
			line = line[minIndent:]
		}

		result = append(result, line)
	}

	// Remove leading and trailing empty lines
	result = trimEmptyLines(result)

	return strings.Join(result, "\n")
}

// findCommonBlockIndent returns the minimum indentation of non-zero-indented lines,
// but only if at least 2 lines share that minimum (avoids stripping meaningful indentation).
func findCommonBlockIndent(lines []string) int {
	minIndent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := 0
		for _, char := range line {
			if char == ' ' {
				indent++
			} else if char == '\t' {
				indent += 4
			} else {
				break
			}
		}
		if indent > 0 && (minIndent == -1 || indent < minIndent) {
			minIndent = indent
		}
	}
	if minIndent <= 0 {
		return 0
	}
	prefix := strings.Repeat(" ", minIndent)
	count := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" && strings.HasPrefix(line, prefix) {
			count++
		}
	}
	if count >= 2 {
		return minIndent
	}
	return 0
}

// formatProse handles text/email formatting
func (f *Formatter) formatProse(text string) string {
	text = strings.TrimSpace(text)
	
	lines := strings.Split(text, "\n")
	
	// Remove trailing whitespace from each line
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	
	// Remove leading and trailing empty lines
	lines = trimEmptyLines(lines)
	
	return strings.Join(lines, "\n")
}

// formatJSON handles JSON formatting
func (f *Formatter) formatJSON(text string) string {
	text = strings.TrimSpace(text)
	
	lines := strings.Split(text, "\n")
	
	// Remove trailing whitespace from each line but preserve internal structure
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	
	// Remove leading and trailing empty lines
	lines = trimEmptyLines(lines)
	
	return strings.Join(lines, "\n")
}

// formatCSV handles CSV/table formatting
func (f *Formatter) formatCSV(text string) string {
	text = strings.TrimSpace(text)
	
	lines := strings.Split(text, "\n")
	
	// Remove trailing whitespace from each line
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	
	// Remove leading and trailing empty lines
	lines = trimEmptyLines(lines)
	
	return strings.Join(lines, "\n")
}

// formatPassword handles password/token formatting
func (f *Formatter) formatPassword(text string) string {
	// For passwords, just strip all whitespace and trim
	text = strings.TrimSpace(text)
	
	// Remove all newlines and unnecessary whitespace
	text = strings.Join(strings.Fields(text), "")
	
	return text
}

// removeLineNumbers removes line number markers from code
func removeLineNumbers(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	
	// Pattern: pipe-style "| 1 code" or simple "42 code" (one separator space)
	lineNumberPattern := regexp.MustCompile(`^(\|\s+\d+\s+|\d+ )`)
	
	for _, line := range lines {
		// Remove line number prefix if present
		cleanedLine := lineNumberPattern.ReplaceAllString(line, "")
		result = append(result, cleanedLine)
	}
	
	return strings.Join(result, "\n")
}

// findMinIndentation finds the minimum indentation level across non-empty lines
func findMinIndentation(lines []string) int {
	minIndent := -1
	
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue // Skip empty lines
		}
		
		indent := 0
		for _, char := range line {
			if char == ' ' {
				indent++
			} else if char == '\t' {
				indent += 4 // Treat tab as 4 spaces for calculation
			} else {
				break
			}
		}
		
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}
	
	if minIndent == -1 {
		minIndent = 0
	}
	
	return minIndent
}

// trimEmptyLines removes leading and trailing empty lines
func trimEmptyLines(lines []string) []string {
	// Remove leading empty lines
	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	
	// Remove trailing empty lines
	end := len(lines) - 1
	for end >= start && strings.TrimSpace(lines[end]) == "" {
		end--
	}
	
	if start > end {
		return []string{}
	}
	
	return lines[start : end+1]
}

// MaskText returns masked version of text (for password display)
func MaskText(text string) string {
	if len(text) <= 4 {
		return "••••"
	}
	
	// Show first 2 and last 2 characters
	masked := text[:2] + strings.Repeat("•", len(text)-4) + text[len(text)-2:]
	return masked
}
