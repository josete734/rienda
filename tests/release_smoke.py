"""Exercise a desktop package on an empty hosted runner. Never use personal data."""
import json
import os
from pathlib import Path
import platform
import re
import socket
import subprocess
import sys
import tempfile
import time
from urllib import error, request

PANEL = "http://127.0.0.1:47821"
MCP = "http://127.0.0.1:47822/mcp"
HTTP = request.build_opener(request.ProxyHandler({}))


def post(url, token, body, expected=200):
    req = request.Request(url, data=json.dumps(body).encode(), headers={
        "Authorization": "Bearer " + token,
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
    })
    try:
        with HTTP.open(req, timeout=12) as res:
            assert res.status == expected
            return json.load(res)
    except error.HTTPError as failure:
        if failure.code != expected:
            raise AssertionError(f"Unexpected HTTP status {failure.code} on {url}") from None
        return None


def exercise(link, fixture):
    pattern = re.escape(PANEL) + r"/#open/([a-zA-Z0-9_-]+)"
    match = re.fullmatch(pattern, link)
    assert match, "Invalid local launch URL"
    key = post(PANEL + "/api/bootstrap", match[1], {})["token"]
    post(PANEL + "/api/bootstrap", match[1], {}, 401)
    post(MCP, key, {}, 401)

    def panel(action, **data):
        return post(PANEL + "/api/" + action, key, data)

    initial = panel("status")
    assert not initial["session"] and not initial["remote"] and not initial["agents"]
    agent = panel("add", name="Release fixture")
    token = agent["token"]
    post(PANEL + "/api/status", token, {}, 401)

    def rpc(method, **params):
        msg = {"jsonrpc": "2.0", "id": 1, "method": method, "params": params}
        reply = post(MCP, token, msg)
        assert "result" in reply, "MCP request rejected"
        return reply["result"]

    assert rpc("initialize", protocolVersion="2025-11-25",
               clientInfo={"name": "release-test", "version": "1"}, capabilities={})["serverInfo"]["name"] == "rienda"
    names = [entry["name"] for entry in rpc("tools/list")["tools"]]
    assert len(names) == len(set(names)) and set(names) == {
        "request_access", "access_status", "read_window", "find_controls", "wait_for_change",
        "set_text", "press", "scroll", "screenshot", "end_access",
    }

    def tool(name, **args):
        reply = rpc("tools/call", name=name, arguments=args)
        assert not reply["isError"], f"{name} rejected"
        out = reply["structuredContent"]
        assert "hidden-test-value" not in json.dumps(out), "Password field exposed"
        return out

    # An agent takes over from the owner's own simulation.
    panel("practice")
    assert panel("status")["session"]["practice"]
    request_id = tool("request_access", task="Turn on the light", mode="control", screenshots=not fixture)["request_id"]
    scope = {"request_id": request_id}
    assert tool("access_status", **scope)["state"] == "waiting_for_owner"
    session = panel("status")["session"]
    assert not session["practice"] and session["agent"] == "Release fixture"
    ticket = session["ticket"]
    assert request_id != ticket
    target = "rienda:practice"
    if fixture:
        # Only the standalone GTK fixture on this private Xvfb display is eligible.
        target = None
        for _ in range(40):
            assert fixture.poll() is None, "GTK test process exited unexpectedly"
            offered = panel("windows", ticket=ticket)["windows"]
            target = next((w["id"] for w in offered if w["title"] == "Paper Boat Test"), None)
            if target:
                break
            time.sleep(0.3)
        assert target, "Missing private GTK fixture"
    panel("decide", ticket=ticket, window=target, mode="control", screenshots=not fixture)
    granted = tool("access_status", **scope)
    assert granted["state"] == "ready"
    assert fixture or granted["app"] == "Rienda practice"
    if not fixture:
        shot = rpc("tools/call", name="screenshot", arguments=scope)
        assert not shot["isError"] and shot["content"][1]["mimeType"] == "image/jpeg"
        assert shot["content"][1]["data"].startswith("/9j/") and "image" not in shot["structuredContent"]
    match = tool("find_controls", **scope, query="Light")
    button = next(c for c in match["controls"] if c.get("name") == "Light" and c.get("press"))
    tool("press", **scope, ref=button["ref"])
    assert rpc("tools/call", name="press", arguments={**scope, "ref": button["ref"]})["isError"]
    if fixture:
        controls = tool("read_window", **scope)["controls"]
    else:
        change = tool("wait_for_change", **scope, revision=match["revision"])
        assert change["changed"]
        controls = change["controls"]
    entry = next(c for c in controls if c.get("edit") and (not fixture or c.get("value") == "Draft"))
    tool("set_text", **scope, ref=entry["ref"], text="Ready")
    if fixture:
        assert fixture.wait(timeout=6) == 0, "Actions did not reach GTK"
    else:
        values = {c["name"]: c["value"] for c in tool("read_window", **scope)["controls"]}
        assert values["Note"] == "Ready" and values["Light"] == "on"
    assert tool("end_access", **scope)["state"] == "closed"
    denied = rpc("tools/call", name="screenshot", arguments=scope)
    assert denied["isError"] and denied["structuredContent"]["error"] == "closed"
    assert all(part["type"] != "image" for part in denied["content"])
    panel("revoke", id=agent["id"])
    post(MCP, token, {}, 401)
    panel("quit")
    print("Release MCP: tool catalog, approval, isolation, reference invalidation and revocation passed.")
    if fixture:
        print("Native GTK window received both operations through the downloaded Linux package.")


