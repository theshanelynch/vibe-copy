import Cocoa

class AppDelegate: NSObject, NSApplicationDelegate {
    var menuBarController: MenuBarController?
    var stateWatcher: StateWatcher?
    var daemonProcess: Process?

    func applicationDidFinishLaunching(_ notification: Notification) {
        // Spawn the Go daemon as a child process.
        spawnDaemon()

        // Set up state watcher first so menu bar can reference it.
        let watcher = StateWatcher()
        stateWatcher = watcher

        // Set up menu bar controller and give it a reference to the watcher.
        let mbc = MenuBarController()
        mbc.setWatcher(watcher)
        menuBarController = mbc

        // Wire watcher → menu bar controller.
        watcher.onStateChange = { [weak mbc] state in
            DispatchQueue.main.async {
                mbc?.update(state: state)
            }
        }
        watcher.start()
    }

    func applicationWillTerminate(_ notification: Notification) {
        stateWatcher?.stop()
        killDaemon()
    }

    // MARK: - Daemon lifecycle

    private func spawnDaemon() {
        let bundle = Bundle.main
        let daemonURL = bundle.bundleURL
            .appendingPathComponent("Contents/MacOS/vibecopy")

        guard FileManager.default.fileExists(atPath: daemonURL.path) else {
            NSLog("VibecopyMenu: daemon binary not found at %@", daemonURL.path)
            return
        }

        let proc = Process()
        proc.executableURL = daemonURL
        proc.arguments = ["--daemon"]

        // Inherit stdout/stderr so daemon logs go to the same launchd log file.
        proc.standardOutput = FileHandle.standardOutput
        proc.standardError = FileHandle.standardError

        proc.terminationHandler = { [weak self] p in
            NSLog("VibecopyMenu: daemon exited with status %d", p.terminationStatus)
            // If the app is still running and the daemon died unexpectedly,
            // restart it after a brief delay.
            if self?.daemonProcess === p {
                DispatchQueue.global().asyncAfter(deadline: .now() + 2.0) {
                    self?.spawnDaemon()
                }
            }
        }

        do {
            try proc.run()
            daemonProcess = proc
            NSLog("VibecopyMenu: spawned vibecopy --daemon (pid %d)", proc.processIdentifier)
        } catch {
            NSLog("VibecopyMenu: failed to spawn daemon: %@", error.localizedDescription)
        }
    }

    private func killDaemon() {
        guard let proc = daemonProcess, proc.isRunning else { return }
        proc.terminate()
        // Give it a moment to exit cleanly before the process group goes away.
        proc.waitUntilExit()
        daemonProcess = nil
        NSLog("VibecopyMenu: daemon terminated")
    }
}
