# vibecopy MVP Plan

## Background — why this tool exists

Copying output from Claude, Gemini, and other LLM terminals is broken.
Newlines get mangled, trailing whitespace ruins code, multi-line JWTs are
unusable, line numbers from Gemini output pollute the clipboard. iTerm2 has a
partial "trim trailing whitespace" toggle but it's not universal, not
content-aware, and not available in other terminals (cmux, Terminal.app, VS
Code's terminal, etc.).

This is a daily pain point. The owner (Shane) hits it repeatedly when copying
from Claude into Gmail, Slack, configs, code, etc.

The product is a **macOS utility that intelligently cleans the clipboard**.
The trigger is a single global hotkey. The cleaning is content-type aware.
The install is one `brew install` line.

## Why this is worth building now

- Engineering-time arbitrage: solo dev with deep Go experience can ship this
  in a week. After AI saturates dev tools, the arbitrage window closes.
- Passive-income asset: ship → Homebrew → minimal maintenance → optional
  donation link.
- Acquisition surface area: cmux, iTerm2, Anthropic might want to absorb it.
- Name and idea are unclaimed.

This is asset #1 in a "crawl → walk → run" build-out. Not the only one, but
the cheapest to ship and easiest to validate.

## What's already built (Phase 1 work — uncommitted on main)

- Go CLI binary, single package, single `vibecopy` executable
- 5 content types implemented end-to-end:
  - **Code** — strips trailing whitespace, line numbers (Gemini-style, pipe-style,
    aligned), markdown fences, quote prefixes, common block indentation,
    handles terminal-copy indent artifact
  - **Prose** — strips trailing whitespace, leading/trailing blank lines, CRLF normalization
  - **JSON** — same whitespace cleanup as Prose; structure preserved
  - **CSV** — same whitespace cleanup as Prose; row/column structure preserved
  - **Password/token** — collapses all whitespace, masks in CLI preview
- Auto-detection: `DetectContentType()` — JSON-first, CSV, Password, Code,
  Slack, Prose fallback
- Slack detection: `:emoji:` + `@mention` + `#channel` heuristics
- 23 golden-file fixtures in `testdata/`, all passing
- Box-UI terminal preview (raw mode, single-keystroke nav) — debug tool only
- CLI flags: `--type`, `--no-preview`, `--print`, `--reveal`, `--version`,
  `--fixture`, `--list-fixtures`
- `make build`, `make test`, `make install`, `make install-system`, `make review`

**Status:** The formatting logic is good. The product UX is missing. That's
what this plan addresses.

## What's missing — the actual MVP gap

The CLI alone is unusable. Nobody is going to switch to a terminal and type
`vibecopy` after every clipboard copy. The keystroke IS the product.

## MVP definition

Three requirements. Nothing else is in the MVP.

1. **`brew install` works**
   Single repo, single source-based formula, `brew tap` + `brew install`
   succeeds on a fresh Mac.

2. **Global hotkey `Opt+C` cleans the clipboard system-wide**
   User selects text anywhere → `Cmd+C` (normal copy) → `Opt+C` → clipboard now
   contains cleaned version. Works in any app (browser, Slack, IDE, terminal,
   Mail).

3. **Preview capability**
   User sees what just happened. Default: **native macOS notification** firing
   after each `Opt+C` showing content-type detected and a one-line summary of
   what was stripped. Existing terminal box-UI preview stays in the binary for
   debugging when run via `vibecopy` bare in a terminal — but it is NOT in the
   hotkey path.

The user flow becomes:
```
1. Select text anywhere
2. Cmd+C       (your normal copy — Maccy also stores this)
3. Opt+C       (daemon fires, cleans, writes back; notification appears)
4. Cmd+V       (paste cleaned content)
```

Three keystrokes total. Zero terminal involvement. Zero shell config changes.

## Architecture decision — Go daemon + native global hotkey

`vibecopy --daemon` runs as a background process. It registers `Opt+C` as a
global hotkey via `golang.design/x/hotkey` (pure-Go bindings to native macOS
Carbon `RegisterEventHotKey` APIs). When the hotkey fires, the daemon reads
`NSPasteboard`, formats via the existing `Formatter`, writes back, and posts a
macOS user notification.

### Why this approach
- Single Go binary, no Swift, no .app bundle, no signing/notarization
- Brew installs the binary AND a launchd plist that auto-starts the daemon at
  login
- Plays clean with Maccy and other clipboard managers (one write per Opt+C,
  no phantom keystrokes from AppleScript hacks)
- Accessibility permission is a one-time grant via System Settings

### What this approach is NOT
- It's **not** a native Swift menubar app. That's a deliberate Phase 2 thing.
  Once Phase 1 ships and the formatting logic is battle-tested, the Swift app
  becomes worth the effort (real NSPasteboard observer, settings UI, optional
  auto-clean-on-Cmd+C).
- It's **not** a Shortcuts.app workflow. We rejected that to avoid the
  AppleScript Cmd+C trick (sketchy permissions, phantom keystrokes, conflicts
  with Maccy) and the user-side setup burden.

### Known risks / unknowns
1. **`golang.design/x/hotkey` actually works** — needs spike to verify
   `Opt+C` registers on macOS 14+ and survives logout/login via launchd.
2. **Opt+C conflicts with `ç` input** — acceptable trade-off, user can rebind.
3. **Accessibility permission UX** — first-run prompt may be confusing. Need
   to document clearly. May need to write a small first-run helper.
4. **Notification permission UX** — similar, first time `osascript display
   notification` fires, macOS prompts.

## What ships

### Code changes
- `daemon.go` (new) — daemon mode, hotkey registration, event loop
- `notify.go` (new) — native macOS notification via `osascript display
  notification` (or a tiny lib like `github.com/martinlindhe/notify`)
- `main.go` — add `--daemon` flag, dispatch to daemon mode
- `go.mod` — add `golang.design/x/hotkey` dependency
- Existing CLI behavior (preview, --print, fixtures) untouched

### Distribution artifacts
- `Formula/vibecopy.rb` in this repo — source-based brew formula
- `LaunchAgents/com.vibecopy.daemon.plist` — installed by brew at
  `~/Library/LaunchAgents/com.vibecopy.daemon.plist`
- Updated `README.md` — install + Opt+C setup walkthrough

### User install/uninstall flow
```bash
# Install
brew tap theshanelynch/vibe-copy https://github.com/theshanelynch/vibe-copy
brew install vibecopy
# Grant accessibility permission when prompted (System Settings > Privacy)
# Daemon auto-starts on next login (or run `vibecopy --daemon &` once now)

# Uninstall (clean)
brew uninstall vibecopy
brew untap theshanelynch/vibe-copy
# Revoke accessibility grant manually if desired
```

## Execution sequence

### Step 1 — Verification spike (~30 min)
**Goal:** prove the architecture works before building on it.

- Add `golang.design/x/hotkey` to a throwaway test program
- Register `Opt+C`, verify it fires (println on event)
- Verify accessibility permission flow on this machine
- Verify `osascript display notification` from Go produces a real notification
- **Output:** either "spike green, proceed" or "spike found X, replan around Y"

### Step 2 — Daemon mode (~2 hrs)
- Implement `vibecopy --daemon` — register hotkey, event loop, graceful
  shutdown on SIGTERM
- On hotkey fire: read clipboard, detect type, format, write clipboard, post
  notification with stats (type + bytes saved + brief action summary)
- Manual test: run daemon, paste a JWT, hit Opt+C, verify clean

### Step 3 — Polish CLI (~30 min)
- Rename CSV keybind label `[s]v` → `[v]csv` for clarity
- Verify Slack fixture detects as Slack (not Prose)
- All golden tests pass: `make test`

### Step 4 — Launchd plist (~30 min)
- Write `com.vibecopy.daemon.plist` — runs `vibecopy --daemon`, restarts on
  crash, logs to `~/Library/Logs/vibecopy.log`
- Manual test: `launchctl bootstrap gui/$UID ~/Library/LaunchAgents/com.vibecopy.daemon.plist`
  → daemon starts → logout/login → daemon still running

### Step 5 — Homebrew formula (~1 hr)
- Tag `v0.1.0` and push
- Compute sha256 of GitHub tarball
- Write `Formula/vibecopy.rb` with `depends_on "go" => :build` + plist install
  via `service` block
- Local test: `brew install --build-from-source ./Formula/vibecopy.rb`
- Verify daemon plist installed and loaded

### Step 6 — README rewrite (~30 min)
- Drop the existing install section
- New: brew install command + accessibility permission step + Opt+C usage
- Keep CLI flag reference for debug-mode users

### Step 7 — Dogfood (1 week)
- Shane uses Opt+C for every paste from Claude/Gemini/Slack/browser
- Capture any bad output as new fixture: `pbpaste > testdata/bug-<name>.txt`
- Fix → `go test -run TestFixtures -update -v` → commit fix + fixture together

### Step 8 — Public launch
Ship to: Hacker News, r/macapps, dev twitter, optional cmux GitHub issue.
Criteria before posting:
- 7 consecutive dogfooding days with no surprises
- ≥30 fixtures including ≥3 captured-from-real-life bugs
- Fresh-Mac install test passes (different user account or VM)

## What is explicitly NOT in the MVP

- Native Swift menubar app with NSPasteboard observer
- Auto-clean-on-Cmd+C (intercepting copy events without a second keystroke)
- A settings UI / config file at `~/.config/vibecopy/config.json`
- Pre-built binary GitHub releases (source-build via brew is fine for now)
- Submitting to homebrew-core (needs traction first)
- Claude API integration for context-aware formatting
- A blocking native popup preview before write
- macOS Shortcuts.app integration

These are post-MVP. They become candidates for Phase 2 once the MVP proves
the formatting logic and the hotkey flow are good.

## Out-of-band notes / open questions

- **Opt+C conflicts with `ç` input.** Acceptable. Document in README. User can
  rebind in `daemon.go` if they need `ç` daily.
- **Donations / "buy me a beer" link in README.** Optional, low priority,
  Gumroad link works. Decide before public launch.
- **License**: MIT (already set). Compatible with cmux (GPL) for future
  upstream integration.
- **Telemetry**: none. Don't add it. Keep the trust bar high.

## Status

- **Started**: 2026-06-08
- **Owner**: Shane
- **Current step**: 1 — verification spike
- **Blocked on**: nothing
- **Next action**: run the spike (verify `golang.design/x/hotkey` + macOS
  notifications work), then proceed to Step 2 if green
