# LaunchAgents

`com.vibecopy.daemon.plist` runs `vibecopy --daemon` at user login. The daemon registers `Opt+C` as a global hotkey that cleans whatever's on the clipboard via vibecopy's content-aware formatter.

`ProcessType = Interactive` is **required** — Carbon's `RegisterEventHotKey` only works when the process has access to the WindowServer, which `Background` processes don't.

## Manual install (Homebrew install handles this automatically via `brew services`)

```bash
cp LaunchAgents/com.vibecopy.daemon.plist ~/Library/LaunchAgents/
launchctl bootstrap gui/$UID ~/Library/LaunchAgents/com.vibecopy.daemon.plist
```

## Manual uninstall

```bash
launchctl bootout gui/$UID/com.vibecopy.daemon
rm ~/Library/LaunchAgents/com.vibecopy.daemon.plist
```

## Logs

```bash
tail -f /tmp/vibecopy.log
```

## First-run permissions

macOS will prompt for **Accessibility** permission the first time the daemon tries to register Opt+C. Approve it in `System Settings > Privacy & Security > Accessibility`.
