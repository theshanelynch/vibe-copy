# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make build          # Build binary for current platform → ./vibecopy
make test           # Run tests with coverage
make test-verbose   # Run tests with verbose output
make run            # Build and run
make fmt            # Format Go code
make vet            # Run go vet
make lint           # Run golangci-lint (must be installed)
make install        # Build and install to ~/.local/bin
make install-system # Build and install to /usr/local/bin (requires sudo)
make clean          # Remove build artifacts
```

Run a single test by name:
```bash
go test -run TestFormatCode ./...
```

## Architecture

All code lives in `package main` — this is intentionally a single-package CLI binary.

**Data flow:** clipboard read → content-type detection → formatting → interactive preview → clipboard write

**Key types** (`types.go`):
- `ContentType` — enum: `Auto`, `Code`, `Prose`, `JSON`, `CSV`, `Password`
- `FormatOptions` — holds `ContentType`, `MaskPasswords`, `RemoveLineNumbers`
- `DetectContentType(text)` — heuristic detection via entropy scoring, JSON prefix/suffix check, CSV delimiter consistency, and code pattern regexes

**Formatter** (`formatter.go`):
- `Formatter.Format()` dispatches to `formatCode`, `formatProse`, `formatJSON`, `formatCSV`, `formatPassword`
- Code formatting strips trailing whitespace, removes line numbers (pipe-style `| 1` and bare `42 `), and normalises block indentation via `findCommonBlockIndent` — which only strips shared leading indent when ≥2 lines share the minimum (prevents collapsing intentional single-line indentation)
- Password formatting collapses all whitespace into a single token (for multi-line JWT reassembly)

**Clipboard** (`clipboard.go`):
- Thin wrapper around `github.com/atotto/clipboard`; `ClipboardManager` exposes `Read`, `Write`, and a convenience `ProcessClipboard`

**Interactive preview** (`main.go` → `showPreview`):
- ANSI-cleared terminal loop; single-char input switches content type and re-renders; ENTER copies and exits
- Preview truncates to 10 lines / 80 chars to fit terminals

## Roadmap context

- Phase 1 (current): core CLI formatter
- Phase 2: native macOS GUI popup, cmux integration
- Phase 3: Claude API integration for context-aware formatting
