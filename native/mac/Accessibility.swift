import AppKit
import ApplicationServices
import Foundation

typealias Message = [String: Any]

// This object lives on one serial queue. Only the macOS app has Accessibility
// consent. Image-only grants use ScreenCaptureKit independently.
final class AccessibilityBridge {
    private let capture = CaptureBridge()
    private struct Window {
        let handle: AXUIElement
        let pid: pid_t
        let title: String
    }
    private struct Target {
        let element: AXUIElement
        let root: String
        let role: String
        let label: String
    }
    private var windows: [String: Window] = [:]
    private var controls: [String: Target] = [:]
    private var deadline: TimeInterval = 0

    private func attribute(_ element: AXUIElement, _ key: String) -> CFTypeRef? {
        var result: CFTypeRef?
        guard AXUIElementCopyAttributeValue(element, key as CFString, &result) == .success else { return nil }
        return result
    }

    private func string(_ item: AXUIElement, _ key: String, limit: Int = 160) -> String {
        let v = attribute(item, key)
        if let text = v as? String { return String(text.prefix(limit)) }
        if let number = v as? NSNumber { return number.stringValue }
        return ""
    }

    private func children(_ item: AXUIElement, key: String = kAXChildrenAttribute, max: Int = 150) -> [AXUIElement] {
        var list: CFArray?
        guard AXUIElementCopyAttributeValues(item, key as CFString, 0, max, &list) == .success else { return [] }
        return (list as? [AXUIElement]) ?? []
    }

    // Validate the same label we return. Each AX attribute lookup crosses a process boundary.
    private func safeLabel(_ item: AXUIElement, role: String) -> String? {
        if role == "AXSecureTextField" || role == kAXSheetRole || role == "AXDialog" { return nil }
        let field = role == kAXTextFieldRole || role == kAXTextAreaRole || role == "AXComboBox"
        if field && string(item, kAXSubroleAttribute) == "AXSecureTextField" { return nil }
        for key in [kAXTitleAttribute, kAXDescriptionAttribute, kAXPlaceholderValueAttribute] {
            let text = string(item, key)
            if text.isEmpty { continue }
            if field {
                let lower = text.lowercased()
                if ["password", "passcode", "contraseña", "one-time code"].contains(where: lower.contains) { return nil }
            }
            return text
        }
        return ""
    }

    private func actions(_ item: AXUIElement) -> [String] {
        var names: CFArray?
        guard AXUIElementCopyActionNames(item, &names) == .success else { return [] }
        return (names as? [String]) ?? []
    }

    private func canPress(_ item: AXUIElement, _ role: String) -> Bool {
        guard [kAXButtonRole, kAXCheckBoxRole, kAXRadioButtonRole].contains(role),
              attribute(item, kAXEnabledAttribute) as? Bool == true else { return false }
        let subrole = string(item, kAXSubroleAttribute)
        guard !["AXCloseButton", "AXZoomButton", "AXMinimizeButton", "AXFullScreenButton"].contains(subrole) else { return false }
        return actions(item).contains(kAXPressAction)
    }

    private func canScroll(_ item: AXUIElement, _ role: String) -> Bool {
        guard role == kAXScrollBarRole, string(item, kAXOrientationAttribute) == kAXVerticalOrientationValue,
              attribute(item, kAXEnabledAttribute) as? Bool == true else { return false }
        let names = actions(item)
        return names.contains(kAXIncrementAction) && names.contains(kAXDecrementAction)
    }

    private func canEdit(_ item: AXUIElement, _ role: String) -> Bool {
        guard [kAXTextFieldRole, kAXTextAreaRole].contains(role),
              attribute(item, kAXEnabledAttribute) as? Bool == true else { return false }
        var allowed = DarwinBoolean(false)
        return AXUIElementIsAttributeSettable(item, kAXValueAttribute as CFString, &allowed) == .success && allowed.boolValue
    }

    static func isLocked() -> Bool {
        guard let session = CGSessionCopyCurrentDictionary() as? [String: Any] else { return true }
        return session["CGSSessionScreenIsLocked"] as? Bool == true ||
               session[kCGSessionOnConsoleKey as String] as? Bool == false
    }

    private var timeUp: Bool { ProcessInfo.processInfo.systemUptime >= deadline }

    private func listWindows() -> Message {
        var offered: [String: Window] = [:]
        var result: [Message] = []
        let apps = DispatchQueue.main.sync {
            NSWorkspace.shared.runningApplications.compactMap { app -> (pid_t, String)? in
                guard app.activationPolicy == .regular, !app.isTerminated,
                      app.processIdentifier != ProcessInfo.processInfo.processIdentifier,
                      let name = app.localizedName else { return nil }
                return (app.processIdentifier, name)
            }
        }
        for (pid, name) in apps {
            if timeUp || result.count >= 80 { break }
            let app = AXUIElementCreateApplication(pid)
            AXUIElementSetMessagingTimeout(app, 0.35)
            for item in children(app, key: kAXWindowsAttribute, max: 32) {
                if timeUp || result.count >= 80 { break }
                guard string(item, kAXRoleAttribute) == kAXWindowRole,
                      string(item, kAXSubroleAttribute) == kAXStandardWindowSubrole,
                      attribute(item, kAXMinimizedAttribute) as? Bool != true else { continue }
                let title = string(item, kAXTitleAttribute)
                let id = windows.first { CFEqual($0.value.handle, item) && $0.value.title == title }?.key ?? UUID().uuidString
                offered[id] = Window(handle: item, pid: pid, title: title)
                result.append(["id": id, "app": name, "title": title.isEmpty ? name : title])
            }
        }
        windows = offered
        controls.removeAll()
        return ["windows": result]
    }

