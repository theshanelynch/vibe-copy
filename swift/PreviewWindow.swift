import Cocoa
import SwiftUI

// NonKeyWindow overrides canBecomeKey so the preview window never steals
// focus from the user's active application — see plan §3.
class NonKeyWindow: NSWindow {
    override var canBecomeKey: Bool { false }
    override var canBecomeMain: Bool { false }
}

// PreviewWindowController manages the borderless preview window that appears
// in the top-left corner of the main screen after each Opt+C clean.
class PreviewWindowController: NSWindowController {
    private var dismissTimer: Timer?
    private let op: OpRecord
    private var watcher: StateWatcher?

    init(op: OpRecord, stateWatcher: StateWatcher?) {
        self.op = op
        self.watcher = stateWatcher

        let window = PreviewWindowController.makeWindow()
        super.init(window: window)

        let content = PreviewView(op: op) {
            // Revert action
            stateWatcher?.writeRevertRequest(id: op.id)
            self.close()
        } onDismiss: {
            self.close()
        }

        let hosting = NSHostingView(rootView: content)
        hosting.frame = window.contentRect(forFrameRect: window.frame)
        hosting.autoresizingMask = [.width, .height]
        window.contentView = hosting

        // Position in top-left of main screen.
        positionWindow(window)

        // Schedule auto-dismiss.
        scheduleDismiss()
    }

    required init?(coder: NSCoder) { fatalError("not implemented") }

    override func showWindow(_ sender: Any?) {
        // orderFrontRegardless so window appears without activating the app
        // or stealing key window status from the user's active application.
        window?.orderFrontRegardless()
    }

    override func close() {
        dismissTimer?.invalidate()
        dismissTimer = nil
        window?.orderOut(nil)
    }

    // MARK: - Helpers

    private static func makeWindow() -> NonKeyWindow {
        let w = NonKeyWindow(
            contentRect: NSRect(x: 0, y: 0, width: 480, height: 200),
            styleMask: [.borderless],
            backing: .buffered,
            defer: false
        )
        w.level = .floating            // Always on top
        w.isOpaque = false
        w.backgroundColor = .clear
        w.hasShadow = true
        w.canHide = false
        w.isReleasedWhenClosed = false
        return w
    }

    private func positionWindow(_ window: NSWindow) {
        guard let screen = NSScreen.main else { return }
        let visibleFrame = screen.visibleFrame  // respects menu bar + Dock
        let padding: CGFloat = 16
        let x = visibleFrame.minX + padding
        let y = visibleFrame.maxY - window.frame.height - padding
        window.setFrameOrigin(NSPoint(x: x, y: y))
    }

    private func scheduleDismiss() {
        dismissTimer = Timer.scheduledTimer(withTimeInterval: 3.0, repeats: false) { [weak self] _ in
            DispatchQueue.main.async { self?.close() }
        }
    }
}

// MARK: - SwiftUI content

struct PreviewView: View {
    let op: OpRecord
    let onRevert: () -> Void
    let onDismiss: () -> Void

    var body: some View {
        ZStack {
            // Background
            RoundedRectangle(cornerRadius: 12)
                .fill(Color(NSColor.windowBackgroundColor))
                .shadow(radius: 8)

            VStack(alignment: .leading, spacing: 8) {
                // Header row
                HStack {
                    Image(systemName: iconName(for: op.type))
                        .foregroundColor(.accentColor)
                    Text("\(op.type) · \(deltaLabel())")
                        .font(.headline)
                    Spacer()
                    Button(action: onDismiss) {
                        Image(systemName: "xmark.circle.fill")
                            .foregroundColor(.secondary)
                    }
                    .buttonStyle(.plain)
                }

                Divider()

                // Two-pane diff: original (left) | cleaned (right)
                HStack(alignment: .top, spacing: 8) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("Original")
                            .font(.caption2)
                            .foregroundColor(.secondary)
                        Text(truncated(op.originalPreview))
                            .font(.system(.caption, design: .monospaced))
                            .foregroundColor(Color(NSColor.systemRed).opacity(0.8))
                            .lineLimit(3)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .frame(maxWidth: .infinity)

                    Divider()

                    VStack(alignment: .leading, spacing: 2) {
                        Text("Cleaned")
                            .font(.caption2)
                            .foregroundColor(.secondary)
                        Text(truncated(op.cleanedPreview))
                            .font(.system(.caption, design: .monospaced))
                            .foregroundColor(.primary)
                            .lineLimit(3)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .frame(maxWidth: .infinity)
                }
                .frame(maxHeight: 80)

                Divider()

                // Button row
                HStack {
                    Button(action: onRevert) {
                        Label("Revert", systemImage: "arrow.uturn.backward")
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)

                    Spacer()

                    Button(action: onDismiss) {
                        Text("Dismiss")
                    }
                    .buttonStyle(.borderless)
                    .controlSize(.small)
                    .foregroundColor(.secondary)
                }
            }
            .padding(12)
        }
        .frame(width: 480, height: 200)
    }

    private func deltaLabel() -> String {
        if op.savedBytes > 0 {
            return "saved \(op.savedBytes)B"
        } else if op.savedBytes < 0 {
            return "expanded \(-op.savedBytes)B"
        }
        return "no size change"
    }

    private func iconName(for type: String) -> String {
        switch type.lowercased() {
        case "code":   return "chevron.left.forwardslash.chevron.right"
        case "json":   return "curlybraces"
        case "prose":  return "text.alignleft"
        case "csv":    return "tablecells"
        case "password": return "lock.fill"
        case "slack":  return "bubble.left.fill"
        default:       return "doc.on.clipboard.fill"
        }
    }

    private func truncated(_ s: String) -> String {
        let max = 120
        if s.count <= max { return s }
        return String(s.prefix(max)) + "…"
    }
}
