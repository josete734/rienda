// An off-screen, offline document owned by the job. No desktop or browser session.
import AppKit
import WebKit

@main @MainActor
final class Report: NSObject, WKNavigationDelegate {
    private let web: WKWebView
    override init() {
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .nonPersistent()
        config.defaultWebpagePreferences.allowsContentJavaScript = false
        web = WKWebView(frame: NSRect(x: 0, y: 0, width: 800, height: 1040), configuration: config)
        super.init()
        web.navigationDelegate = self
    }

    static func main() {
        let app = NSApplication.shared
        app.setActivationPolicy(.prohibited)
        guard let text = String(data: FileHandle.standardInput.readDataToEndOfFile(), encoding: .utf8),
              !text.isEmpty, text.utf8.count <= 8192 else { exit(2) }
        let report = Report()
        let parts = text.split(separator: "\n", maxSplits: 1, omittingEmptySubsequences: false)
        func escape(_ value: Substring) -> String {
            value.replacingOccurrences(of: "&", with: "&amp;").replacingOccurrences(of: "<", with: "&lt;")
                .replacingOccurrences(of: ">", with: "&gt;")
        }
        report.web.loadHTMLString("""
        <!doctype html><meta charset="utf-8">
        <meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
        <style>
        *{box-sizing:border-box}body{margin:0;color:#242322;background:#fff;font:20px/1.53 -apple-system,sans-serif}
        article{padding:68px 62px;overflow-wrap:anywhere;white-space:pre-wrap}
        header{font-size:14px;letter-spacing:2px;color:#226451;font-weight:600;border-top:4px solid;padding:16px 0 42px}
        h1{font-size:39px;line-height:1.13;letter-spacing:-1px;margin:0 0 28px}
        </style><article><header>RIENDA</header><h1>\(escape(parts[0]))</h1><main>\(parts.count == 2 ? escape(parts[1]) : "")</main></article>
        """, baseURL: nil)
        withExtendedLifetime(report) { app.run() }
    }

    func webView(_ view: WKWebView, didFinish navigation: WKNavigation!) {
        Task { @MainActor in
            do {
                let height = try await view.evaluateJavaScript("document.querySelector('article').offsetHeight")
                guard let h = height as? Int, h > 0, h <= 16000 else { exit(3) }
                let rect = NSRect(x: 0, y: 0, width: 800, height: max(1040, h))
                view.setFrameSize(rect.size)
                let config = WKPDFConfiguration()
                config.rect = rect
                let pdf = try await view.pdf(configuration: config)
                guard pdf.starts(with: "%PDF-".utf8), pdf.count <= 8_388_608 else { exit(4) }
                try pdf.write(to: URL(fileURLWithPath: "report.pdf"), options: .atomic)
                let crop = WKSnapshotConfiguration()
                crop.rect = NSRect(x: 0, y: 0, width: 800, height: 1040)
                crop.snapshotWidth = 800
                let preview = try await view.takeSnapshot(configuration: crop)
                guard let bitmap = preview.tiffRepresentation.flatMap(NSBitmapImageRep.init(data:)),
                      let png = bitmap.representation(using: .png, properties: [:]),
                      png.count <= 2_097_152 else { exit(5) }
                try png.write(to: URL(fileURLWithPath: "preview.png"), options: .atomic)
                exit(0)
            } catch { exit(6) }
        }
    }

    func webView(_ webView: WKWebView, didFail navigation: WKNavigation!, withError error: Error) { exit(7) }
    func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { exit(8) }
}
