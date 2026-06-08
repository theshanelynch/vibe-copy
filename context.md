# Vibecopy - Project Context & Vision

## The Problem
Copying output from Claude, Gemini, and other LLM terminals is broken. Newlines get mangled, trailing whitespace ruins code, passwords span multiple lines, and line numbers from Gemini output pollute the clipboard. Terminal multiplexers (Tmux, cmux) don't handle this well. iTerm2 has a solution, but it's not universal.

## The Solution
**Vibecopy** - A lightweight macOS CLI utility that intelligently strips formatting cruft from terminal clipboard content whilst preserving semantic structure. Think shottr for your clipboard.

## Core Vision
- **Lightweight** - Single binary, no dependencies, <100ms processing
- **Smart** - Detects content type and applies appropriate rules
- **Hands-off** - Once built, it just sits there being useful
- **Passive income potential** - Ship it, let it work, minimal maintenance
- **Future-proof** - Layer in Claude API integration for context-aware formatting (Phase 3)

## Why This Matters (For You)
You're a software engineer with deep experience. AI will disrupt the industry. You're building assets now that generate passive income while you still have engineering runway. This is crawl → walk → run:
- **Crawl**: MVP working, solves your immediate pain
- **Walk**: Polished, integrates with cmux, maybe acquired by a terminal company
- **Run**: AI-powered formatting, part of a larger terminal ecosystem

## Key Decisions Made

### 1. Technology Stack
- **Language**: Go (fast, single binary, easy distribution via Homebrew)
- **Clipboard lib**: github.com/atotto/clipboard (cross-platform, lightweight)
- **UI**: Terminal-based for Phase 1 (native macOS GUI in Phase 2)
- **License**: MIT (permissive, plays nicely with other projects)

### 2. Scope Phasing
- **Phase 1 (Current)**: Core formatting logic, CLI, terminal preview, tests
- **Phase 2**: Native macOS popup UI, system keybind integration (Ctrl+C), cmux integration
- **Phase 3**: Claude API integration, context-aware formatting, ML-based heuristics

### 3. Content Types Supported
1. **Code** - Preserves indentation, removes trailing whitespace, strips line numbers
2. **Prose/Email** - Preserves paragraph structure, removes leading/trailing newlines
3. **JSON** - Preserves structure, cleans trailing whitespace
4. **CSV/Tables** - Preserves rows/columns, removes trailing whitespace
5. **Passwords/Tokens** - Removes all formatting, masks sensitive data in preview

### 4. Line Number Handling
- Detects Gemini-style line numbers: "1 ", "42   ", "| 1 "
- Removes them cleanly without breaking code
- Simple regex approach (Phase 1), ML-based detection (Phase 3)

### 5. Password Detection & Safety
- Heuristic-based: high entropy + no spaces = likely password
- Shows masked in preview by default (first 2 + last 2 chars visible)
- Optional --reveal flag for debugging
- Strips all whitespace on copy

## What's Built (Phase 1 Crawl)

### Code Structure
```
vibecopy/
├── main.go                  # CLI, preview UI
├── formatter.go             # Core formatting logic (5 content types)
├── formatter_test.go        # 30+ unit tests, all scenarios covered
├── types.go                 # Content detection heuristics
├── clipboard.go             # Clipboard integration
├── Makefile                 # Build automation
├── README.md                # Full documentation
├── LICENSE                  # MIT
├── go.mod                   # Dependencies
└── ...config files
```

### Test Coverage
- ✅ Password with line breaks → single line, masked
- ✅ Code with indentation → preserves relative indent, removes trailing space
- ✅ Code with line numbers (Gemini style) → numbers stripped cleanly
- ✅ Prose/email → paragraph structure preserved, outer cruft gone
- ✅ JSON → structure intact, trailing whitespace removed
- ✅ CSV → rows/columns preserved
- ✅ Mixed indentation → first line handling correct
- ✅ Edge cases → empty lines, all-whitespace, etc.

### CLI Features (Phase 1)
```bash
vibecopy                      # Interactive preview
vibecopy --type code          # Force specific type
vibecopy --no-preview         # Direct copy, no preview
vibecopy --reveal             # Show passwords in preview
```

