# Menu bar app + popup preview window — implementation plan

## Why this exists

The Go daemon at `Vibecopy.app/Contents/MacOS/vibecopy` does the formatting
work, but the user has no visible signal that Vibecopy is alive, no way to
pause it, no history of what got cleaned, and no chance to revert a bad auto-
detection. The premium-gap eval flagged both items as P1:

- **Menu bar icon** — premium feel, non-blocking ("Vibecopy is running, here's
  what it just cleaned, pause/quit available")
- **Popup preview** — see-the-diff confirmation after each Opt+C, with a
  Revert button if vibecopy guessed the content type wrong

This plan ships both as a single Swift companion process bundled inside
`Vibecopy.app`.

## Decisions made up-front (so Sonnet doesn't have to)

### 1. Architecture: one bundle, two binaries, one launchd agent

```
/Applications/Vibecopy.app/
  Contents/
    Info.plist              # CFBundleExecutable = "VibecopyMenu"
    MacOS/
      VibecopyMenu          # Swift — menu bar + preview window
      vibecopy              # Go daemon (already exists)
    PkgInfo
    Resources/
```

- `VibecopyMenu` is the bundle's **principal executable** — what launchd runs
- It shows the menu bar icon (NSStatusItem)
- On startup it `posix_spawn`s the Go daemon (`vibecopy --daemon`) as a child
- Both processes share the bundle's TCC identity (`com.vibecopy.daemon`),
  so accessibility grant on the bundle covers the daemon
- When user clicks "Quit Vibecopy" in the menu bar, VibecopyMenu kills the
  daemon child and exits

This swap (menu bar becomes the launchd target instead of the daemon)
means the existing `LaunchAgents/com.vibecopy.daemon.plist` needs its
`ProgramArguments` updated to point at `VibecopyMenu`.

### 2. IPC: file-based JSON (not sockets)

Two files in `~/.cache/vibecopy/`:

**`state.json`** — daemon → menu bar (written by daemon after every action)
```json
{
  "running": true,
  "started_at": "2026-06-08T09:00:00Z",
  "last_ops": [
    {
      "type": "Code",
      "original_bytes": 1234,
      "cleaned_bytes": 1100,
      "saved_bytes": 134,
      "timestamp": "2026-06-08T10:30:00Z",
      "original_preview": "first 200 chars of original…",
      "cleaned_preview":  "first 200 chars of cleaned…"
    }
  ]
}
```
- Ring buffer: keep last 5 ops, drop oldest
- Daemon writes atomically (write to `.tmp`, then `rename`)
- Menu bar uses FSEvents (via `kqueue` or `DispatchSource`) to watch for
  changes — no polling

**`control.json`** — menu bar → daemon (written by menu bar on user action)
```json
{
  "paused": false,
  "revert_requested_id": "uuid-of-last-op-or-null"
}
```
- Daemon reads on every hotkey fire. If `paused: true` → fire a "paused"
  notification, skip processing
- If `revert_requested_id` is non-null and matches the last op's id, daemon
  writes the `original_preview`'s full content back to clipboard and clears
  the field

Why files instead of sockets: simpler, no socket lifecycle to manage, both
processes can crash and restart without losing state, easy to inspect with
`cat` during debugging.

### 3. Preview UX: non-blocking with revert (NOT blocking confirmation)

Flow on Opt+C:
1. Daemon does its thing immediately — clean is on clipboard within 100ms.
2. Daemon writes the op to `state.json`.
3. Menu bar app observes the state change, opens a small native window:
   - Top-left corner of screen (always-on-top)
   - Shows: detected content type, size delta, and a tiny diff preview
   - Two buttons: **Revert** (writes original back to clipboard) and
     **Dismiss** (close window)
   - Auto-dismisses after 3 seconds if no interaction
4. User can immediately `Cmd+V` to paste — preview is informational, doesn't
   block the flow

This threads the needle between "see the diff" and "don't break the
two-keystroke flow." Matches shottr's screenshot UX exactly: save
immediately, show preview popup, user can edit/discard async.

### 4. Build: swiftc in Makefile (no Xcode project)

```makefile
build-swift:
	swiftc -O -o Vibecopy.app/Contents/MacOS/VibecopyMenu \
	  swift/main.swift \
	  swift/MenuBarController.swift \
	  swift/PreviewWindow.swift \
	  swift/StateWatcher.swift \
	  -framework Cocoa -framework SwiftUI \
	  -target arm64-apple-macos11

build-app: build-swift
	# ... existing Go build + Info.plist + signing
```

Swift source lives in `swift/` directory. No Package.swift, no Xcode
project. Single `swiftc` invocation per file → bundle output. Apple's Xcode
Command Line Tools (which every macOS dev already has) is the only
prerequisite. CI can install with `xcode-select --install`.

### 5. Tests strategy

**What's testable (automated):**
- Go-side state write atomicity (write `.tmp` + rename, never partial)
- Go-side state ring buffer (5 ops max, oldest dropped)
- Go-side control file read + paused-flag behavior
- Go-side revert command handling
- JSON schema round-trip

**What's NOT testable cleanly (manual smoke):**
- Menu bar icon rendering
- Preview window auto-dismiss timing
- FSEvents file-change detection latency
- Swift code correctness (no XCTest setup — keep the Swift small enough to
  audit by reading)

We accept the Swift side has no unit tests. The Go side gets fixtures + the
existing TestFixtures table, plus new TestStateWriter, TestControlReader,
TestRevertHandler.

## Sub-plans

### Phase 1 — Go-side IPC scaffolding (~1.5 hrs)

New file: `state.go` (Go)
- `type OpRecord struct { ID, Type, OriginalBytes, CleanedBytes, ... }`
- `type State struct { Running bool; LastOps []OpRecord }`
- `func WriteState(s State) error` — atomic write to
  `~/.cache/vibecopy/state.json` via tmp + rename
- `func ReadControl() (Control, error)` — read
  `~/.cache/vibecopy/control.json` (return zero-value if missing)
- `type Control struct { Paused bool; RevertRequestedID string }`

Modify `daemon.go::handleHotkey`:
- Before processing: read control file. If paused, fire "Paused" notification
  and return.
- After successful clean: build OpRecord, append to ring buffer (keep last 5),
  write state.json.
- If control.RevertRequestedID matches the just-completed op's ID: write
  original back to clipboard, clear the field.

New tests in `state_test.go`:
- `TestWriteStateAtomic` — writes complete or not at all
- `TestRingBufferCap` — never exceeds 5 entries
- `TestReadControlMissing` — returns zero Control, no error
- `TestReadControlPaused` — parses correctly
- `TestRevertFlowSemantics` — revert clears the request field

Acceptance: existing daemon flow still works (manual smoke); state.json
appears in `~/.cache/vibecopy/` after each Opt+C with the right shape.

### Phase 2 — Swift menu bar app (~3 hrs)

`swift/main.swift`:
```swift
import Cocoa
let app = NSApplication.shared
app.setActivationPolicy(.accessory)  // matches LSUIElement=true
let delegate = AppDelegate()
app.delegate = delegate
app.run()
```

`swift/AppDelegate.swift`:
- On `applicationDidFinishLaunching`:
  - Spawn `vibecopy --daemon` as child process (Process API)
  - Create `MenuBarController`
  - Create `StateWatcher` pointed at `~/.cache/vibecopy/state.json`
  - Wire watcher → controller
- On `applicationWillTerminate`: kill the daemon subprocess cleanly

`swift/MenuBarController.swift`:
- NSStatusItem with a custom icon (use SF Symbol "doc.on.clipboard.fill"
  for now; custom icon later)
- Click → NSMenu with:
  - "Vibecopy — running" (status label, non-interactive)
  - "Pause / Resume" (toggle, writes control.json)
  - separator
  - Last 5 ops as menu items, each shows: type · saved bytes · time
    Clicking an op opens the preview window for that op
  - separator
  - "Open Preferences…" (no-op for now, future TOML editor)
  - "Quit Vibecopy"

`swift/StateWatcher.swift`:
- DispatchSource for file monitoring of `~/.cache/vibecopy/state.json`
- On change: read + decode JSON, call delegate with new State
- Debounce 50ms to coalesce rapid writes

Acceptance: menu bar icon appears, click reveals menu, Pause writes
`control.json` with paused: true and daemon stops processing Opt+C.

### Phase 3 — Swift preview window (~2 hrs)

`swift/PreviewWindow.swift`:
- Lightweight `NSWindow` (style: borderless, floats above all)
- 480pt wide × 200pt tall, top-left corner positioning
- Content (SwiftUI hosted in NSHostingView):
  - Header: content type icon + "Code · cleaned 134 B"
  - Two-pane diff: original (left, dim red) | cleaned (right, normal)
  - Buttons row: "Revert" (writes original back to clipboard via
    control.json) | "Dismiss"
- Auto-dismiss 3000ms after appearing if no interaction
- Window deactivates the active app NOT — `becomesKey = false` so user can
  keep typing

Trigger:
- After StateWatcher fires with a new op (op.timestamp > last shown), open
  the preview window for that op.
- Hide any existing preview before showing new one.

Acceptance: on Opt+C, preview window appears in top-left within ~150ms of
clean, shows correct content, auto-dismisses at 3s, Revert button restores
clipboard.

### Phase 4 — Build system integration (~30 min)

Update Makefile:
- Add `build-swift` target as described above
- `build-app` depends on `build-swift`
- Update `Info.plist` heredoc: `CFBundleExecutable` becomes `VibecopyMenu`
- Update `LaunchAgents/com.vibecopy.daemon.plist` ProgramArguments to point
  at VibecopyMenu (NOT the Go daemon directly)
- `make reset` unchanged (still uses `com.vibecopy.daemon` bundle ID)
- Add `.gitignore` entry for any Swift build artifacts

Acceptance: `make daemon-install` produces a bundle where the menu bar
process is what launchd starts, and the Go daemon is a child of it.

### Phase 5 — Smoke validation checklist (~30 min)

A manual checklist to run after the implementation, since most of the new
code is Swift and can't be unit-tested:

- [ ] `make reset && make daemon-install` works end-to-end
- [ ] Menu bar icon appears within 1s of launch
- [ ] Native accessibility prompt fires on first run
- [ ] After grant, "Vibecopy — running" appears in the menu bar dropdown
- [ ] Opt+C in any app shows preview window in top-left
- [ ] Preview window auto-dismisses at 3s
- [ ] "Revert" in preview window restores the original clipboard contents
- [ ] "Pause" in menu bar dropdown writes control.json + daemon shows "Paused"
      notification on next Opt+C
- [ ] "Resume" toggles back, daemon processes again
- [ ] Last 5 ops appear in menu, click on one re-opens its preview
- [ ] "Quit Vibecopy" kills daemon AND menu bar cleanly
- [ ] After quit, no leftover vibecopy process in `ps aux`
- [ ] Relogin → launchd auto-starts VibecopyMenu → daemon spawned →
      everything restored

## Risks + mitigations

### R1: Spawned-daemon accessibility identity confusion
TCC keys grants on bundle identifier. Both binaries live inside
`Vibecopy.app` and share `CFBundleIdentifier=com.vibecopy.daemon`. The
child daemon should inherit. **Mitigation:** test on a fresh user account
post-implementation. If grant doesn't carry over, fall back to two launchd
plists (one per binary).

### R2: FSEvents latency vs auto-Cmd+C timing
Daemon writes state.json after the clipboard write completes. Preview
window needs to render before user reaches for Cmd+V. **Mitigation:** if
FSEvents has >200ms latency, switch to a Unix domain socket
(`~/.cache/vibecopy/events.sock`) for the daemon → menu bar push.

### R3: Swift binary size bloat
A typical SwiftUI app binary is 3-8 MB. Plus the Go binary (~4 MB) means
the .app totals ~12 MB. Acceptable but not tiny. **Mitigation:** prefer
AppKit over SwiftUI for the status bar item; only use SwiftUI for the
preview window content.

### R4: Preview window placement on multi-monitor
Top-left positioning needs to resolve to the active screen, not always
screen 0. **Mitigation:** use `NSScreen.main` (= screen with key window)
and convert its frame.

### R5: Code signing entitlements
`posix_spawn`ing the daemon child + writing to `~/.cache/` may need
explicit entitlements in a signed build. **Mitigation:** test ad-hoc
signed first (current state). For the eventual paid Developer ID build,
add `com.apple.security.files.user-selected.read-write` if needed.

## What's explicitly NOT in scope

- Preferences UI (separate TOML editor window) — Phase 1.6
- Custom hotkey rebind via menu bar — Phase 1.6 (config file change for now)
- Icon theming / dark-mode tinting — leave default SF Symbol
- Welcome / onboarding screen on first launch — README walkthrough is enough
- Drag-and-drop into the preview window (replace clipboard with a file
  drop) — out of scope
- Sparkle auto-update — Phase 2
- Localized strings — English only for MVP

## Files this plan adds/touches

| File | Action |
|---|---|
| `state.go` | New — State, Control structs + atomic write + read |
| `state_test.go` | New — 5 unit tests as listed above |
| `daemon.go` | Modify `handleHotkey` to read control / write state / handle revert |
| `swift/main.swift` | New |
| `swift/AppDelegate.swift` | New |
| `swift/MenuBarController.swift` | New |
| `swift/PreviewWindow.swift` | New |
| `swift/StateWatcher.swift` | New |
| `Makefile` | Add `build-swift` target; update `build-app` and `Info.plist` heredoc |
| `LaunchAgents/com.vibecopy.daemon.plist` | Update ProgramArguments to VibecopyMenu |
| `.gitignore` | Add Swift build artifacts |
| `README.md` | Add Phase 1.5 mention (menu bar + preview) |

## Implementation handoff to Sonnet

This plan is self-contained. A Sonnet implementation agent should:

1. Implement **Phase 1** (Go IPC) completely with tests passing before
   moving on. This is the foundation.
2. Implement **Phase 2** (Swift menu bar) and validate via smoke check.
3. Implement **Phase 3** (Swift preview window).
4. **Phase 4** (build integration) — be careful with the Info.plist
   `CFBundleExecutable` swap; manually verify with `codesign -dv` after.
5. Run the **Phase 5** checklist before declaring done.

Hand back: a single PR with all 4 phases, plus a smoke-checklist results
markdown summary in `.plans/menu-bar-preview-results.md`.

Estimated total: 7-8 hours of focused work.
