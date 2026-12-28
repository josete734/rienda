// Exercise the UI embedded in a packaged core. The test owns the pipes and
// supplies no native desktop adapter. All actions stay in the practice window.
import AppKit
import Foundation
import WebKit

@main
struct WebPanel {
    enum Failure: Error { case startup, panel }
    @MainActor static func main() {
        guard ProcessInfo.processInfo.environment["GITHUB_ACTIONS"] == "true",
              ProcessInfo.processInfo.environment["RIENDA_RUNNER_ENVIRONMENT"] == "github-hosted",
              CommandLine.arguments.count == 2 else { exit(2) }
        let app = NSApplication.shared
        app.setActivationPolicy(.accessory)
        Task { @MainActor in
            do {
                try await run()
                print("WebKit panel: approved practice, toggled lamp, stopped, changed duration, theme and language.")
                exit(0)
            } catch {
                // A failed navigation may carry the launch ticket in its URL.
                print("WebKit panel test failed at \(stage).")
                exit(1)
            }
        }
        app.run()
    }

    @MainActor static var stage = "startup"

    @MainActor static func run() async throws {
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .nonPersistent()
        let frame = NSRect(x: 0, y: 0, width: 1060, height: 730)
        let web = WKWebView(frame: frame, configuration: config)
        let panel = NSWindow(contentRect: frame, styleMask: [.titled], backing: .buffered, defer: false)
        panel.contentView = web
        panel.orderFront(nil)
        let child = Process()
        let input = Pipe(), output = Pipe()
        child.standardInput = input
        child.standardOutput = output
        child.executableURL = URL(fileURLWithPath: CommandLine.arguments[1])
        child.arguments = ["--desktop"]
        let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: false)
        var env = ProcessInfo.processInfo.environment
        env["HOME"] = folder.path
        child.environment = env
        try child.run()
        defer {
            try? input.fileHandleForWriting.close()
            if child.isRunning { child.terminate() }
            child.waitUntilExit()
            try? FileManager.default.removeItem(at: folder)
        }
        let data = output.fileHandleForReading.availableData
        guard let line = data.split(separator: 10).first,
              let message = try JSONSerialization.jsonObject(with: Data(line)) as? [String: Any],
              let link = message["url"] as? String, link.hasPrefix("http://127.0.0.1:47821/#open/"),
              let url = URL(string: link) else { throw Failure.startup }

        web.load(URLRequest(url: url))
        func wait(_ name: String, _ condition: String) async throws {
            stage = name
            for _ in 0..<120 {
                if let ready = try? await web.evaluateJavaScript("Boolean(\(condition))") as? Bool, ready {
                    return
                }
                try await Task.sleep(nanoseconds: 100_000_000)
            }
            throw Failure.panel
        }
        func click(_ action: String) async throws {
            let item = "document.querySelector('button[data-action=\"\(action)\"]')"
            try await wait(action, "\(item) && !\(item).disabled && !running")
            _ = try await web.evaluateJavaScript("\(item).click()")
        }
        try await wait("initial load", "document.querySelector('.hero') && !location.hash")
        try await click("practice")
        try await click("allow-practice")
        try await wait("practice light on", "document.querySelector('.lamp.lit')")
        try await click("try")
        try await wait("practice light off", "document.querySelector('.lamp:not(.lit)')")
        try await click("stop")
        try await wait("session stopped", "!document.querySelector('.lamp')")
        try await click("limit-open")
        try await click("confirm")
        try await wait("unlimited selected", "state.preferences.untilStopped")
        try await click("practice")
        try await click("allow-practice")
        try await wait("open practice", "state.session?.untilStopped && document.querySelector('.lamp.lit')")
        try await click("stop")
        try await wait("open practice stopped", "!state.session")
        try await click("limit-5")
        try await wait("timer restored", "!state.preferences.untilStopped && state.preferences.minutes === 5")
        try await click("nav-settings")
        try await click("theme-dark")
        try await wait("dark theme", "document.documentElement.dataset.theme === 'dark'")
        for (code, title) in [("es", "Ajustes"), ("en", "Settings")] {
            _ = try await web.evaluateJavaScript("""
                document.querySelector('#language').value = '\(code)';
                document.querySelector('#language').dispatchEvent(new Event('change', { bubbles: true }));
                """)
            try await wait("language \(code)", "document.documentElement.lang === '\(code)' && document.querySelector('.topbar h1').textContent === '\(title)' && !running")
        }
        panel.orderOut(nil)
    }
}
