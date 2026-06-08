# Homebrew formula

`vibecopy.rb` is the source-based Homebrew formula. Lives in this repo so you don't need a separate `homebrew-vibecopy` tap repo — users tap via the explicit URL.

## User install

```bash
brew tap theshanelynch/vibe-copy https://github.com/theshanelynch/vibe-copy
brew install vibecopy
brew services start vibecopy
```

On first start, macOS will prompt for **Accessibility** permission. Approve it in `System Settings > Privacy & Security > Accessibility` for the vibecopy process.

## User uninstall

```bash
brew services stop vibecopy
brew uninstall vibecopy
brew untap theshanelynch/vibe-copy
```

## Daemon lifecycle (without uninstalling)

```bash
brew services start vibecopy
brew services stop vibecopy
brew services restart vibecopy
brew services list   # shows status
tail -f /tmp/vibecopy.log
```

## Maintainer release flow

1. Bump version in code (if applicable) and commit
2. Tag: `git tag v0.X.Y && git push --tags`
3. Compute sha256: `curl -sL https://github.com/theshanelynch/vibe-copy/archive/refs/tags/v0.X.Y.tar.gz | shasum -a 256`
4. Edit `Formula/vibecopy.rb` — update `url` version and `sha256`
5. Commit and push the formula update
6. Users get the new version via `brew update && brew upgrade vibecopy`
