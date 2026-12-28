// macOS demo for the README. All tasks live in memory until the window closes.
import AppKit
import SwiftUI

@main
struct Faro: App {
  @NSApplicationDelegateAdaptor(FaroDelegate.self) var delegate
  var body: some Scene {
    Window("Faro", id: "demo") {
      Board().frame(width: 534, height: 312)
    }.windowResizability(.contentSize)
  }
}
@MainActor final class FaroDelegate: NSObject, NSApplicationDelegate {
  func applicationDidFinishLaunching(_ note: Notification) {
    NSApp.setActivationPolicy(.regular)
    NSApp.appearance = NSAppearance(named: .aqua)
    DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) {
      guard let w = NSApp.windows.first(where: { $0.title == "Faro" }),
        let frame = w.screen?.visibleFrame
      else { return }
      w.setFrameTopLeftPoint(NSPoint(x: frame.minX + 32, y: frame.maxY - 54))
      w.makeKeyAndOrderFront(nil)
    }
  }
  func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { true }
}
struct Board: NSViewRepresentable {
  func makeNSView(context: Context) -> NSView {
    TaskList(frame: NSRect(x: 0, y: 0, width: 534, height: 312))
  }
  func updateNSView(_ nsView: NSView, context: Context) {}
}
@MainActor final class TaskList: NSView {
  let entry = NSTextField()
  let addButton = NSButton(title: "Añadir", target: nil, action: nil)
  let count = NSTextField(labelWithString: "2 tareas")
  var added = false
  override init(frame: NSRect) {
    super.init(frame: frame)
    wantsLayer = true
    layer?.backgroundColor = NSColor.white.cgColor
    func label(_ text: String, _ rect: NSRect, _ size: CGFloat, _ weight: NSFont.Weight) {
      let item = NSTextField(labelWithString: text)
      item.font = .systemFont(ofSize: size, weight: weight)
      item.frame = rect
      addSubview(item)
    }
    label("Proyecto Atlas", NSRect(x: 26, y: 248, width: 342, height: 36), 26, .bold)
    count.frame = NSRect(x: 370, y: 251, width: 134, height: 22)
    count.alignment = .right
    count.textColor = .secondaryLabelColor
    count.font = .systemFont(ofSize: 14, weight: .medium)
    addSubview(count)
    entry.frame = NSRect(x: 26, y: 187, width: 362, height: 36)
    entry.bezelStyle = .roundedBezel
    entry.controlSize = .large
    entry.font = .systemFont(ofSize: 16)
    entry.placeholderString = "Nueva tarea"
    entry.setAccessibilityLabel("Nueva tarea")
    addSubview(entry)
    addButton.frame = NSRect(x: 393, y: 182, width: 120, height: 46)
    addButton.controlSize = .large
    addButton.bezelStyle = .rounded
    addButton.target = self
    addButton.action = #selector(addTask)
    addButton.contentTintColor = .controlAccentColor
    addSubview(addButton)
    row("Preparar la presentación", at: 129)
    row("Confirmar la reunión", at: 84)
  }
  func row(_ title: String, at y: CGFloat, new: Bool = false) {
    let sep = NSBox(frame: NSRect(x: 28, y: y - 10, width: 478, height: 1))
    sep.boxType = .separator
    addSubview(sep)
    let circle = NSImageView(frame: NSRect(x: 29, y: y + 1, width: 21, height: 21))
    circle.image = NSImage(systemSymbolName: "circle", accessibilityDescription: nil)
    circle.imageScaling = .scaleProportionallyUpOrDown
    circle.contentTintColor = new ? .systemOrange : .tertiaryLabelColor
    addSubview(circle)
    let label = NSTextField(labelWithString: title)
    label.frame = NSRect(x: 61, y: y, width: 438, height: 24)
    label.font = .systemFont(ofSize: 17, weight: new ? .semibold : .regular)
    addSubview(label)
  }
  required init?(coder: NSCoder) { nil }
  @objc func addTask(_ sender: NSButton) {
    guard !added, !entry.stringValue.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else {
      return
    }
    added = true
    row(entry.stringValue, at: 39, new: true)
    entry.stringValue = ""
    count.stringValue = "3 tareas"
    addButton.isEnabled = false
  }
}
