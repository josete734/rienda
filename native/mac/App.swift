import AppKit
import Combine
import SwiftUI
import WebKit
import UniformTypeIdentifiers

// The WKWebView is a local settings surface, not a general-purpose browser.
final class LocalNavigation: NSObject, WKNavigationDelegate, WKUIDelegate {
    func webView(_ webView: WKWebView, runOpenPanelWith parameters: WKOpenPanelParameters,
                 initiatedByFrame frame: WKFrameInfo, completionHandler: @escaping ([URL]?) -> Void) {
        guard frame.isMainFrame, let url = webView.url, Self.allowed(url), url.port == panelPort,
              let window = webView.window else { completionHandler(nil); return }
        let picker = NSOpenPanel()
        picker.allowsMultipleSelection = false
        picker.canChooseDirectories = false
        picker.allowedContentTypes = [.png, .jpeg, .webP]
        picker.beginSheetModal(for: window) { answer in completionHandler(answer == .OK ? picker.urls : nil) }
    }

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

final class DesktopHost: NSObject, NSApplicationDelegate, NSWindowDelegate, ObservableObject {
    @Published var phase = "idle"
    @Published private var language = "auto"
    private var core: Process?
    private var writer: PipeWriter?
    private var window: NSWindow?
    private var taskWindow: NSWindow?
    private var navigation: LocalNavigation?
    private var closing = false
    private let worker = DispatchQueue(label: "app.rienda.accessibility", qos: .userInitiated, autoreleaseFrequency: .workItem)
    private let bridge = AccessibilityBridge()

