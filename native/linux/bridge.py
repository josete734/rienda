"""AT-SPI adapter for a logged-in Linux desktop. No synthesized input."""
import ctypes as C
import json
import os
import secrets
import subprocess
import sys
import time

P, I = C.c_void_p, C.c_int


class Ref:
    def __init__(self, value):
        self.ptr = value

    def __bool__(self):
        return bool(self.ptr)

    def __del__(self):
        if self.ptr:
            unref(self.ptr)


def api(lib, name, result, *args):
    function = getattr(lib, name)
    function.argtypes, function.restype = args, result
    return function


def string(ptr, limit=500):
    if not ptr:
        return ""
    try:
        return C.string_at(ptr).decode("utf-8", "replace")[:limit]
    finally:
        free(ptr)


class StateSet(Ref):
    """Keep one AT-SPI state snapshot per node, never across requests."""
    def __init__(self, node):
        super().__init__(get_states(node))

    def has(self, *ids):
        return bool(self) and all(contains(self.ptr, value) for value in ids)


def children(node, limit, count=None):
    if count is None:
        count = child_count(node, None)
    for index in range(min(limit, count)):
        child = Ref(child_at(node, index, None))
        if child:
            yield index, child


def attr(node):
    return string(name(node, None), 160)


def refreshed():
    # Process queued AX events before validating any retained object.
    for _ in range(128):
        if not iteration(None, False):
            break


def locked():
    # Use logind when available. It is not present in every graphical session.
    if not os.path.exists("/usr/bin/loginctl"):
        return False
    try:
        report = subprocess.run(
            ["/usr/bin/loginctl", "show-session", os.environ.get("XDG_SESSION_ID") or "self",
             "-p", "LockedHint", "-p", "Active"],
            text=True, capture_output=True, timeout=1, check=False,
        ).stdout
        return "LockedHint=yes" in report or "Active=no" in report
    except (OSError, subprocess.SubprocessError):
        return True


def list_windows():
    global windows
    previous = {(ref.ptr, pid, title): token for token, (ref, pid, title) in windows.items()}
    roots, found = {}, []
    controls.clear()
    desktop = Ref(get_desktop(0))
    if not desktop:
        return {"error": "no_desktop"}
    for _, app in children(desktop.ptr, 100):
        if time.monotonic() > until:
            break
        label = attr(app.ptr)
        if not label:
            continue
        for _, item in children(app.ptr, 32):
            if time.monotonic() > until:
                break
            if role(item.ptr, None) not in (23, 69) or not StateSet(item.ptr).has(25):
                continue
            title = attr(item.ptr)
            pid = process_id(item.ptr, None)
            if not title or not pid:
                continue
            token = previous.get((item.ptr, pid, title)) or secrets.token_hex(16)
            roots[token] = (item, pid, title)
            found.append({"id": token, "app": label, "title": title})
            if len(found) >= 80:
                break
        if len(found) >= 80:
            break
    windows = roots
    return {"windows": found}


def action(node):
    iface = Ref(get_action(node))
    if iface:
        for index in range(min(10, action_count(iface.ptr, None))):
            verb = string(action_name(iface.ptr, index, None)).lower()
            if verb in ("press", "activate", "click", "toggle", "select"):
                return iface, index
    return None


def scrollbar(node, states):
    if not states.has(8, 24, 25, 29):  # enabled, sensitive, showing, vertical
        return None
    iface = Ref(get_value(node))
    if not iface:
        return None
    low, high = min_val(iface.ptr, None), max_val(iface.ptr, None)
    if not low < high:
        return None
    return iface, low, high


def inspect(root, token):
    controls.clear()
    result = []
    visited = set()
    limited = False
    truncated = False

    def walk(item, path):
        nonlocal limited, truncated
        if limited or time.monotonic() > until or len(visited) >= 600 or len(result) >= 200:
            limited = True
            return
        if len(path) > 24:
            truncated = True
            return
        if item.ptr in visited:
            return
        visited.add(item.ptr)
        code = role(item.ptr, None)
        if code <= 0 or code in (40, 60) or path and code in (16, 23, 69):
            return
        label = attr(item.ptr)
        lower = label.lower()
        if any(part in lower for part in ("password", "passcode", "contraseña", "one-time code")):
            return
        if path and (states := StateSet(item.ptr)).has(25):
            enabled = states.has(8, 24)
            clickable = enabled and code in (7, 43, 44, 62) and bool(action(item.ptr))
            writable = enabled and code in (61, 79) and states.has(7) and bool(Ref(get_edit(item.ptr)))
            scroll = enabled and code == 48 and bool(scrollbar(item.ptr, states))
            value = ""
            if code in (61, 79, 94):
                desc = Ref(get_text_iface(item.ptr))
                if desc:
                    count = min(500, text_count(desc.ptr, None))
                    if count > 0:
                        value = string(get_text(desc.ptr, 0, count, None))
            if clickable or writable or scroll or label or value:
                role_label = string(role_name(item.ptr, None), 48)
                cid = str(len(result) + 1)
                if clickable or writable or scroll:
                    controls[cid] = (token, path, item, code, label)
                result.append({"ref": cid, "name": label, "role": role_label,
                               "value": value, "press": clickable, "edit": writable, "scroll": scroll})
        count = child_count(item.ptr, None)
        if count > 150:
            truncated = True
        for i, sub in children(item.ptr, 150, count):
            walk(sub, path + (i,))
            if limited:
                return
    walk(root, ())
    return {"controls": result, "truncated": limited or truncated}