    private func belongs(_ item: AXUIElement, to root: Window) -> Bool {
        var pid: pid_t = -1
        guard AXUIElementGetPid(item, &pid) == .success, pid == root.pid else { return false }
        if CFEqual(item, root.handle) { return true }
        guard let parent = attribute(item, kAXWindowAttribute) else { return false }
        return CFEqual(parent, root.handle)
    }

    private func read(_ root: Window, id: String) -> Message {
        controls.removeAll()
        var items: [Message] = []
        var visited = 0
        var limited = false, truncated = false
        func walk(_ item: AXUIElement, depth: Int) {
            guard !limited else { return }
            if visited >= 600 || items.count >= 200 || timeUp { limited = true; return }
            if depth > 25 { truncated = true; return }
            visited += 1
            let role = string(item, kAXRoleAttribute)
            if role.isEmpty || (depth > 0 && role == kAXWindowRole) { return }
            if depth > 0 && !["AXGroup", "AXSplitGroup", "AXScrollArea", "AXLayoutArea"].contains(role) {
                guard let name = safeLabel(item, role: role) else { return }
                let value = string(item, kAXValueAttribute, limit: 500)
                let press = canPress(item, role)
                let edit = canEdit(item, role)
                let scroll = canScroll(item, role)
                if (press || edit || scroll || !name.isEmpty || !value.isEmpty) && belongs(item, to: root) {
                    let ref = String(items.count + 1)
                    if press || edit || scroll { controls[ref] = Target(element: item, root: id, role: role, label: name) }
                    items.append(["ref": ref, "role": role, "name": name, "value": value,
                                  "press": press, "edit": edit, "scroll": scroll])
                }
            }
            let descendants = children(item, max: 151)
            if descendants.count > 150 { truncated = true }
            for child in descendants.prefix(150) {
                if limited { break }
                walk(child, depth: depth + 1)
            }
        }
        walk(root.handle, depth: 0)
        return ["controls": items, "truncated": limited || truncated]
    }

    func handle(_ q: Message) -> Message {
        deadline = ProcessInfo.processInfo.systemUptime + 5.5
        guard let operation = q["op"] as? String else { return ["error": "unsupported"] }
        if operation == "permission" {
            DispatchQueue.main.async {
                let prompt = kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String
                _ = AXIsProcessTrustedWithOptions([prompt: true] as CFDictionary)
            }
            return [:]
        }
        guard !Self.isLocked() else { return ["error": "locked"] }
        if operation == "sources" { return capture.list() }
        if operation == "preview" { return capture.visual(q["window"] as? String ?? "") }
        guard AXIsProcessTrusted() else { return ["error": "permission"] }
        if operation == "windows" { return listWindows() }
        guard let id = q["window"] as? String, let root = windows[id],
              string(root.handle, kAXRoleAttribute) == kAXWindowRole,
              string(root.handle, kAXTitleAttribute) == root.title,
              attribute(root.handle, kAXMinimizedAttribute) as? Bool != true,
              belongs(root.handle, to: root) else { return ["error": "closed"] }
        if operation == "read" { return read(root, id: id) }

        if operation == "screenshot" {
            var position = CGPoint.zero
            var size = CGSize.zero
            guard let p = attribute(root.handle, kAXPositionAttribute), CFGetTypeID(p) == AXValueGetTypeID(),
                  let s = attribute(root.handle, kAXSizeAttribute), CFGetTypeID(s) == AXValueGetTypeID(),
                  AXValueGetValue(p as! AXValue, .cgPoint, &position),
                  AXValueGetValue(s as! AXValue, .cgSize, &size) else { return ["error": "capture_unavailable"] }
            let result = capture.window(id, pid: root.pid, title: root.title, frame: CGRect(origin: position, size: size))
            guard belongs(root.handle, to: root), string(root.handle, kAXTitleAttribute) == root.title,
                  !Self.isLocked() else { return ["error": "closed"] }
            return result
        }
        defer { controls.removeAll() }
        guard let ref = q["ref"] as? String, let target = controls[ref], target.root == id,
              belongs(target.element, to: root), string(target.element, kAXRoleAttribute) == target.role,
              safeLabel(target.element, role: target.role) == target.label,
              !timeUp, !Self.isLocked() else { return ["error": "stale"] }
        let result: AXError
        switch operation {
        case "scroll" where canScroll(target.element, target.role):
            let direction = q["value"] as? String
            guard direction == "up" || direction == "down" else { return ["error": "unsupported"] }
            let action = direction == "down" ? kAXIncrementAction : kAXDecrementAction
            result = AXUIElementPerformAction(target.element, action as CFString)
        case "press" where canPress(target.element, target.role):
            result = AXUIElementPerformAction(target.element, kAXPressAction as CFString)
        case "fill" where canEdit(target.element, target.role):
            let text = (q["value"] as? String) ?? ""
            result = AXUIElementSetAttributeValue(target.element, kAXValueAttribute as CFString, text as CFString)
        default: return ["error": "unsupported"]
        }
        return result == .success ? [:] : ["error": "action_failed"]
    }
}
