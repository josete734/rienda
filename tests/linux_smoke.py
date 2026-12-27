"""Run in a disposable D-Bus/Xvfb session. Only the GTK fixture is targeted."""
import ctypes as C
import json
import os
import selectors
import subprocess
import sys
import time

TITLE = "Paper Boat Test"
P = C.c_void_p
I = C.c_int
S = C.c_char_p


def fixture():
    gtk = C.CDLL("libgtk-3.so.0")

    def api(name, result, *args):
        method = getattr(gtk, name)
        method.argtypes, method.restype = args, result
        return method

    api("g_set_prgname", None, S)(b"paper-boat")
    api("g_set_application_name", None, S)(b"Paper Boat")
    api("gtk_init", None, P, P)(None, None)
    root = api("gtk_window_new", P, I)(0)
    api("gtk_window_set_title", None, P, S)(root, TITLE.encode())
    box = api("gtk_box_new", P, I, I)(1, 8)
    button = api("gtk_check_button_new_with_label", P, S)(b"Light")
    entry = api("gtk_entry_new", P)
    note = entry()
    secret = entry()
    set_text = api("gtk_entry_set_text", None, P, S)
    set_text(note, b"Draft")
    api("gtk_entry_set_visibility", None, P, I)(secret, 0)
    set_text(secret, b"hidden-test-value")
    add = api("gtk_container_add", None, P, P)
    add(root, box)
    for widget in (button, note, secret):
        add(box, widget)
    api("gtk_widget_show_all", None, P)(root)
    get_text = api("gtk_entry_get_text", S, P)
    get_active = api("gtk_toggle_button_get_active", I, P)
    events = api("gtk_main_iteration_do", I, I)
    mapped = api("gtk_widget_get_mapped", I, P)
    announced = False
    until = time.monotonic() + 40
    while time.monotonic() < until:
        events(False)
        if not announced and mapped(root) and mapped(note) and mapped(button):
            print("ready", flush=True)
            announced = True
        if get_active(button) and get_text(note) == b"Ready":
            return
        time.sleep(0.005)
    raise RuntimeError("GTK did not receive both actions")


def start_fixture(env=None):
    """Wait for GTK to map the actual controls before the first AT-SPI query."""
    child = subprocess.Popen(
        [sys.executable, __file__, "window"], env=env, stdout=subprocess.PIPE,
    )
    with selectors.DefaultSelector() as selector:
        selector.register(child.stdout, selectors.EVENT_READ)
        if selector.select(timeout=15) and child.stdout.readline() == b"ready\n":
            return child
    child.kill()
    child.wait()
    raise RuntimeError("GTK did not map the test window")


def verify():
    child = start_fixture()
    bridge = subprocess.Popen(
        [sys.executable, "-I", "-S", "-u", "native/linux/bridge.py"],
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
    )

    def request(op, **params):
        print(json.dumps({"id": "test", "op": op, **params}), file=bridge.stdin, flush=True)
        result = json.loads(bridge.stdout.readline())
        assert "hidden-test-value" not in str(result), "Protected text exposed"
        return result

    try:
        target = None
        for _ in range(24):
            time.sleep(0.3)
            reply = request("windows")
            target = next((w["id"] for w in reply.get("windows", []) if w["title"] == TITLE), None)
            if target:
                break
        assert target, ("No GTK window", reply.get("error"))
        items = request("read", window=target)["controls"]
        button = next((c for c in items if c["name"] == "Light" and c["press"]), None)
        assert button, ("No accessible button", items)
        assert "error" not in request("press", window=target, ref=button["ref"])
        assert "error" in request("press", window=target, ref=button["ref"])
        time.sleep(0.2)
        items = request("read", window=target)["controls"]
        entry = next((c for c in items if c["edit"] and c["value"] == "Draft"), None)
        assert entry, ("No editable field", items)
        assert "error" not in request("fill", window=target, ref=entry["ref"], value="Ready")
        assert child.wait(timeout=5) == 0
        print("AT-SPI: window, read, press, edit, secure field and reference invalidation passed.")
    finally:
        for actor in (child, bridge):
            if actor.poll() is None:
                actor.terminate()
            actor.wait()


if __name__ == "__main__":
    if len(sys.argv) > 1:
        fixture()
    else:
        if not os.environ.get("DBUS_SESSION_BUS_ADDRESS") or not os.environ.get("DISPLAY"):
            raise SystemExit("Use dbus-run-session -- xvfb-run -a python3 tests/linux_smoke.py")
        verify()