def request(q):
    global until
    if q["op"] == "check_lock":
        return {"error": "locked"} if locked() else {}
    if not ready:
        return {"error": "no_desktop"}
    refreshed()
    until = time.monotonic() + 5.0
    if locked():
        return {"error": "locked"}
    if q["op"] == "windows":
        return list_windows()
    token = q.get("window")
    if token not in windows:
        return {"error": "closed"}
    root, pid, title = windows[token]
    clear_cache(root.ptr)
    if (not StateSet(root.ptr).has(25) or process_id(root.ptr, None) != pid or
            attr(root.ptr) != title or role(root.ptr, None) not in (23, 69)):
        return {"error": "closed"}
    if q["op"] == "read":
        return inspect(root, token)
    saved = controls.get(q.get("ref"))
    controls.clear()
    if not saved or token != saved[0]:
        return {"error": "stale"}
    _, path, original, code, label = saved
    current = root
    for index in path:
        current = Ref(child_at(current.ptr, index, None))
        if not current or role(current.ptr, None) in (16, 23, 40, 60, 69):
            return {"error": "stale"}
    node = current.ptr
    if node != original.ptr or role(node, None) != code or attr(node) != label:
        return {"error": "stale"}
    states = StateSet(node)
    if not states.has(8, 24, 25) or time.monotonic() > until:
        return {"error": "stale"}
    if q["op"] == "press" and code in (7, 43, 44, 62):
        handler = action(node)
        ok = handler and activate(handler[0].ptr, handler[1], None)
    elif q["op"] == "scroll" and code == 48 and q.get("value") in ("up", "down"):
        bar = scrollbar(node, states)
        if not bar:
            return {"error": "unsupported"}
        iface, low, high = bar
        current = current_val(iface.ptr, None)
        step = max(min_step(iface.ptr, None), (high - low) / 10)
        value = current + (step if q["value"] == "down" else -step)
        ok = set_val(iface.ptr, min(high, max(low, value)), None)
    elif q["op"] == "fill" and code in (61, 79) and states.has(7):
        iface = Ref(get_edit(node))
        ok = iface and set_text(iface.ptr, q.get("value", "").encode(), None)
    else:
        return {"error": "unsupported"}
    return {} if ok else {"error": "action_failed"}


windows, controls = {}, {}
ready = False
try:
    lib = C.CDLL("libatspi.so.0")
    unref = api(lib, "g_object_unref", None, P)
    free = api(lib, "g_free", None, P)
    iteration = api(lib, "g_main_context_iteration", I, P, I)
    get_desktop = api(lib, "atspi_get_desktop", P, I)
    name = api(lib, "atspi_accessible_get_name", P, P, P)
    process_id = api(lib, "atspi_accessible_get_process_id", C.c_uint, P, P)
    role = api(lib, "atspi_accessible_get_role", I, P, P)
    role_name = api(lib, "atspi_accessible_get_role_name", P, P, P)
    child_count = api(lib, "atspi_accessible_get_child_count", I, P, P)
    child_at = api(lib, "atspi_accessible_get_child_at_index", P, P, I, P)
    get_states = api(lib, "atspi_accessible_get_state_set", P, P)
    contains = api(lib, "atspi_state_set_contains", I, P, I)
    get_action = api(lib, "atspi_accessible_get_action_iface", P, P)
    action_name = api(lib, "atspi_action_get_action_name", P, P, I, P)
    action_count = api(lib, "atspi_action_get_n_actions", I, P, P)
    activate = api(lib, "atspi_action_do_action", I, P, I, P)
    get_value = api(lib, "atspi_accessible_get_value_iface", P, P)
    min_val = api(lib, "atspi_value_get_minimum_value", C.c_double, P, P)
    max_val = api(lib, "atspi_value_get_maximum_value", C.c_double, P, P)
    min_step = api(lib, "atspi_value_get_minimum_increment", C.c_double, P, P)
    current_val = api(lib, "atspi_value_get_current_value", C.c_double, P, P)
    set_val = api(lib, "atspi_value_set_current_value", I, P, C.c_double, P)
    get_edit = api(lib, "atspi_accessible_get_editable_text_iface", P, P)
    set_text = api(lib, "atspi_editable_text_set_text_contents", I, P, C.c_char_p, P)
    get_text_iface = api(lib, "atspi_accessible_get_text_iface", P, P)
    text_count = api(lib, "atspi_text_get_character_count", I, P, P)
    get_text = api(lib, "atspi_text_get_text", P, P, I, I, P)
    clear_cache = api(lib, "atspi_accessible_clear_cache", None, P)
    api(lib, "atspi_set_timeout", None, I, I)(400, 800)
    ready = api(lib, "atspi_init", I)() == 0
except (OSError, AttributeError):
    pass

for line in sys.stdin:
    message = json.loads(line)
    try:
        reply = request(message)
    except Exception:
        reply = {"error": "bridge_error"}
    reply["id"] = message["id"]
    print(json.dumps(reply, ensure_ascii=False), flush=True)
