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
	contentType := f.opts.ContentType
	if contentType == Auto {
		contentType = DetectContentType(text)
	}

	switch contentType {
	case Code:
		return f.formatCode(text)
	case Password:
		return f.formatPassword(text)
	default:
		// Prose, Slack, JSON, CSV all get the same whitespace cleanup.
		return trimContent(text)
	}
}

// trimContent strips CRLF, trims trailing whitespace per line, and removes
// leading/trailing blank lines. Used by Prose, JSON, and CSV formatters.
func trimContent(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Join(trimEmptyLines(lines), "\n")
}

// formatCode handles code-specific formatting.
func (f *Formatter) formatCode(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	if f.opts.RemoveLineNumbers {
		text = removeLineNumbers(text)
	}

	lines := strings.Split(text, "\n")

	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}

	lines = trimEmptyLines(lines)
	if len(lines) == 0 {
		return ""
	}

	lines = removeFences(lines)
	lines = removeQuotePrefix(lines)
	lines = trimEmptyLines(lines)
	if len(lines) == 0 {
		return ""
	}

	// Strip global leading indent when ALL non-empty lines share it.
	// Falls back to terminal-copy detection when first line is at column 0
	// but all subsequent lines carry the same artifact indent.
	minIndent := findMinIndentation(lines)
	if minIndent == 0 {
		minIndent = detectTerminalCopyIndent(lines)
	}

	if minIndent > 0 {
		for i, line := range lines {
			lines[i] = stripLeadingN(line, minIndent)
		}
	}

	return strings.Join(lines, "\n")
}

// formatPassword collapses all whitespace so a split JWT becomes one token.
func (f *Formatter) formatPassword(text string) string {
	return strings.Join(strings.Fields(text), "")
}

// detectTerminalCopyIndent identifies the common artifact where only the first
// line is at column 0 (copied from after the shell prompt) while every
// subsequent non-empty line carries the same indent N from the terminal layout.
// Returns N to strip, or 0 if the pattern doesn't match.
func detectTerminalCopyIndent(lines []string) int {
	var nonEmpty []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty = append(nonEmpty, l)
		}
	}
	if len(nonEmpty) < 2 {
		return 0
	}
	// First line must be at column 0.
	if leadingIndent(nonEmpty[0]) != 0 {
		return 0
	}
	// All other lines must share the same non-zero indent.
	indent := leadingIndent(nonEmpty[1])
	if indent == 0 {
		return 0
	}
	for _, l := range nonEmpty[2:] {
		if leadingIndent(l) != indent {
			return 0
		}
	}
	return indent
}

// leadingIndent returns the number of leading spaces (tabs count as 1).
func leadingIndent(s string) int {
	count := 0
	for _, c := range s {
		if c == ' ' || c == '\t' {
			count++
		} else {
			break
		}
	}
	return count
}

// stripLeadingN removes up to n leading whitespace characters from s,
// handling both spaces and tabs correctly without converting between them.
func stripLeadingN(s string, n int) string {
	stripped := 0
	for i, c := range s {
		if stripped >= n {
			return s[i:]
		}
		if c == ' ' || c == '\t' {
			stripped++
		} else {
			break
		}
	}
	if stripped >= n {
		return s[stripped:]
	}
	return s
}

