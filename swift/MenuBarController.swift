import Cocoa

class MenuBarController: NSObject {
    private var statusItem: NSStatusItem!
    private var currentState: VibecopyState?
    private var previewWindow: PreviewWindowController?
    private weak var stateWatcher: StateWatcher?
    private var lastShownOpID: String = ""

    override init() {
        super.init()
        setupStatusItem()
    }

    // Allow the AppDelegate to inject the watcher so we can write control.json.
    func setWatcher(_ watcher: StateWatcher) {
        self.stateWatcher = watcher
    }

    // Called by AppDelegate when StateWatcher fires a new state.
    func update(state: VibecopyState) {
        currentState = state
        updateIcon(running: state.running)
        // Show preview if there's a new op since last shown.
        checkForNewOp(state: state)
    }

    // MARK: - Setup

    private func setupStatusItem() {
        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)

        if let button = statusItem.button {
            if let image = NSImage(systemSymbolName: "doc.on.clipboard.fill", accessibilityDescription: "Vibecopy") {
                image.isTemplate = true  // adapts to light/dark menu bar
                button.image = image
            } else {
                button.title = "VC"
            }
            button.toolTip = "Vibecopy"
        }

        statusItem.menu = buildMenu()
    }

    private func updateIcon(running: Bool) {
        // No icon changes for now — could add a paused indicator later.
        _ = running
    }

    // MARK: - Menu construction

    private func buildMenu() -> NSMenu {
        let menu = NSMenu()

        // Status label
        let statusItem = NSMenuItem(title: statusLabel(), action: nil, keyEquivalent: "")
        statusItem.isEnabled = false
        menu.addItem(statusItem)

        menu.addItem(.separator())

        // Pause / Resume toggle
        let paused = currentState == nil ? false : isPaused()
        let pauseTitle = paused ? "Resume Vibecopy" : "Pause Vibecopy"
        menu.addItem(NSMenuItem(title: pauseTitle, action: #selector(togglePause), keyEquivalent: ""))

        menu.addItem(.separator())

        // Last 5 ops
        if let ops = currentState?.lastOps, !ops.isEmpty {
            let header = NSMenuItem(title: "Recent cleans:", action: nil, keyEquivalent: "")
            header.isEnabled = false
            menu.addItem(header)

            for op in ops.reversed() {
                let item = buildOpMenuItem(op: op)
                menu.addItem(item)
            }
        } else {
            let none = NSMenuItem(title: "No operations yet", action: nil, keyEquivalent: "")
            none.isEnabled = false
            menu.addItem(none)
        }

        menu.addItem(.separator())

        // Quit
        menu.addItem(NSMenuItem(title: "Quit Vibecopy", action: #selector(quitApp), keyEquivalent: "q"))

        // Set target for all items with actions.
        for item in menu.items {
            if item.action != nil && item.target == nil {
                item.target = self
            }
        }

        return menu
    }

    private func statusLabel() -> String {
        guard let state = currentState else {
            return "Vibecopy — starting…"
        }
        if state.running {
            return isPaused() ? "Vibecopy — paused" : "Vibecopy — running"
        }
        return "Vibecopy — stopped"
    }

    private func isPaused() -> Bool {
        guard let data = try? Data(contentsOf: URL(fileURLWithPath: StateWatcher.controlFilePath)),
              let ctrl = try? JSONDecoder().decode(Control.self, from: data)
        else { return false }
        return ctrl.paused
    }

    private func buildOpMenuItem(op: OpRecord) -> NSMenuItem {
        let delta = op.savedBytes >= 0 ? "-\(op.savedBytes)B" : "+\(-op.savedBytes)B"
        let age = relativeTime(op.timestamp)
        let title = "\(op.type) · \(delta) · \(age)"
        let item = NSMenuItem(title: title, action: #selector(opItemClicked(_:)), keyEquivalent: "")
        item.target = self
        item.representedObject = op
        return item
    }

    private func relativeTime(_ date: Date) -> String {
        let secs = Int(-date.timeIntervalSinceNow)
        if secs < 60 { return "\(secs)s ago" }
        if secs < 3600 { return "\(secs / 60)m ago" }
        return "\(secs / 3600)h ago"
    }

    private func checkForNewOp(state: VibecopyState) {
        guard let lastOp = state.lastOps.last else { return }
        // Show preview only if this is a new op we haven't shown yet.
        guard lastOp.id != lastShownOpID else { return }
        // And only if it's recent (within 5s) — avoids re-showing old ops on restart.
        let age = -lastOp.timestamp.timeIntervalSinceNow
        guard age < 5.0 else { return }
        lastShownOpID = lastOp.id
        showPreview(for: lastOp)
    }

    // MARK: - Actions

    @objc private func togglePause() {
        let newPaused = !isPaused()
        getWatcher()?.writePaused(newPaused)
        // Rebuild menu to reflect new state.
        statusItem.menu = buildMenu()
    }

    @objc private func opItemClicked(_ sender: NSMenuItem) {
        guard let op = sender.representedObject as? OpRecord else { return }
        showPreview(for: op)
    }

    @objc private func quitApp() {
        NSLog("VibecopyMenu: quit requested — killing daemon + bootout launchd")

        // Kill the Go daemon child cleanly BEFORE bootout SIGTERMs us, so
        // we don't leave it as an orphan.
        if let app = NSApplication.shared.delegate as? AppDelegate {
            app.killDaemon()
        }

        // Unload from launchd. KeepAlive=true would otherwise relaunch us
        // within 10s after NSApp.terminate. bootout removes the in-memory
        // service entry AND sends SIGTERM to running instances (us).
        // The plist on disk stays, so the next login revives Vibecopy.
        let uid = getuid()
        let label = "gui/\(uid)/com.vibecopy.daemon"
        let proc = Process()
        proc.launchPath = "/bin/launchctl"
        proc.arguments = ["bootout", label]
        do {
            try proc.run()
            proc.waitUntilExit()
        } catch {
            NSLog("VibecopyMenu: bootout failed (%@), falling back to terminate",
                  error.localizedDescription)
            NSApplication.shared.terminate(self)
        }
    }

    // MARK: - Preview window

    func showPreview(for op: OpRecord) {
        previewWindow?.close()
        let ctrl = PreviewWindowController(op: op, stateWatcher: getWatcher())
        ctrl.showWindow(nil)
        previewWindow = ctrl
    }

    private func getWatcher() -> StateWatcher? {
        return stateWatcher
    }
}
