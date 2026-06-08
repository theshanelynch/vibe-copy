# Installation Guide

## macOS .app Bundle (Recommended for GUI/Accessibility)

The .app bundle installs Vibecopy as a native macOS agent application:

```bash
make install-app
```

This builds and installs `Vibecopy.app` to `/Applications/Vibecopy.app`.

**Why .app?** macOS Accessibility permissions require the executable to be registered as an application bundle. When you register a hotkey listener, macOS will prompt for Accessibility access with "Vibecopy" displayed by name (not as a bare binary path). The bundle also supports future GUI enhancements.

**Launch:**
- GUI: Open `/Applications/Vibecopy.app` from Finder
- CLI: `/Applications/Vibecopy.app/Contents/MacOS/vibecopy --daemon`

## CLI Binary Install

For CLI-only usage without GUI or accessibility integration:

```bash
make install
```

Installs to `~/.local/bin/vibecopy`. Add `~/.local/bin` to your `$PATH` if needed.

```bash
make install-system
```

Installs to `/usr/local/bin/vibecopy` (requires `sudo`).

## Build Targets

| Target | Output | Purpose |
|--------|--------|---------|
| `make build` | `./vibecopy` | Binary for current platform |
| `make build-app` | `./Vibecopy.app/` | .app bundle (no install) |
| `make build-macos` | `./vibecopy-amd64`, `./vibecopy-arm64` | Cross-platform binaries |

## Uninstall

Remove the .app:
```bash
rm -rf /Applications/Vibecopy.app
```

Remove the binary:
```bash
rm ~/.local/bin/vibecopy          # if using user install
sudo rm /usr/local/bin/vibecopy   # if using system install
```
