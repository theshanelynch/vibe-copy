# Premium Polish Gap — vibecopy vs Peers

## What's already MVP-complete (from current code)

✓ **Global hotkey** — `Opt+C` via `golang.design/x/hotkey` (Carbon API bindings)  
✓ **Daemon mode** — `vibecopy --daemon` with launchd auto-start at login  
✓ **Native notifications** — macOS notification center via `osascript`, shows content-type + bytes saved  
✓ **Accessibility permission flow** — AppleScript dialog pointing user to System Settings if permission missing  
✓ **Brew formula** — source-build formula in `/Formula/vibecopy.rb` with launchd service integration  
✓ **Launchd plist** — `com.vibecopy.daemon.plist` installed by brew, handles auto-restart on crash  
✓ **Comprehensive formatting** — 5 content types (Code, Prose, JSON, CSV, Password/Token) with 23 golden fixtures  
✓ **CLI preview** — terminal-based interactive mode for debugging (`[c]ode [p]rose [j]son [v]csv [l]ack`)  
✓ **Type detection** — heuristic-driven auto-detection via entropy scoring, JSON/CSV prefix checks, code patterns

The MVP is **genuinely done**. The daemon is real, the formatting is solid, and the install path is clean.

---

## What's missing for a "premium" feel

### P0: Blocking MVP maturity (do before public launch)

1. **Actual .app bundle + code signing (in progress)**
   - What: macOS .app wrapper so vibecopy appears in launchpad/Spotlight, users can `open /Applications/Vibecopy.app`
   - Why: Unpacked binaries in /usr/local/bin feel like developer tools, not products. Gatekeeper silently blocks unsigned binaries on Catalina+ without notarization. macOS 14+ aggressively warns on first launch.
   - Status: Makefile has `build-app` target, Info.plist is scaffolded but unsigned. Missing: code signing + notarization.
   - Effort: **2-4 hours** — signing requires Apple developer account, provisioning profile, and a second build step via `codesign`. Notarization is automated but slow (5-10 min per submit).
   - Priority: **Blocks distribution** — can't ship via Homebrew Cask without notarization. Unsigned .app = first-time friction.

2. **Notarization + stapler (Apple requirement for distribution)**
   - What: Submit .app to Apple's notarization service, get ticket back, staple it to the binary.
   - Why: Required for any .app distributed outside the App Store post-Catalina. Users hitting "cannot verify developer" on first launch is fatal to adoption.
   - Status: Not started.
   - Effort: **1 hour** once code signing is in place (automated via `xcrun notarytool`).
   - Note: Brew auto-handles this for signed binaries. macOS 14+ **will** block your app if skipped.

3. **Fresh-Mac install test on a different user account**
   - What: Boot into a VM or use a second user account, install from scratch, verify hotkey registers without friction.
   - Why: Reveals launchd path issues, permission dialogs, and unexpected system state assumptions.
   - Status: Not done. Shane can run this locally before public launch.
   - Effort: **30 min**.

4. **README: First-run UX walkthrough**
   - What: Update README with step-by-step: `brew install → grant accessibility → daemon auto-starts → test Opt+C now with this sample text`.
   - Why: Accessibility permission is a confusing gate for non-developers. Without a clear walkthrough, users get blocked and assume the tool is broken.
   - Status: Current README still references "Coming Soon" for brew and outdated config format.
   - Effort: **30 min**.

### P1: Phase 1.5 — High-value quality-of-life (ship by month 2)

