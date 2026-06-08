# Phase 1 Ship Plan — vibecopy

## Objective
Make vibecopy genuinely usable by Shane today via a single keystroke (`Opt+C`),
then prepare it for Homebrew install so others can adopt it. The product is
NOT a CLI tool — the product is the keystroke. The CLI exists to back the
keystroke.

## Daily-use flow we're shipping
1. User selects text anywhere on macOS
2. User presses **`Opt+C`** (just once — the shortcut handles Cmd+C internally)
3. Clipboard now contains the cleaned, vibecopy-formatted version
4. User presses `Cmd+V` to paste

Two keystrokes total: `Opt+C`, `Cmd+V`. Zero context switches. No terminal.
No preview popup in the default flow (preview is a debug tool, only seen
when running `vibecopy` bare in a terminal).

> **Note on `Opt+C` conflict:** `Opt+C` normally produces `ç` on macOS.
> Binding it via Shortcuts.app shadows that input system-wide. Acceptable
> trade-off — Shane doesn't type `ç` daily. If it becomes annoying we
> rebind in 5 seconds via Shortcuts.app.

---

## Phase A — Local Testing (today)

### A1. Code polish
- [x] Slack content type added (`Slack` enum, `isSlack` detection, `[l]ack` keybind)
- [ ] Fix `[s]v` keybind label in preview footer → make CSV unambiguous
  - Reassign CSV from `s` to `v`. Footer becomes:
    `[c]ode  [p]rose  [j]son  [v]csv  [l]ack    ↵ copy  esc quit`
- [ ] Verify `slack-message.txt` fixture actually detects as `Slack` (not Prose)
- [ ] Run full suite: `go test ./...` must pass

### A2. Local install
- [ ] `make install-system` — installs to `/usr/local/bin/vibecopy`
- [ ] Sanity: `vibecopy --version` returns `v0.1.0`
- [ ] Sanity: `echo "hello" | pbcopy && vibecopy --no-preview && pbpaste` round-trips

### A3. Build the Opt+C Shortcut
Manual steps (one-time, ~2 min). Documented in README too.

1. Open **Shortcuts.app** (built into macOS)
2. New Shortcut → name it `vibecopy`
3. Add action: **"Run AppleScript"** with body:
   ```applescript
   tell application "System Events" to keystroke "c" using command down
   delay 0.15
   do shell script "/usr/local/bin/vibecopy --no-preview"
   return input
   ```
4. Click the **(i)** info pane → toggle on **"Use as Quick Action"**
5. Same pane → **"Add Keyboard Shortcut"** → press `Opt+C`
6. Grant accessibility permission to Shortcuts.app when prompted
   (System Settings → Privacy & Security → Accessibility)

### A4. Smoke-test the Shortcut
- [ ] Select some prose in a browser → Opt+C → Cmd+V into a notes app → verify cleaned
- [ ] Select code with line numbers from Gemini-style output → Opt+C → paste → verify line numbers stripped
- [ ] Select a multi-line JWT → Opt+C → paste → verify single-line token
- [ ] Select normal text in a terminal → Opt+C → paste → verify no mangling

If any of these fail, debug before moving to Phase B.

---

## Phase B — Dogfooding (1 week)

**No code changes by default — just real-world use.**

For one week, Shane uses Opt+C for every clipboard paste from Claude, Gemini,
Slack, browser tabs, terminal output. When output looks wrong:

1. Capture the input: `pbpaste > testdata/bug-<short-name>.txt`
2. Reproduce: `vibecopy --fixture bug-<short-name> --print`
3. If output is wrong:
   - Fix the formatter or detector
   - `go test -run TestFixtures -update -v` to regenerate golden
   - Commit fix + new fixture together
4. If output is correct but we lacked coverage:
   - Generate golden anyway — corpus growth IS the eval

The corpus IS the regression suite. Every real-world bug becomes a permanent
test case.

---

## Phase C — Homebrew Tap (single repo, source-based)

**No second repo. No binary release pipeline. No GitHub release uploads.**

### C1. Tag the release
```bash
git tag v0.1.0
git push --tags
```

### C2. Compute the source tarball hash
```bash
curl -sL https://github.com/theshanelynch/vibe-copy/archive/refs/tags/v0.1.0.tar.gz | shasum -a 256
```

### C3. Add `Formula/vibecopy.rb` to this repo

```ruby
class Vibecopy < Formula
  desc "Smart clipboard formatter for terminal output"
  homepage "https://github.com/theshanelynch/vibe-copy"
  url "https://github.com/theshanelynch/vibe-copy/archive/refs/tags/v0.1.0.tar.gz"
  sha256 "<from C2>"
  license "MIT"
  depends_on "go" => :build

  def install
    system "go", "build",
           *std_go_args(ldflags: "-s -w -X main.Version=#{version}")
  end

  test do
    assert_match "vibecopy v#{version}", shell_output("#{bin}/vibecopy --version")
  end
end
```

### C4. User install/uninstall flow
```bash
# Install
brew tap theshanelynch/vibe-copy https://github.com/theshanelynch/vibe-copy
brew install vibecopy

# Then user runs through the Shortcut setup in README (A3 steps)

# Uninstall (clean)
brew uninstall vibecopy
brew untap theshanelynch/vibe-copy
# Then user deletes the Shortcut from Shortcuts.app
```

### C5. Update README
Replace the existing install section with:
- Homebrew install (the `brew tap` + `brew install` commands)
- The 6-step Shortcuts.app setup from A3
- A 30-second screencast (later) showing the Opt+C flow

---

## Phase D — Public Launch Criteria

Don't tell anyone until ALL of:
- [ ] 7 consecutive days of dogfooding with no unexpected output
- [ ] Corpus has ≥30 fixtures including ≥3 captured-from-real-life bugs
- [ ] Formula installs cleanly on a fresh Mac (test in a fresh user account)
- [ ] README's Opt+C setup steps verified by following them from scratch
- [ ] LICENSE, MIT, no third-party copy-paste issues

When all green → post to: Hacker News, r/macapps, dev twitter,
optional: cmux repo as a "consider integrating" issue.

---

## Explicitly out of scope for Phase 1
- Native Swift menubar app (Phase 2)
- System-level Cmd+C interception (Phase 2)
- Config file at `~/.config/vibecopy/config.json` (Phase 2 — the Shortcut IS the config)
- Pre-built binary GitHub releases (Phase 2 — source-build via brew is fine for now)
- Submitting to homebrew-core (Phase 3, needs stars)
- Claude API integration (Phase 3)

---

## Status

- **Started**: 2026-06-08
- **Owner**: Shane
- **Current phase**: A — Local Testing
- **Next action**: A1 — fix `[s]v` → `[v]csv` label
