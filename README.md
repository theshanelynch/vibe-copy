# vibecopy

A macOS clipboard cleaner for developers. Strips line numbers from Gemini-style
output, reassembles multi-line JWTs, removes trailing whitespace from code,
preserves emoji in Slack messages, and gets out of your way. One keystroke,
zero context switches.

## How it works

1. Select text in any app
2. Press **`Opt+C`** — vibecopy copies the selection, detects the content
   type, formats it, writes the cleaned version back to the clipboard, and
   shows a native macOS notification
3. Press **`Cmd+V`** to paste the cleaned content

That's it. Two keystrokes total, no terminal involved.

## What it cleans

| Content type | Behavior |
|---|---|
| **Code** | Strips trailing whitespace, removes line numbers (Gemini-style `42  func`, pipe `\| 1 func`, simple `1 func`), drops markdown fences (` ``` `), removes `> ` quote prefixes, normalizes common block indentation, fixes terminal-copy artifact indent |
| **Prose / Email** | Removes leading/trailing blank lines, trims per-line trailing whitespace, preserves paragraph breaks and emoji |
| **JSON** | Same whitespace cleanup as prose; structure preserved |
| **CSV** | Preserves row/column structure; cleans trailing whitespace |
| **Slack** | Same as prose — preserves `@mentions`, `#channels`, `:emoji:` shortcodes, unicode emoji |
| **Password / Token** | Joins multi-line JWTs/keys into a single line, no whitespace |

Detection is automatic via heuristics on the clipboard content.

## Install

### Via Homebrew (preferred — coming soon)

```bash
brew tap theshanelynch/vibe-copy https://github.com/theshanelynch/vibe-copy
brew install vibecopy
brew services start vibecopy
```

### From source

```bash
git clone https://github.com/theshanelynch/vibe-copy
cd vibe-copy
make daemon-install
```

This builds the `Vibecopy.app` bundle, installs to `/Applications`, loads
the launchd plist, and starts the daemon.

## First-run permission flow

The first time the daemon runs, macOS shows a native prompt:

> Vibecopy would like to control this computer using accessibility features.

Click **Open System Settings**. Vibecopy is already listed in the
Accessibility pane — just toggle it **ON**. The daemon polls every 500ms and
picks up the grant within a second, then fires a "Ready" notification.

If you don't trust the binary (it's ad-hoc signed, not Apple-Developer-ID
signed), macOS Gatekeeper may warn on first launch — right-click
`Vibecopy.app` → Open the first time.

## Daily use

After install, the daemon runs in the background. You just use `Opt+C`.

Optionally check status:

```bash
make daemon-status    # state + recent logs
tail -f /tmp/vibecopy.log
```

If you ever need to stop/restart:

```bash
make daemon-stop
make daemon-start
make daemon-restart
```

## Uninstall

```bash
make daemon-uninstall     # remove launchd entry
rm -rf /Applications/Vibecopy.app
make reset                # clear macOS accessibility grant
```

The `make reset` step opens Accessibility settings so you can click `−` on
the Vibecopy row — Apple doesn't expose an API to remove the row
programmatically.

## CLI mode (debug)

For testing and corpus review, the binary also runs without the daemon:

```bash
vibecopy                          # read clipboard, show interactive preview, write on ENTER
vibecopy --print                  # format clipboard → stdout, no clipboard write
vibecopy --fixture jwt-token      # load testdata/jwt-token.txt instead of clipboard
vibecopy --list-fixtures          # show available test fixtures
vibecopy --type code              # force a specific content type
vibecopy --version
```

## How it's built

- **Go binary** with cgo bindings to native macOS APIs:
  - `AXIsProcessTrustedWithOptions` for the permission prompt
  - `CGEventPost` (private event source) for the synthetic Cmd+C
  - `NSPasteboard.changeCount` for clipboard-change detection
  - `NSUserNotificationCenter` for native notifications attributed to Vibecopy.app
  - `golang.design/x/hotkey` (wraps Carbon `RegisterEventHotKey`) for the global `Opt+C` listener
- **Vibecopy.app** bundle with `LSUIElement=true` (agent-style, no dock icon)
- **launchd** for daemon lifecycle (`brew services start vibecopy` uses the same path)
- **Ad-hoc code signing** during build for stable bundle identity across rebuilds
- **24+ golden-file test fixtures** in `testdata/` covering each content type
  plus edge cases (Gemini line numbers with blank source lines, terminal-copy
  indent artifacts, multi-line JWTs, etc.)

## Limitations

- macOS-only (Carbon hotkey + AppKit APIs are macOS-specific)
- First-launch Gatekeeper warning until proper Apple Developer ID code
  signing is in place
- Clipboards over 5MB are skipped (logged + notified, content unchanged) —
  avoids locking up the daemon on accidental paste of huge logs
- Non-text clipboard contents (images, file refs) are silently ignored
- The `Opt+C` hotkey shadows the macOS default for `ç`. To rebind to a
  different chord, edit `daemon.go` (proper config-file rebinding is a
  planned addition).

## License

MIT.

## Acknowledgments

Born from daily friction copying from Claude, Gemini, and other LLM terminals.
Inspired by shottr, Maccy, and Rectangle for the menu-bar / hotkey UX model.
