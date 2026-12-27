import AppKit
import Combine
import SwiftUI
import WebKit

private let spanish = Locale.preferredLanguages.first?.hasPrefix("es") == true
private func localizedLabel(_ en: String, _ es: String) -> String { spanish ? es : en }

// The WKWebView is a local settings surface, not a general-purpose browser.
final class LocalNavigation: NSObject, WKNavigationDelegate {
    private let panelPort: Int
    init(port: Int) { self.panelPort = port }
    static func allowed(_ url: URL) -> Bool {
        guard let port = url.port, (1024...65535).contains(port), port != 47822 else { return false }
        return url.scheme == "http" && url.host == "127.0.0.1" &&
        url.user == nil && url.password == nil && url.path == "/" && url.query == nil
    }
    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
                 decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let url = action.request.url, Self.allowed(url), url.port == panelPort else {
            decisionHandler(.cancel)
            return
        }
        decisionHandler(.allow)
    }
}

final class PipeWriter {
    let sink: FileHandle
    private let lock = NSLock()
    init(_ sink: FileHandle) { self.sink = sink }
    func send(_ message: Message) {
        guard var line = try? JSONSerialization.data(withJSONObject: message) else { return }
        line.append(10)
        lock.lock()
        defer { lock.unlock() }
        try? sink.write(contentsOf: line)
    }
}

final class DesktopHost: NSObject, NSApplicationDelegate, ObservableObject {
    @Published var phase = "idle"
    private var core: Process?
    private var writer: PipeWriter?
    private var window: NSWindow?
    private var navigation: LocalNavigation?
    private var closing = false
    private let worker = DispatchQueue(label: "app.rienda.accessibility", qos: .userInitiated)
    private let bridge = AccessibilityBridge()

    func applicationDidFinishLaunching(_ notification: Notification) {
        guard let executable = Bundle.main.url(forAuxiliaryExecutable: "rienda-core") else {
            failed()
            return
        }
        let process = Process()
        let input = Pipe(), output = Pipe()
        process.executableURL = executable
        process.arguments = ["--desktop"]
        process.standardOutput = output
        process.standardInput = input
        let channel = PipeWriter(input.fileHandleForWriting)
        writer = channel
        process.terminationHandler = { [weak self] task in
            DispatchQueue.main.async {
                guard let self, !self.closing else { return }
                if task.terminationStatus != 0 { self.failed() } else { NSApp.terminate(nil) }
            }
        }
        do { try process.run() } catch { failed(); return }
        core = process
        let source = output.fileHandleForReading
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            var buffer = Data()
            while true {
                let chunk = source.availableData
                if chunk.isEmpty { break }
                buffer.append(chunk)
                if buffer.count > 2_000_000 { channel.send(["op": "quit"]); break }
                while let end = buffer.firstIndex(of: 10) {
                    let line = Data(buffer[..<end])
                    buffer.removeSubrange(...end)
                    guard let body = try? JSONSerialization.jsonObject(with: line) as? Message else { continue }
                    self?.receive(body, writer: channel)
                }
            }
        }
        NSWorkspace.shared.notificationCenter.addObserver(self, selector: #selector(lockSession),
            name: NSWorkspace.sessionDidResignActiveNotification, object: nil)
        NSWorkspace.shared.notificationCenter.addObserver(self, selector: #selector(lockSession),
            name: NSWorkspace.willSleepNotification, object: nil)
        DistributedNotificationCenter.default().addObserver(self, selector: #selector(lockSession),
            name: Notification.Name("com.apple.screenIsLocked"), object: nil)
    }

    private func receive(_ message: Message, writer: PipeWriter) {
        if let identifier = message["id"] as? String {
            worker.async { [bridge] in
                var answer = bridge.handle(message)
                answer["id"] = identifier
                writer.send(answer)
            }
        } else {
            DispatchQueue.main.async { [weak self] in
                guard let self else { return }
                if message["op"] as? String == "open", let text = message["url"] as? String,
                   let url = URL(string: text), LocalNavigation.allowed(url), url.fragment?.hasPrefix("open/") == true {
                    self.display(url)
                } else if let value = message["status"] as? String {
                    self.phase = value
                    if value == "pending" {
                        self.window?.orderFrontRegardless()
                        NSApp.requestUserAttention(.informationalRequest)
                    }
                }
            }
        }
    }

    private func display(_ url: URL) {
        guard let port = url.port else { return }
        navigation = LocalNavigation(port: port)
        let options = WKWebViewConfiguration()
        options.websiteDataStore = .nonPersistent()
        options.preferences.javaScriptCanOpenWindowsAutomatically = false
        let web = WKWebView(frame: .zero, configuration: options)
        web.navigationDelegate = navigation
        web.allowsBackForwardNavigationGestures = false
        let panel = window ?? NSWindow(contentRect: NSRect(x: 0, y: 0, width: 1060, height: 730),
            styleMask: [.titled, .closable, .miniaturizable, .resizable], backing: .buffered, defer: false)
        panel.title = "Rienda"
        panel.isReleasedWhenClosed = false
        panel.minSize = NSSize(width: 720, height: 550)
        panel.titlebarSeparatorStyle = .none
        panel.contentView = web
        if window == nil { panel.center() }
        window = panel
        web.load(URLRequest(url: url))
        show()
    }

    @objc func lockSession() { writer?.send(["op": "stop"]) }

    func show() {
        guard let window else { writer?.send(["op": "open"]); return }
        NSApp.activate()
        window.makeKeyAndOrderFront(nil)
    }

    func refresh() { writer?.send(["op": "open"]) }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        show()
        return true
    }

    func applicationWillTerminate(_ notification: Notification) {
        closing = true
        writer?.send(["op": "quit"])
        if let core, core.isRunning { core.terminate() }
    }

    private func failed() {
        let error = NSAlert()
        error.messageText = localizedLabel("Rienda couldn't start", "Rienda no se ha podido iniciar")
        error.informativeText = localizedLabel("Check that port 47822 is available and reopen the complete app.",
            "Comprueba que el puerto 47822 esté libre y vuelve a abrir la aplicación completa.")
        error.runModal()
        NSApp.terminate(nil)
    }

    var symbol: String {
        switch phase {
        case "control": return "cursorarrow.click.2"
        case "read": return "eye.fill"
        case "pending": return "bell.badge.fill"
        case "paused": return "pause.circle"
        default: return "rectangle.on.rectangle"
        }
    }
    var caption: String {
        switch phase {
        case "control": return localizedLabel("Control active", "Control activo")
        case "read": return localizedLabel("Read-only access", "Acceso de lectura")
        case "pending": return localizedLabel("Review a request", "Revisa una solicitud")
        case "paused": return localizedLabel("Paused", "En pausa")
        default: return localizedLabel("No window shared", "Sin ventanas compartidas")
        }
    }
}

