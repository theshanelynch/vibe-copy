import Foundation

// OpRecord mirrors the Go OpRecord struct in state.json.
struct OpRecord: Codable {
    let id: String
    let type: String
    let originalBytes: Int
    let cleanedBytes: Int
    let savedBytes: Int
    let timestamp: Date
    let originalPreview: String
    let cleanedPreview: String

    enum CodingKeys: String, CodingKey {
        case id
        case type
        case originalBytes = "original_bytes"
        case cleanedBytes = "cleaned_bytes"
        case savedBytes = "saved_bytes"
        case timestamp
        case originalPreview = "original_preview"
        case cleanedPreview = "cleaned_preview"
    }
}

// State mirrors the Go State struct in state.json.
struct VibecopyState: Codable {
    let running: Bool
    let startedAt: Date
    let lastOps: [OpRecord]

    enum CodingKeys: String, CodingKey {
        case running
        case startedAt = "started_at"
        case lastOps = "last_ops"
    }
}

// Control mirrors the Go Control struct in control.json.
struct Control: Codable {
    var paused: Bool
    var revertRequestedId: String

    enum CodingKeys: String, CodingKey {
        case paused
        case revertRequestedId = "revert_requested_id"
    }
}

// StateWatcher monitors ~/.cache/vibecopy/state.json for changes using a
// DispatchSource (kqueue-based file monitoring). Fires onStateChange when
// the file changes, with a 50ms debounce.
class StateWatcher {
    var onStateChange: ((VibecopyState) -> Void)?

    private var source: DispatchSourceFileSystemObject?
    private var fd: Int32 = -1
    private var debounceItem: DispatchWorkItem?
    private let queue = DispatchQueue(label: "com.vibecopy.stateWatcher", qos: .utility)

    private static var stateFilePath: String {
        let home = FileManager.default.homeDirectoryForCurrentUser.path
        return "\(home)/.cache/vibecopy/state.json"
    }

    static var cacheDir: String {
        let home = FileManager.default.homeDirectoryForCurrentUser.path
        return "\(home)/.cache/vibecopy"
    }

    static var controlFilePath: String {
        return "\(cacheDir)/control.json"
    }

    func start() {
        // Ensure the cache directory exists.
        try? FileManager.default.createDirectory(
            atPath: StateWatcher.cacheDir,
            withIntermediateDirectories: true,
            attributes: nil
        )

        openAndWatch()
    }

    func stop() {
        source?.cancel()
        if fd >= 0 {
            Darwin.close(fd)
            fd = -1
        }
    }

    // MARK: - Write control.json (called from menu bar / preview window)

    func writePaused(_ paused: Bool) {
        var ctrl = readControl() ?? Control(paused: false, revertRequestedId: "")
        ctrl.paused = paused
        writeControl(ctrl)
    }

    func writeRevertRequest(id: String) {
        var ctrl = readControl() ?? Control(paused: false, revertRequestedId: "")
        ctrl.revertRequestedId = id
        writeControl(ctrl)
    }

    // MARK: - Private helpers

    private func openAndWatch() {
        let path = StateWatcher.stateFilePath

        // Open (or create) the file so we have an fd to watch.
        fd = Darwin.open(path, O_RDONLY | O_CREAT, 0o644)
        guard fd >= 0 else {
            NSLog("StateWatcher: could not open %@, retrying in 2s", path)
            DispatchQueue.global().asyncAfter(deadline: .now() + 2) { [weak self] in
                self?.openAndWatch()
            }
            return
        }

        let src = DispatchSource.makeFileSystemObjectSource(
            fileDescriptor: fd,
            eventMask: [.write, .rename, .delete],
            queue: queue
        )

        src.setEventHandler { [weak self] in
            self?.scheduleRead()
        }

        src.setCancelHandler { [weak self] in
            if let self = self, self.fd >= 0 {
                Darwin.close(self.fd)
                self.fd = -1
            }
        }

        src.resume()
        self.source = src

        // Read immediately in case the file already has content.
        queue.async { [weak self] in self?.readAndNotify() }
    }

    private func scheduleRead() {
        debounceItem?.cancel()
        let item = DispatchWorkItem { [weak self] in
            self?.readAndNotify()
        }
        debounceItem = item
        queue.asyncAfter(deadline: .now() + 0.05, execute: item) // 50ms debounce
    }

    private func readAndNotify() {
        let path = StateWatcher.stateFilePath
        guard let data = try? Data(contentsOf: URL(fileURLWithPath: path)) else { return }
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        guard let state = try? decoder.decode(VibecopyState.self, from: data) else { return }
        onStateChange?(state)
    }

    private func readControl() -> Control? {
        let path = StateWatcher.controlFilePath
        guard let data = try? Data(contentsOf: URL(fileURLWithPath: path)) else { return nil }
        let decoder = JSONDecoder()
        return try? decoder.decode(Control.self, from: data)
    }

    private func writeControl(_ ctrl: Control) {
        let path = StateWatcher.controlFilePath
        let tmp = path + ".tmp"
        let encoder = JSONEncoder()
        encoder.outputFormatting = .prettyPrinted
        guard let data = try? encoder.encode(ctrl) else { return }
        // Write to tmp then rename — atomic on POSIX filesystems.
        guard (try? data.write(to: URL(fileURLWithPath: tmp), options: [])) != nil else { return }
        // rename(2) replaces atomically even if dst exists.
        rename(tmp, path)
    }
}
