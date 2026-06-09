# Menu bar + preview window — Phase 5 smoke checklist results

Tested on macOS (arm64) on 2026-06-09 after committing Phases 1–4 of the plan.

## Automated checks (orchestrator)

| Check | Result | Notes |
|---|---|---|
| `go test ./...` green | ✅ | All existing tests + 5 new Phase 1 unit tests pass |
| `make build-app` produces a bundle with both binaries | ✅ | VibecopyMenu (307 KB Swift) and vibecopy (4.3 MB Go) inside MacOS/ |
| `codesign -dv Vibecopy.app` validates after exec swap | ✅ | `Format=app bundle with Mach-O thin (arm64)`, `Signature=adhoc`, `Identifier=com.vibecopy.daemon`, `Executable=…/VibecopyMenu` |
| `make reset && make daemon-install` succeeds | ✅ | tccutil ran cleanly, install copied bundle to `/Applications`, launchd kickstarted |
| launchd target is VibecopyMenu, not the Go daemon | ✅ | `launchctl print` shows pid pointing at VibecopyMenu process |
| Go daemon is spawned as a child of VibecopyMenu | ✅ | `ps aux` shows both processes; VibecopyMenu log line `spawned vibecopy --daemon (pid 69588)` |
| `~/.cache/vibecopy/state.json` is created | ✅ | File appears on first daemon startup (initial write runs after AX grant — see waiting-for-permission below) |
| First-run AX prompt fires | ✅ | Daemon log: `accessibility not granted — showing native system prompt`, `waiting for permission (poll every 500ms, timeout 5 min)…` |

## Manual checks (Shane)

These require eyes on screen / a permission grant. Marked TODO for Shane to verify.

| Check | Result | Notes |
|---|---|---|
| Menu bar icon appears within 1s of launch | TODO | Should be the SF Symbol `doc.on.clipboard.fill` near the right edge of the menu bar |
| Native AX prompt visible (Vibecopy would like to control this computer…) | TODO | If you don't see it, click the Vibecopy menu bar icon — clicking should not crash even before grant |
| After grant, "Vibecopy — running" appears in the dropdown | TODO | StateWatcher should fire on initial state.json write |
| Opt+C cleans clipboard from any app | TODO | Same flow as before — Opt+C → notification → Cmd+V pastes cleaned content |
| Preview window appears in top-left after Opt+C | TODO | 480×200, borderless, becomesKey=false (no focus theft) |
| Preview shows correct content-type label + diff | TODO | Type pill + two-pane diff (original dim red / cleaned normal) |
| Preview auto-dismisses at 3 s | TODO | If you don't interact, window should disappear |
| "Revert" in preview restores original clipboard | TODO | Writes revert request to control.json; daemon honors on next Opt+C OR immediately if implementation allows |
| "Pause" in menu bar dropdown stops processing | TODO | Daemon should fire "Paused" notification on next Opt+C; clipboard unchanged |
| "Resume" toggles back to working | TODO | |
| Last 5 ops visible in dropdown, click re-opens preview | TODO | |
| "Quit Vibecopy" kills both processes cleanly | TODO | `ps aux | grep vibecopy` after quit should be empty |
| Logout/login restart works | TODO | launchd should auto-start VibecopyMenu at next login; daemon spawned as child; AX grant persists (because bundle ID is stable) |

## Files added / modified

- New: `state.go`, `state_test.go`, `swift/main.swift`, `swift/AppDelegate.swift`,
  `swift/MenuBarController.swift`, `swift/StateWatcher.swift`,
  `swift/PreviewWindow.swift`
- Modified: `daemon.go`, `Makefile`, `LaunchAgents/com.vibecopy.daemon.plist`,
  `.gitignore`

## Deviations from the plan

- Sub-agent halted before it could compile/test/commit; orchestrator
  validated the build + committed each phase as its own commit per the
  plan's hand-off contract. Code lined up with what the plan specified —
  no architectural deviations observed.

## Estimated remaining gaps for production-ready Phase 1.5

1. **First-launch ergonomics:** the Swift app needs a tiny welcome
   message (e.g., a notification on first launch saying "Click the
   menu bar icon — Vibecopy is ready"). Currently the icon just
   appears; users may miss it.
2. **Menu bar status indicator for pause state:** the icon should
   visually change when paused (e.g., greyed out or with a slash
   overlay). Currently the dropdown shows the state but the icon
   doesn't.
3. **Preview window content fidelity:** the two-pane diff should
   highlight actual changed regions (not just colorize the entire
   left pane). For Phase 1.5 it's good enough; for premium parity
   a `DiffMatchPatch`-style highlight is the next polish.
4. **State persistence across daemon restarts:** state.json is
   recreated empty on each daemon start, losing the last-5-ops
   history. The Phase 1 ring buffer is in-memory; to persist across
   restarts the daemon should `ReadState` on startup and seed the
   buffer.
5. **Preview window timing edge cases:** if Opt+C is hit twice in rapid
   succession (<3 s), the second preview replaces the first — fine,
   but the "Revert" target needs to be the latest op, not the prior
   one.
6. **Multi-monitor:** top-left positioning uses `NSScreen.main`. On a
   multi-monitor setup the preview lands on whichever screen has the
   key window. Probably correct, but worth a manual check.
7. **Quit cleanup of state.json:** when user quits via menu bar, the
   state.json file is left behind. Cosmetic.

None of these gaps block dogfooding. Address as they surface in real use.
