import AppKit
import ScreenCaptureKit

// The caller runs on the serial desktop worker. Do not block the main queue.
final class CaptureBridge {
    private enum Source {
        case display(CGDirectDisplayID)
        case window(CGWindowID, pid_t, String)
    }
    private var sources: [String: Source] = [:]
    private var pinned: [String: CGWindowID] = [:]

    private final class ResultBox<T>: @unchecked Sendable {
        var value: T?
        let ready = DispatchSemaphore(value: 0)
    }

    private func receive<T>(_ start: (@escaping (T?) -> Void) -> Void) -> T? {
        let box = ResultBox<T>()
        start { value in box.value = value; box.ready.signal() }
        guard box.ready.wait(timeout: .now() + 3) == .success else { return nil }
        return box.value
    }

    private func content() -> SCShareableContent? {
        receive { done in
            SCShareableContent.getExcludingDesktopWindows(true, onScreenWindowsOnly: true) { data, _ in done(data) }
        }
    }

    func list() -> Message {
        sources.removeAll()
        guard let data = content() else { return ["error": "capture_permission"] }
        var entries: [Message] = []
        for (i, display) in data.displays.enumerated() {
            let id = "display:" + UUID().uuidString
            sources[id] = .display(display.displayID)
            entries.append(["id": id, "app": "Display \(i + 1)", "title": "\(display.width) × \(display.height)"])
        }
        for item in data.windows where item.windowLayer == 0 && item.isOnScreen {
            guard let app = item.owningApplication, app.processID != getpid(),
                  let title = item.title, !title.isEmpty else { continue }
            let id = UUID().uuidString
            sources[id] = .window(item.windowID, app.processID, title)
            entries.append(["id": id, "app": app.applicationName, "title": title])
            if entries.count >= 160 { break }
        }
        return ["windows": entries]
    }

    func visual(_ id: String) -> Message {
        guard let source = sources[id] else { return ["error": "closed"] }
        guard let data = content() else { return ["error": "capture_permission"] }
        switch source {
        case .display(let number):
            guard let display = data.displays.first(where: { $0.displayID == number }) else { return ["error": "closed"] }
            let own = data.windows.filter { $0.owningApplication?.processID == getpid() }
            return image(SCContentFilter(display: display, excludingWindows: own))
        case .window(let number, let pid, let title):
            guard let w = data.windows.first(where: {
                $0.windowID == number && $0.owningApplication?.processID == pid && $0.title == title && $0.isOnScreen
            }) else { return ["error": "closed"] }
            return image(SCContentFilter(desktopIndependentWindow: w))
        }
    }

    // AX does not publish an SCWindow ID. Require one exact match and pin it.
    // Never approximate with a rectangle copied from the desktop.
    func window(_ id: String, pid: pid_t, title: String, frame: CGRect) -> Message {
        guard let data = content() else { return ["error": "capture_permission"] }
        let matches = data.windows.filter {
            $0.isOnScreen && $0.windowLayer == 0 && $0.owningApplication?.processID == pid &&
            $0.title == title && !title.isEmpty && $0.frame.equalTo(frame)
        }
        guard matches.count == 1, let w = matches.first,
              pinned[id] == nil || pinned[id] == w.windowID else { return ["error": "capture_unavailable"] }
        pinned = [id: w.windowID]
        return image(SCContentFilter(desktopIndependentWindow: w))
    }

    private func image(_ filter: SCContentFilter) -> Message {
        let rect = filter.contentRect
        guard rect.width > 0, rect.height > 0, !AccessibilityBridge.isLocked() else { return ["error": "closed"] }
        let scale = min(CGFloat(filter.pointPixelScale), 1920 / max(rect.width, rect.height))
        let config = SCStreamConfiguration()
        config.width = max(1, Int(rect.width * scale))
        config.height = max(1, Int(rect.height * scale))
        config.showsCursor = false
        config.ignoreShadowsSingleWindow = true
        let shot: CGImage? = receive { done in
            SCScreenshotManager.captureImage(contentFilter: filter, configuration: config) { img, _ in done(img) }
        }
        guard let shot, !AccessibilityBridge.isLocked(),
              let bytes = NSBitmapImageRep(cgImage: shot).representation(using: .jpeg, properties: [.compressionFactor: 0.88]),
              bytes.count <= 3 * 1024 * 1024 else { return ["error": "capture_unavailable"] }
        return ["image": bytes.base64EncodedString()]
    }
}