struct TrayView: View {
    @ObservedObject var host: DesktopHost
    var body: some View {
        VStack(alignment: .leading, spacing: 15) {
            HStack(spacing: 10) {
                Image(nsImage: NSApp.applicationIconImage).resizable().frame(width: 42, height: 42)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Rienda").font(.headline)
                    Text(host.caption).font(.subheadline).foregroundStyle(.secondary)
                }
                Spacer()
                Image(systemName: host.symbol).font(.title3)
                    .foregroundStyle(host.phase == "idle" ? Color.secondary : Color.orange)
            }
            Button { host.show() } label: {
                Label(localizedLabel("Open Rienda", "Abrir Rienda"), systemImage: "macwindow").frame(maxWidth: .infinity)
            }.controlSize(.large).buttonStyle(.borderedProminent).tint(Color(red: 0.89, green: 0.27, blue: 0.1))
            if host.phase != "paused" {
                Button(role: .destructive) { host.lockSession() } label: {
                    Label(localizedLabel("Stop and pause", "Detener y pausar"), systemImage: "stop.circle")
                }.buttonStyle(.plain)
            }
            Divider()
            HStack {
                Button(localizedLabel("Reload panel", "Recargar panel")) { host.refresh() }.buttonStyle(.link)
                Spacer()
                Button(localizedLabel("Quit", "Salir")) { NSApp.terminate(nil) }.keyboardShortcut("q")
            }.font(.callout)
        }.padding(16).frame(width: 295)
    }
}

@main
struct RiendaApp: App {
    @NSApplicationDelegateAdaptor(DesktopHost.self) private var host
    var body: some Scene {
        MenuBarExtra {
            TrayView(host: host)
        } label: {
            Image(systemName: host.symbol).accessibilityLabel("Rienda • " + host.caption)
        }.menuBarExtraStyle(.window)
    }
}