    // The menu bar follows the language chosen in the panel.
    func label(_ en: String, _ es: String) -> String {
        let spanish = language == "auto" ? Locale.preferredLanguages.first?.hasPrefix("es") == true : language == "es"
        return spanish ? es : en
    }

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
        let drained = DispatchGroup()
        drained.enter()
        process.terminationHandler = { [weak self] task in
            // Read everything the core said first. Its last message sets the language of the alert.
            drained.notify(queue: .main) {
                guard let self, !self.closing else { return }
                if task.terminationStatus != 0 { self.failed(task.terminationStatus) } else { NSApp.terminate(nil) }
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
            drained.leave()
        }
        for (name, action) in [
            (NSWorkspace.sessionDidResignActiveNotification, #selector(locked)),
            (NSWorkspace.willSleepNotification, #selector(locked)),
            (NSWorkspace.sessionDidBecomeActiveNotification, #selector(unlocked)),
            (NSWorkspace.didWakeNotification, #selector(unlocked)),
        ] { NSWorkspace.shared.notificationCenter.addObserver(self, selector: action, name: name, object: nil) }
        // AppKit holds distributed notifications back while another app is in front, unless told otherwise.
        for (name, action) in [
            ("com.apple.screenIsLocked", #selector(locked)),
            ("com.apple.screenIsUnlocked", #selector(unlocked)),
        ] {
            DistributedNotificationCenter.default().addObserver(self, selector: action, name: .init(name),
                object: nil, suspensionBehavior: .deliverImmediately)
        }
        if AccessibilityBridge.isLocked() { locked() }
    }

    @objc private func locked() { writer?.send(["op": "lock"]) }

    // Any process can post these notifications, and waking may end at the login
    // screen. Trust the session state, which can take a moment to settle.
    @objc private func unlocked() { confirmUnlock(attempts: 5) }
    private func confirmUnlock(attempts: Int) {
        DispatchQueue.main.asyncAfter(deadline: .now() + 1) { [weak self] in
            if !AccessibilityBridge.isLocked() { self?.writer?.send(["op": "unlock"]) }
            else if attempts > 1 { self?.confirmUnlock(attempts: attempts - 1) }
        }
    }

    private func receive(_ message: Message, writer: PipeWriter) {
        if let identifier = message["id"] as? String {
            if ["permission", "sources"].contains(message["op"] as? String ?? "") {
                // Make way for the system prompt and System Settings.
                DispatchQueue.main.async { [weak self] in self?.float(false) }
            }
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
                    self.language = message["language"] as? String ?? "auto"
                    guard value != self.phase else { return }
                    self.phase = value
                    self.float(value == "pending")
                    if value == "pending" {
                        self.window?.deminiaturize(nil)
                        self.window?.orderFrontRegardless()
                    }
                }
            }
        }
    }

    // A pending request stays above other apps and full-screen spaces until it is answered.
    private func float(_ on: Bool) {
        guard let window, !window.styleMask.contains(.fullScreen) else { return }
        window.level = on ? .floating : .normal
        window.collectionBehavior = on ? [.canJoinAllSpaces, .fullScreenAuxiliary] : []
    }

    private func display(_ url: URL) {
        guard let port = url.port else { return }
        navigation = LocalNavigation(port: port)
        let options = WKWebViewConfiguration()
        options.websiteDataStore = .nonPersistent()
        options.preferences.javaScriptCanOpenWindowsAutomatically = false
        let web = WKWebView(frame: .zero, configuration: options)
        web.navigationDelegate = navigation
        web.uiDelegate = navigation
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

    func pause() { writer?.send(["op": "stop"]) }

    func show() {
        guard let window else { writer?.send(["op": "open"]); return }
        NSApp.activate()
        window.makeKeyAndOrderFront(nil)
    }

    func refresh() { writer?.send(["op": "open"]) }

    @MainActor func showTasks() {
        if taskWindow == nil {
            let panel = NSWindow(contentViewController: NSHostingController(rootView: TaskPanel(host: self)))
            panel.title = "Rienda Tasks"
            panel.isReleasedWhenClosed = false
            panel.delegate = self
            panel.setContentSize(NSSize(width: 640, height: 480))
            panel.center()
            taskWindow = panel
        }
        NSApp.activate()
        taskWindow?.makeKeyAndOrderFront(nil)
    }

    func windowWillClose(_ notification: Notification) {
        if let closing = notification.object as? NSWindow, closing === taskWindow {
            taskWindow = nil
        }
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        show()
        return true
    }

    func applicationWillTerminate(_ notification: Notification) {
        closing = true
        writer?.send(["op": "quit"])
        if let core, core.isRunning { core.terminate() }
    }

    // The core exits with 3 when its port is taken and 4 when it can't read the settings.
    private func failed(_ code: Int32 = 1) {
        let error = NSAlert()
        error.messageText = label("Rienda couldn't start", "Rienda no se ha podido iniciar")
        switch code {
        case 3:
            error.informativeText = label("Another app is using port 47822. Close it and open Rienda again.",
                "Otra aplicación usa el puerto 47822. Ciérrala y vuelve a abrir Rienda.")
        case 4:
            error.informativeText = label("Rienda can't read its settings. Move or delete this file and open Rienda again.",
                "Rienda no puede leer sus ajustes. Mueve o borra este archivo y vuelve a abrir Rienda.")
                + "\n\n~/Library/Application Support/Rienda/settings.json"
        default:
            error.messageText = label("Rienda has stopped", "Rienda se ha detenido")
            error.informativeText = label("Open it again. If this keeps happening, install the complete app again from the disk image.",
                "Vuelve a abrirla. Si sigue ocurriendo, instala de nuevo la aplicación completa desde la imagen de disco.")
        }
        NSApp.activate()
        error.runModal()
        NSApp.terminate(nil)
    }

    var symbol: String {
        switch phase {
        case "visual", "read_images", "control_images": return "camera.fill"
        case "control": return "cursorarrow.click.2"
        case "read": return "eye.fill"
        case "pending": return "bell.badge.fill"
        case "paused": return "pause.circle"
        default: return "rectangle.on.rectangle"
        }
    }
    var caption: String {
        switch phase {
        case "control_images": return label("Control and screenshots", "Control y capturas")
        case "read_images": return label("Read and screenshots", "Lectura y capturas")
        case "visual": return label("Sharing images", "Compartiendo imágenes")
        case "control": return label("Control active", "Control activo")
        case "read": return label("Read-only access", "Acceso de lectura")
        case "pending": return label("Review a request", "Revisa una solicitud")
        case "paused": return label("Paused", "En pausa")
        default: return label("No window shared", "Sin ventanas compartidas")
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
                Label(host.label("Open Rienda", "Abrir Rienda"), systemImage: "macwindow").frame(maxWidth: .infinity)
            }.controlSize(.large).buttonStyle(.borderedProminent).tint(Color(red: 0.89, green: 0.27, blue: 0.1))
            Button { host.showTasks() } label: {
                Label(host.label("Background tasks", "Tareas en segundo plano"), systemImage: "checklist")
            }.buttonStyle(.plain)
            if host.phase != "paused" {
                Button(role: .destructive) { host.pause() } label: {
                    Label(host.label("Stop sharing and pause", "Detener y pausar acceso"), systemImage: "stop.circle")
                }.buttonStyle(.plain)
            }
            Divider()
            HStack {
                Button(host.label("Reload panel", "Recargar panel")) { host.refresh() }.buttonStyle(.link)
                Spacer()
                Button(host.label("Quit", "Salir")) { NSApp.terminate(nil) }.keyboardShortcut("q")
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
