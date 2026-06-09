import Cocoa

class AppDelegate: NSObject, NSApplicationDelegate {
    var menuBarController: MenuBarController?
    var stateWatcher: StateWatcher?
    var daemonProcess: Process?
    private var sigtermSource: DispatchSourceSignal?
    private var sigintSource: DispatchSourceSignal?

    func applicationDidFinishLaunching(_ notification: Notification) {
        // Trap SIGTERM (launchd kickstart -k, system shutdown) so we can
        // clean up the daemon child. AppKit doesn't run applicationWillTerminate
        // on SIGTERM by default — without this, every restart leaks an orphan.
        installSignalHandlers()

        // Belt-and-suspenders: kill any orphan daemon binaries from a prior
        // crash, kickstart, or rebuild before we spawn our own.
        cleanupOrphanDaemons()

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
            // Restart only if (a) we're still the current daemon ref AND
            // (b) the app isn't terminating. quitApp clears daemonProcess
            // BEFORE this fires, so user-initiated quit won't trigger a
            // respawn loop.
            guard let self = self else { return }
            if self.daemonProcess === p {
                DispatchQueue.global().asyncAfter(deadline: .now() + 2.0) {
                    self.spawnDaemon()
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

    // cleanupOrphanDaemons runs pkill against the daemon binary's full path
    // to kill any stale vibecopy --daemon processes from previous launches.
    // Runs synchronously before spawnDaemon so we start from a clean slate.
    private func cleanupOrphanDaemons() {
        let proc = Process()
        proc.launchPath = "/usr/bin/pkill"
        proc.arguments = ["-f", "/Applications/Vibecopy.app/Contents/MacOS/vibecopy --daemon"]
        do {
            try proc.run()
            proc.waitUntilExit()
            // pkill returns 1 if no matches; that's fine.
            NSLog("VibecopyMenu: cleanupOrphanDaemons completed (exit=%d)", proc.terminationStatus)
        } catch {
            NSLog("VibecopyMenu: pkill failed: %@", error.localizedDescription)
        }
    }

    // installSignalHandlers wires SIGTERM/SIGINT to call killDaemon + exit
    // cleanly. AppKit's applicationWillTerminate only runs on Cocoa-initiated
    // termination, not OS signals — so launchd kickstart -k or shutdown would
    // otherwise leave the daemon child as an orphan.
    private func installSignalHandlers() {
        // The closure captured by signal() can't reference self (C function
        // pointer), so we use a global flag + a dispatch source that runs
        // on the main thread where AppKit objects are safe.
        let termSrc = DispatchSource.makeSignalSource(signal: SIGTERM, queue: .main)
        termSrc.setEventHandler { [weak self] in
            NSLog("VibecopyMenu: SIGTERM received — killing daemon and exiting")
            self?.killDaemon()
            self?.stateWatcher?.stop()
            exit(0)
        }
        termSrc.resume()
        // Ignore the default SIGTERM action so our handler fires instead.
        signal(SIGTERM, SIG_IGN)
        // Hold a strong reference on self so the source isn't deallocated.
        self.sigtermSource = termSrc

        // Same treatment for SIGINT in case someone Ctrl+C's the bundle from
        // a terminal during dev.
        let intSrc = DispatchSource.makeSignalSource(signal: SIGINT, queue: .main)
        intSrc.setEventHandler { [weak self] in
            NSLog("VibecopyMenu: SIGINT received — killing daemon and exiting")
            self?.killDaemon()
            self?.stateWatcher?.stop()
            exit(0)
        }
        intSrc.resume()
        signal(SIGINT, SIG_IGN)
        self.sigintSource = intSrc
    }

    func killDaemon() {
        guard let proc = daemonProcess, proc.isRunning else { return }
        // Clear daemonProcess first so terminationHandler won't respawn.
        daemonProcess = nil
        proc.terminate()
        proc.waitUntilExit()
        NSLog("VibecopyMenu: daemon terminated")
    }
}