def refuse_busy_port(core, env):
    """The host needs a distinct exit code and the owner's language to explain a taken port."""
    with socket.create_server(("127.0.0.1", 47822)):
        host = subprocess.run([str(core), "--desktop"], env=env, stdin=subprocess.DEVNULL,
                              capture_output=True, text=True, timeout=12)
    assert host.returncode == 3, host.returncode
    assert json.loads(host.stdout)["language"] == "auto"


def run(directory):
    root = Path(directory)
    env = dict(os.environ, XDG_CONFIG_HOME=str(root), APPDATA=str(root), HOME=str(root))
    native = sys.platform == "linux"
    core = Path(sys.argv[1]).resolve(strict=True)
    if tag := os.environ.get("RIENDA_RELEASE_TAG"):
        version = subprocess.check_output([core, "--version"], env=env, text=True, timeout=10).strip()
        assert version == "Rienda " + tag.removeprefix("v"), (tag, version)
        print("Downloaded executable matches", tag)
    fixture = None
    if native:
        assert os.environ.get("DBUS_SESSION_BUS_ADDRESS") and os.environ.get("DISPLAY")
        # This temporary launcher keeps the one-time URL inside the fixture.
        launcher = root / "xdg-open"
        launcher.write_text('#!/bin/sh\numask 077\nprintf "%s" "$1" > "$HOME/launch"\n')
        launcher.chmod(0o700)
        env["PATH"] = str(root) + os.pathsep + env["PATH"]
    refuse_busy_port(core, env)
    args = [str(core)] if native else [str(core), "--desktop"]
    host = subprocess.Popen(args, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    try:
        if native:
            from linux_smoke import start_fixture
            fixture = start_fixture(env)
            for _ in range(100):
                if (root / "launch").is_file() and (root / "launch").stat().st_size:
                    break
                assert host.poll() is None, "Package quit during startup"
                time.sleep(0.1)
            link = (root / "launch").read_text()
        else:
            opened = json.loads(host.stdout.readline())
            assert opened["op"] == "open"
            link = opened["url"]
        exercise(link, fixture)
        assert host.wait(timeout=8) == 0
    finally:
        for actor in (fixture, host):
            if actor is not None and actor.poll() is None:
                actor.kill()
                actor.wait()


if __name__ == "__main__":
    if os.environ.get("GITHUB_ACTIONS") != "true" or os.environ.get("RIENDA_RUNNER_ENVIRONMENT") != "github-hosted":
        raise SystemExit("Use the disposable release test runner.")
    print("Native platform", platform.system(), platform.machine())
    with tempfile.TemporaryDirectory() as work:
        run(work)