// removeLineNumbers removes line number markers from code.
// Handles three styles:
//   - Pipe:    "| 1 code" / "| 42 code"
//   - Aligned: "98  code" / "100 code"  (Gemini — all code at same column)
//   - Simple:  "1 code"   / "42 code"   (1-space separator, no column alignment)
func removeLineNumbers(text string) string {
	lines := strings.Split(text, "\n")

	// Exactly one space after the digit — \s+ would eat code indentation.
	pipePattern := regexp.MustCompile(`^\|\s*\d+ `)
	barePrefix := regexp.MustCompile(`^(\d+)( +)`)

	var nonEmpty []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty = append(nonEmpty, l)
		}
	}
	if len(nonEmpty) == 0 {
		return text
	}

	pipeCount := 0
	for _, l := range nonEmpty {
		if pipePattern.MatchString(l) {
			pipeCount++
		}
	}
	if pipeCount == len(nonEmpty) {
		var out []string
		for _, l := range lines {
			out = append(out, pipePattern.ReplaceAllString(l, ""))
		}
		return strings.Join(out, "\n")
	}

	// All non-empty lines must start with digits + spaces, OR be just digits
	// (a line number with no content — happens when the original source had a
	// blank code line that the renderer numbered but didn't pad).
	bareDigitsOnly := regexp.MustCompile(`^\d+$`)
	maxDigits := 0
	for _, l := range nonEmpty {
		if m := barePrefix.FindStringSubmatch(l); m != nil {
			if len(m[1]) > maxDigits {
				maxDigits = len(m[1])
			}
			continue
		}
		if m := bareDigitsOnly.FindStringSubmatch(l); m != nil {
			if len(m[0]) > maxDigits {
				maxDigits = len(m[0])
			}
			continue
		}
		return text
	}

	// Detect column-aligned (Gemini) style: every line's first maxDigits+1
	// characters are all digits-then-spaces with no non-whitespace intruding.
	// Bare-digit lines (e.g. "46" for a blank source line) are accepted as
	// part of the alignment — they'll strip to a blank line below.
	stripLen := maxDigits + 1
	aligned := true
	for _, l := range nonEmpty {
		if len(l) < stripLen {
			if bareDigitsOnly.MatchString(l) {
				continue
			}
			aligned = false
			break
		}
		prefix := l[:stripLen]
		seenSpace := false
		ok := true
		for _, c := range prefix {
			switch {
			case c >= '0' && c <= '9':
				if seenSpace {
					ok = false
				}
			case c == ' ':
				seenSpace = true
			default:
				ok = false
			}
			if !ok {
				break
			}
		}
		if !ok || !seenSpace {
			aligned = false
			break
		}
	}

	var out []string
	if aligned {
		for _, l := range lines {
			if strings.TrimSpace(l) == "" {
				out = append(out, l)
				continue
			}
			if len(l) >= stripLen {
				out = append(out, l[stripLen:])
			} else {
				// Bare line number shorter than stripLen — emit as a blank line.
				out = append(out, "")
			}
		}
	} else {
		for _, l := range lines {
			cleaned := barePrefix.ReplaceAllString(l, "")
			// A line that was just digits with no trailing space also drops to blank.
			if cleaned == l && bareDigitsOnly.MatchString(strings.TrimSpace(l)) {
				cleaned = ""
			}
			out = append(out, cleaned)
		}
	}
	return strings.Join(out, "\n")
}

// removeFences strips opening/closing markdown code fence lines.
func removeFences(lines []string) []string {
	fencePattern := regexp.MustCompile("^```")
	if len(lines) < 2 {
		return lines
	}
	if fencePattern.MatchString(strings.TrimSpace(lines[0])) &&
		fencePattern.MatchString(strings.TrimSpace(lines[len(lines)-1])) {
		return lines[1 : len(lines)-1]
	}
	return lines
}

// removeQuotePrefix strips a uniform `> ` prefix when every non-empty line has it.
func removeQuotePrefix(lines []string) []string {
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "> ") && line != ">" {
			return lines
		}
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = strings.TrimPrefix(strings.TrimPrefix(line, "> "), ">")
	}
	return out
}

// findMinIndentation returns the minimum leading-whitespace count across all
// non-empty lines. Tabs and spaces both count as 1 character so that
// tab-indented code is handled without converting to spaces.
func findMinIndentation(lines []string) int {
	min := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n := leadingIndent(line)
		if min == -1 || n < min {
			min = n
		}
	}
	if min < 0 {
		return 0
	}
	return min
}

// trimEmptyLines removes leading and trailing blank lines.
func trimEmptyLines(lines []string) []string {
	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines) - 1
	for end >= start && strings.TrimSpace(lines[end]) == "" {
		end--
	}
	if start > end {
		return []string{}
	}
	return lines[start : end+1]
}

// MaskText returns a masked version of text for preview display.
func MaskText(text string) string {
	if len(text) <= 4 {
		return "••••"
	}
	return text[:2] + strings.Repeat("•", len(text)-4) + text[len(text)-2:]
}
