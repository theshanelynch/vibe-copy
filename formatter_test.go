package main

import (
	"testing"
)

func TestFormatPassword(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "Password with line breaks",
			input: `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9
.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9l
IiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0`,
			expected: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultFormatOptions()
			opts.ContentType = Password
			f := NewFormatter(opts)
			result := f.Format(tt.input)
			if result != tt.expected {
				t.Errorf("got %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFormatCode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "Code with indentation and trailing spaces",
			input: `def hello():
    print("world")
    for i in range(10):
        print(i)`,
			expected: `def hello():
    print("world")
    for i in range(10):
        print(i)`,
		},
		{
			name: "Code with line numbers",
			input: `1 function test() {
2   return true;
3 }`,
			expected: `function test() {
  return true;
}`,
		},
		{
			name: "Code with pipe-style line numbers",
			input: `| 1 const x = 5;
| 2 console.log(x);`,
			expected: `const x = 5;
console.log(x);`,
		},
		{
			name: "Code with leading/trailing empty lines",
			input: `

function test() {
  return true;
}

`,
			expected: `function test() {
  return true;
}`,
		},
		{
			name: "Mixed indentation (first line at column 0, inner block indented)",
			input: `const x = {
    key: "value",
    nested: {
        deep: true
    }
};`,
			expected: `const x = {
    key: "value",
    nested: {
        deep: true
    }
};`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultFormatOptions()
			opts.ContentType = Code
			f := NewFormatter(opts)
			result := f.Format(tt.input)
			if result != tt.expected {
				t.Errorf("got:\n%q\nwant:\n%q", result, tt.expected)
			}
		})
	}
}

func TestFormatProse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "Email with leading and trailing newlines",
			input: `

This is a paragraph from an email.
It has multiple lines.

This is a second paragraph.

`,
			expected: `This is a paragraph from an email.
It has multiple lines.

This is a second paragraph.`,
		},
		{
			name: "Prose with trailing spaces",
			input: `First line with trailing space   
Second line with trailing spaces  
Third line`,
			expected: `First line with trailing space
Second line with trailing spaces
Third line`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultFormatOptions()
			opts.ContentType = Prose
			f := NewFormatter(opts)
			result := f.Format(tt.input)
			if result != tt.expected {
				t.Errorf("got:\n%q\nwant:\n%q", result, tt.expected)
			}
		})
	}
}

func TestFormatJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "Formatted JSON",
			input: `{
  "name": "John",
  "age": 30,
  "active": true
}`,
			expected: `{
  "name": "John",
  "age": 30,
  "active": true
}`,
		},
		{
			name: "JSON with trailing whitespace",
			input: `{  
  "key": "value"  
}`,
			expected: `{
  "key": "value"
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultFormatOptions()
			opts.ContentType = JSON
			f := NewFormatter(opts)
			result := f.Format(tt.input)
			if result != tt.expected {
				t.Errorf("got:\n%q\nwant:\n%q", result, tt.expected)
			}
		})
	}
}

func TestFormatCSV(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "CSV with trailing whitespace",
			input: `Name,Age,City  
John,30,NYC  
Jane,25,LA`,
			expected: `Name,Age,City
John,30,NYC
Jane,25,LA`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultFormatOptions()
			opts.ContentType = CSV
			f := NewFormatter(opts)
			result := f.Format(tt.input)
			if result != tt.expected {
				t.Errorf("got:\n%q\nwant:\n%q", result, tt.expected)
			}
		})
	}
}

func TestDetectContentType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected ContentType
	}{
		{
			name:     "JSON object",
			input:    `{"key": "value"}`,
			expected: JSON,
		},
		{
			name:     "CSV data",
			input:    "Name,Age,City\nJohn,30,NYC\nJane,25,LA",
			expected: CSV,
		},
		{
			name:     "Code with braces",
			input:    "function test() { return true; }",
			expected: Code,
		},
		{
			name:     "Password/token",
			input:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9abcDEF123456",
			expected: Password,
		},
		{
			name:     "Plain prose",
			input:    "This is just plain text with no special characters.",
			expected: Prose,
		},
		{
			name: "Slack message with mentions, channels, and emojis",
			input: `
Hey @sarah and @tom — shipped the fix to #backend-infra :rocket: :white_check_mark:

The API latency is back to normal. Turns out it was the Redis connection pool exhaustion we suspected.

cc @keir for the post-mortem doc — see the thread in #incidents :eyes:
`,
			expected: Slack,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectContentType(tt.input)
			if result != tt.expected {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestMaskText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Long token",
			input:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
			expected: "ey••••••••••••••••••••••••••••••••J9",
		},
		{
			name:     "Short password",
			input:    "abc",
			expected: "••••",
		},
		{
			name:     "4-char password",
			input:    "abcd",
			expected: "••••",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskText(tt.input)
			if result != tt.expected {
				t.Errorf("got %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestRemoveLineNumbers(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "Simple line numbers",
			input: `1 line one
2 line two
3 line three`,
			expected: `line one
line two
line three`,
		},
		{
			name: "Multi-digit line numbers",
			input: `99 const x = 5;
100 console.log(x);
101 return x;`,
			expected: `const x = 5;
console.log(x);
return x;`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := removeLineNumbers(tt.input)
			if result != tt.expected {
				t.Errorf("got:\n%q\nwant:\n%q", result, tt.expected)
			}
		})
	}
}

func TestFindMinIndentation(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		expected int
	}{
		{
			name:     "No indentation",
			lines:    []string{"line1", "line2", "line3"},
			expected: 0,
		},
		{
			name:     "Consistent 4-space indentation",
			lines:    []string{"    line1", "    line2", "    line3"},
			expected: 4,
		},
		{
			name:     "Mixed indentation",
			lines:    []string{"line1", "  line2", "    line3"},
			expected: 0,
		},
		{
			name:     "Empty lines ignored",
			lines:    []string{"  line1", "", "  line2", "    line3"},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findMinIndentation(tt.lines)
			if result != tt.expected {
				t.Errorf("got %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestTrimEmptyLines(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		expected []string
	}{
		{
			name:     "All empty",
			lines:    []string{"", "", ""},
			expected: []string{},
		},
		{
			name:     "Leading and trailing empty",
			lines:    []string{"", "content1", "content2", ""},
			expected: []string{"content1", "content2"},
		},
		{
			name:     "No empty lines",
			lines:    []string{"content1", "content2"},
			expected: []string{"content1", "content2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := trimEmptyLines(tt.lines)
			if !slicesEqual(result, tt.expected) {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