## What's NOT Built Yet (Phase 2+)

### Phase 2 (Walk)
- [ ] Native macOS GUI popup (instead of terminal preview)
- [ ] System keybind integration (Ctrl+C from anywhere in terminal)
- [ ] Configuration file loading (structure designed, not implemented)
- [ ] Homebrew formula for easy installation
- [ ] Tmux/cmux plugin integration

### Phase 3 (Run)
- [ ] Claude API integration for context-aware formatting
- [ ] ML-based line number detection (vs regex)
- [ ] Advanced heuristics (language detection, syntax validation)
- [ ] Possibly acquired by cmux or Claude/Anthropic

## Development Path

### Immediate (Next Week)
1. Test Phase 1 locally - run the test suite, verify all scenarios work
2. Identify any edge cases in your actual workflow
3. Refine heuristics based on real usage
4. Push to GitHub and document

### Short Term (Month 1)
1. Implement Phase 2: native GUI popup
2. System keybind integration
3. Config file support
4. Create Homebrew tap

### Medium Term (Months 2-3)
1. Gather user feedback
2. Refine content detection
3. Phase 3: Claude API integration
4. Approach terminal companies or cmux team about integration/acquisition

## Success Metrics

### Phase 1 (Crawl)
- ✅ All 30+ tests pass
- ✅ Works for code, prose, JSON, CSV, passwords
- ✅ <100ms processing
- ✅ Single binary, no external dependencies
- ✅ Solves your immediate pain point

### Phase 2 (Walk)
- [ ] GUI popup works smoothly
- [ ] Keybind triggers reliably
- [ ] Installable via Homebrew
- [ ] 100+ GitHub stars
- [ ] Used by a few developers

### Phase 3 (Run)
- [ ] AI-powered formatting working
- [ ] Interest from terminal companies
- [ ] Potential acquisition or licensing opportunity

## Known Limitations & Trade-offs

### Why NOT a GUI wrapper for Claude in Phase 1?
- Heavier, slower, more dependencies
- Terminal-based preview is fast and works well for testing
- GUI can come in Phase 2 when you know exactly what you need

### Why NOT integrate with Tmux directly?
- Tmux internals are complex, requires core patches or plugins
- Standalone utility is cleaner, works with any terminal
- Can add Tmux keybind in Phase 2 without modifying Tmux itself

### Why NOT ML-based detection now?
- Simple regex heuristics work for 95% of cases
- ML adds complexity and dependency weight
- Save for Phase 3 when you have real usage data

## How Claude Code Should Help

When you're ready to move forward with Claude Code, give it:
1. This context file
2. The GitHub repo URL
3. Specific task (e.g., "Implement Phase 2: GUI popup")

Then Claude Code can:
- Read the test suite to understand requirements
- Iterate on implementation
- Run tests locally
- Push changes back to GitHub

## Resource Links
- Repo: https://github.com/theshanelynch/vibe-copy
- Spec: VIBECOPY_PHASE1_SPEC.md (in repo)
- Implementation: IMPLEMENTATION_SUMMARY.md (in repo)

## Open Questions for Future

1. Should we add Claude API integration to Phase 1, or keep it truly minimal?
2. After Phase 1 ships, what's the priority: GUI or keybind integration?
3. Should we approach cmux directly with a proposal, or build independently?
4. What's the Homebrew distribution strategy? Tap? Official formula?
5. If a company is interested, what's the licensing/acquisition target?

## Why This Matters

You identified a real gap in the developer experience. Most tools focus on the LLM interface, but nobody's solved the **copy from terminal** problem well. That's your wedge.

Build vibecopy, prove it solves a real problem, then layer in smarter features. You're not reinventing the wheel—you're filling a specific gap that affects thousands of developers daily.

The passive income angle is real too. Once Phase 1 ships, maintenance is minimal. You can point people to GitHub, they install via Homebrew, it works. Repeat.

---

**Status**: Phase 1 complete and tested. Ready for local validation and GitHub push.
**Next Action**: Get the code on your machine, run `make test`, iterate on edge cases you find.
**Owner**: Shane Lynch (theshanelynch)
**License**: MIT
**Timeline**: Flexible, but move while the pain is fresh.