1. **Menu bar icon with quick pause/resume + view recent**
   - What: Tiny SwiftUI popover menu bar app that shows: daemon status (running/paused), last 5 clipboard operations (type + timestamp), pause button, preferences link.
   - Why: **Massive premium feel.** Raycast, Shottr, and Maccy all have menu bar presence. Users expect to see system tools there. Pause/resume is a common ask (don't want Opt+C interfering with certain workflows). History view proves the tool is working.
   - What peers do: Raycast = full menu bar + search, Maccy = full history browser, Shottr = upload status indicator, Karabiner = config is in menu bar, Rectangle = state indicator only.
   - Effort: **6-8 hours** — requires writing a companion Swift app that reads state from a Unix socket or temp file that the daemon writes to. Can be built incrementally.
   - Scope concern: This is where vibecopy becomes a "system utility" vs a CLI tool. Worth the effort post-MVP.

2. **Preferences window (no code needed — TOML file in `~/.config/vibecopy/config.toml`)**
   - What: Store hotkey rebind, notification on/off, auto-detect on/off, default type preference in a human-readable TOML file.
   - Why: Users with `ç` input or other conflicts need a way to change the hotkey without editing source code. Notification spam is real.
   - Current state: README mentions a hypothetical `config.json` but it doesn't exist. Daemon has no config reload.
   - Effort: **2 hours** — parse TOML, add `--reload-config` flag, have daemon re-read on SIGHUP.
   - Not blocked on menu bar (can be done independently).

3. **Daemon logs with rotation**
   - What: Structured logs (JSON or plain text) to `~/Library/Logs/vibecopy/daemon.log` with size-based rotation (keep last 10MB).
   - Why: Troubleshooting without `tail -f /tmp/vibecopy.log` is hard. Logs disappear on restart with current setup.
   - Effort: **1 hour** — use `lumberjack` or similar log rotation library.

4. **Crash recovery observable via launchd**
   - What: Add a `--version` check in daemon startup; if version mismatch or binary corrupted, exit cleanly with log message instead of silent restart loop.
   - Why: Launchd's `KeepAlive: true` will restart the daemon indefinitely if it crashes. Users won't know why Opt+C stopped working.
   - Effort: **30 min** — add health-check logic to `daemonMain()`.

5. **Edge case: extremely large clipboards (10MB+)**
   - What: Add a size check; if clipboard > 5MB, log warning and skip formatting (pass through unchanged). Don't try to format 4GB video transcripts.
   - Why: Clipboard read/write can hang on huge data. Better to do nothing than lock up.
   - Effort: **15 min**.

6. **Binary clipboard data (images, files)**
   - What: Detect when clipboard contains non-text (detected via `pbpaste` failure), silently do nothing.
   - Why: Current daemon will crash if clipboard has binary data. Silent pass-through is better than daemon restart.
   - Effort: **30 min**.

### P2: Phase 2 — Advanced features (post-traction)

1. **Auto-clean-on-Cmd+C (no second keystroke)**
   - What: Observe all Cmd+C events system-wide; automatically format and write back without user pressing Opt+C.
   - Why: Maximum frictionless experience. Users never think about the tool.
   - What peers do: Maccy does this (passive clipboard observer). Raycast doesn't (requires hotkey). Shottr is upload-specific.
   - Blocker: Requires NSPasteboard observer + Swift app (can't do from pure Go). Conflicts with Maccy if both are active. Risk of fighting other clipboard managers.
   - Effort: **8-12 hours** — requires Swift rewrite of daemon core logic. Not worth doing until we know the formatting is battle-tested.

2. **Native macOS popup preview before write**
   - What: On Opt+C, show a native macOS window (not notification, but dismissible panel) with formatted preview, buttons: "Copy", "Cancel", "Undo" (revert to original).
   - Why: Gives user confidence before committing. Undo is rare but nice for edge cases where auto-detection was wrong.
   - What peers do: Shottr shows preview. Maccy shows history. Raycast shows search. None of them block on preview for every action (too disruptive).
   - Risk: A blocking preview window breaks the 3-keystroke flow (Cmd+C, Opt+C, Cmd+V). Users will hate it if it's not fast. Better to keep async notifications as is.
   - Effort: **4-6 hours** but likely won't ship — the notification is better UX than a blocking panel.

3. **Claude API integration for context-aware formatting**
   - What: Send clipboard + surrounding text (e.g., current file context from a tool we write for VS Code) to Claude with prompt: "clean this clipboard intelligently".
   - Why: Claude can understand intent better than heuristics. Could detect "this is a code example the user wants to run" vs "this is prose that should be reformatted".
   - Roadmap note: This is in the MVP plan as Phase 3, but it's not a core feature — it's an optional enhancement.
   - Effort: **6-8 hours** + API cost, but not critical for MVP. Defer until we have 1000+ daily users.

4. **Multi-language support (localized strings)**
   - What: Translations for notifications, menu bar, preferences UI.
   - Why: Nice to have if shipping globally, but vibecopy is a niche dev tool. English-first is fine.
   - Effort: **skip for now** — not a blocker.

5. **Sparkle auto-update framework**
   - What: Automatic update checks + installer, so users don't have to `brew upgrade`.
   - Why: Homebrew is great but requires user initiative. Sparkle is the macOS standard.
   - What peers do: Raycast, Shottr, Karabiner all have auto-update.
   - Trade-off: Adds complexity, requires hosting update feeds. Brew is fine for now (users who care can `brew upgrade`).
   - Effort: **4-6 hours** but skip for Phase 1 — brew is sufficient.

6. **Telemetry/analytics (optional donate-ware link)**
   - What: Track feature usage (which types detected most, which content lengths), offer donation link.
   - Why: Understand user base, fund development.
   - MVP philosophy: Explicitly rejected in the plan ("Keep the trust bar high"). **Don't do this**. Keep it free, no tracking. Donation link in README is enough.

---

## Honest comparison table

| Feature | vibecopy | shottr | Maccy | Raycast | Karabiner | Rectangle |
|---------|----------|--------|-------|---------|-----------|-----------|
| Global hotkey trigger | Y | Y (Cmd+Shift+S) | Y (Cmd+E) | Y (Cmd+K) | Custom | Y (hotkeys) |
| Clipboard formatting | Y | N | N | Partial (scripts) | N | N |
| Content-type detection | Y | N/A (screenshots) | N | N | N/A | N/A |
| Menu bar icon | N (P1) | Y | Y | Y | Y | Y |
| History browser | N | Y (uploads) | Y (clips) | N | N/A | N/A |
| Native macOS notifications | Y | Y | Y | N | Y (alerts) | Y |
| Configuration GUI | N (TOML file) | Y | Y | Y | Y | Y |
| Custom hotkey rebind | N (code edit) | Y | Y | Y | Y | Y |
| Auto-clean on copy | N | N/A | Y | N | N/A | N/A |
| Works offline | Y | Y | Y | Partial | Y | Y |
| Code signing + notarization | In progress | Y | Y | Y | Y | Y |
| Homebrew installable | Y (source) | Y | Y | N | Y | Y |
| Auto-update (Sparkle) | N | Y | Y | N | Y | Y |
| First-run accessibility flow | Y (dialog) | System | System | System | System | System |
| Paid / freemium / open source | Free (MIT) | Free | Free (MIT) | Freemium | Free (MIT) | Free (MIT) |

**Notes:**
- shottr: Upload-focused (screenshots), not a clipboard utility.
- Maccy: Best-in-class history manager; doesn't format content.
- Raycast: Premium productivity tool; clipboard is one feature among many; requires Raycast Pro for advanced features.
- Karabiner: Key remapper; not a clipboard tool.
- Rectangle: Window manager; not a clipboard tool.

**vibecopy's edge:** Only tool that does intelligent *formatting* on hotkey. Unique positioning.

---

## Recommended next 3 items to ship (before public launch)

### 1. Code signing + notarization (P0) — 4-5 hours
**Why first:** Gatekeeper blocks the way. Unsigned binaries = dead on arrival for any user on macOS 14+. This is a hard blocker for distribution.

**Approach:**
- Get Apple Developer ID (free, just an account).
- Generate signing certificate locally.
- Add code-sign step to Makefile: `codesign -s - Vibecopy.app/Contents/MacOS/vibecopy`.
- Submit to notarization (automated). Staple ticket back.
- Update Brew formula to point to signed .app.
- Test on a fresh account — verify no Gatekeeper warnings.

**Result:** Vibecopy.app is distributable and trustworthy. Brew Cask ready.

---

### 2. Preferences file + hotkey rebind (P1) — 2 hours
**Why next:** Unblocks the #1 user complaint (Opt+C conflicts with `ç`). Gives vibecopy an escape hatch for power users without requiring code edits. Makes it feel configurable.

**Approach:**
- Add `~/.config/vibecopy/config.toml`:
  ```toml
  [daemon]
  hotkey_modifier = "option"  # or "control", "command"
  hotkey_key = "c"            # or any key
  notifications_enabled = true
  ```
- Parse in `daemon.go`; re-read on SIGHUP (or daemon restart).
- Add `vibecopy --show-config` to dump current settings.
- Document in README.

**Result:** Users with conflicts can rebind without touching code. Feels like a real app.

---

### 3. Menu bar icon with history + pause (P1) — 6-8 hours
**Why third:** This is the biggest UX win. Seeing the tool in the menu bar makes it feel integrated into macOS. History proves it's working. Pause/resume unblocks workflow conflicts.

**Approach:**
- Write a tiny SwiftUI companion app (`vibecopy-menu`). Runs as a lightweight process (not the daemon).
- Daemon writes state to `~/.cache/vibecopy/state.json` on each Opt+C:
  ```json
  {
    "last_ops": [
      {"type": "Code", "bytes_saved": 42, "ts": 1718123456},
      ...
    ],
    "paused": false
  }
  ```
- Menu bar app reads this, shows last 5 ops, offers pause button (writes a `~/.cache/vibecopy/paused` flag that daemon checks).
- Menu bar app auto-restarts if crashed (via launchd for the app too).

**Result:** Premium feel, competitive with Maccy/Raycast. Users trust the tool visually.

---

## What we're explicitly NOT doing (and why)

- **Settings UI (Mac native GUI)** — TOML file is enough for Phase 1. A Settings.app window feels like feature creep and adds 4-6 hours. Prefer shell + config file for now.

- **Auto-clean-on-Cmd+C** — Requires Swift rewrite + NSPasteboard observer. Conflicts with Maccy. Only worth doing if we see 1000+ weekly active users. Better to keep the explicit Opt+C for now (user intent is clear).

- **Raycast plugin** — Cool to have, but vibecopy is a standalone tool. Raycast users can still bind Opt+C globally. Not a blocker.

- **Submitting to Homebrew Core** — Our formula lives in a tap. Core requires months of review and high maintenance bar. Tap is fine for a niche tool. Revisit post-1000 downloads.

- **Telemetry or analytics** — Explicitly reject this. Trust is the only differentiation for a utility tool. No telemetry, no donation nags, no AI upsell. Free forever.

- **Sparkle auto-update** — Nice to have, but `brew upgrade vibecopy` is fine. Defer to Phase 2. Adds security surface area (update feed signing).

- **Multi-language support** — vibecopy is for English-speaking developers first. Localization is expensive (translation + testing) and premature.

- **Discord/Slack bot integration** — Out of scope. vibecopy is a macOS clipboard tool, not a chat integrator.

---

## Timeline for MVP → "premium" → public launch

**Week 1 (now):**
- Code signing + notarization (P0) ← critical path
- Fresh-Mac test (P0)
- README rewrite (P0)

**Week 2:**
- Preferences file + hotkey rebind (P1)
- Daemon logs + rotation (P1)

**Week 3-4:**
- Menu bar icon + history (P1) ← high-value, but can run parallel

**Week 4+:**
- Public launch (HN, r/macapps, Slack dev communities)
- Dogfood with beta users, iterate

**Summary:** 2-3 weeks from now to a solid, premium-feeling product. The core is done. Polish is the gap.
