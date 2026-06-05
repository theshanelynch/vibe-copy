# vibecopy

Smart clipboard formatter for developers. Intelligently strips formatting cruft from terminal output while preserving semantic structure. Perfect for copying code, prose, tokens, and data from Claude, Gemini, and other LLM interfaces.

## Features

- **Intelligent content detection** - Automatically identifies code, JSON, CSV, prose, and passwords
- **Type-specific formatting** - Applies appropriate whitespace rules based on content type
- **Line number removal** - Strips line numbers from Gemini and LLM-generated code
- **Password masking** - Shows masked preview for sensitive tokens
- **Interactive preview** - Review changes before copying
- **Zero dependencies** - Single binary, no runtime requirements
- **Lightning fast** - Processes most clipboards in <100ms

## Installation

### Homebrew (Coming Soon)
```bash
brew install theshanelynch/vibecopy/vibecopy
```

### From Source
```bash
git clone https://github.com/theshanelynch/vibe-copy
cd vibe-copy
make build
sudo make install  # Installs to /usr/local/bin
```

## Usage

### Basic Usage (Interactive Preview)
Simply trigger with your configured keybind or run:
```bash
vibecopy
```

This will:
1. Read your clipboard
2. Auto-detect content type
3. Show an interactive preview
4. Let you select the content type if needed
5. Copy the cleaned content back to clipboard on ENTER

### Command Line Options

```bash
# Skip preview and copy directly
vibecopy --no-preview

# Force specific content type
vibecopy --type code
vibecopy --type json
vibecopy --type prose

# Reveal passwords in preview
vibecopy --reveal

# Show version
vibecopy --version
```

## Configuration

Configuration file: `~/.config/vibecopy/config.json`

```json
{
  "preview_enabled": true,
  "keybind": "ctrl-c",
  "password_mask_enabled": true,
  "default_type": "auto"
}
```

## Supported Content Types

- **Code** - Strips trailing whitespace, removes line numbers, preserves indentation
- **Prose** - Removes leading/trailing newlines, preserves paragraph structure
- **JSON** - Removes trailing whitespace, preserves structure
- **CSV** - Preserves row/column structure, removes trailing whitespace
- **Password/Token** - Removes all formatting, shows masked in preview

## Examples

### Copy from Claude Code Output
```
Terminal output with leading indentation:
    > const x = 5;
    > console.log(x);

After vibecopy:
const x = 5;
console.log(x);
```

### Copy from Gemini with Line Numbers
```
1 function test() {
2   return true;
3 }

After vibecopy:
function test() {
  return true;
}
```

### Copy Multiline Password
```
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9
.eyJzdWIiOiIxMjM0NTY3ODkwIn0
.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c

After vibecopy:
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c
```

## Development

### Running Tests
```bash
make test
```

### Building
```bash
make build
```

### Building for Distribution
```bash
make build-macos
```

## Phase Roadmap

- **Phase 1 (Current)** - Core formatting logic, CLI, terminal preview
- **Phase 2** - Native macOS GUI popup, configuration UI, integration with cmux
- **Phase 3** - Claude API integration for context-aware formatting, advanced heuristics

## Contributing

Contributions welcome! Please:
1. Fork the repo
2. Create a feature branch
3. Add tests for new functionality
4. Submit a pull request

## License

MIT License - see LICENSE file for details

## Acknowledgments

Inspired by the pain of copying from LLM terminals. Thanks to the developers of shottr, cmux, and iTerm2 for UI/UX inspiration.

---

Made with ❤️ for developers by Shane Lynch
