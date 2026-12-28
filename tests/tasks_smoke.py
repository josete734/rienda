"""Test the signed or ad hoc Tasks helper using only a temporary account directory."""
import base64
import fcntl
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import time


def exercise(binary, folder):
    env = {"HOME": folder, "PATH": "/usr/bin:/bin:/usr/sbin:/sbin",
           "TMPDIR": folder, "LANG": "en_US.UTF-8"}

    def run(*args, text="", denied=False):
        result = subprocess.run([binary, *args], input=text.encode(), capture_output=True,
                                env=env, cwd=folder, timeout=15)
        assert bool(result.returncode) == denied, (args[0], result.returncode)
        return result.stdout

    def request(*args, **kwargs):
        return json.loads(run(*args, **kwargs))

    def rpc(method, **params):
        # A fresh stdio connection for each request simulates reconnecting over SSH.
        protocol = "2025-11-25"
        messages = [
            {"id": 1, "method": "initialize", "params": {
                "protocolVersion": protocol, "capabilities": {},
                "clientInfo": {"name": "release-test", "version": "1"}}},
            {"method": "notifications/initialized"},
            {"id": 2, "method": method, "params": params},
        ]
        data = "".join(json.dumps({"jsonrpc": "2.0", **msg}) + "\n" for msg in messages)
        hello, reply = map(json.loads, run("--stdio", text=data).splitlines())
        assert hello["id"] == 1 and hello["result"]["protocolVersion"] == protocol
        assert hello["result"]["serverInfo"] == {"name": "rienda-tasks", "version": version}
        assert reply["id"] == 2 and reply["jsonrpc"] == "2.0"
        return reply["result"]

    def tool(name, *, denied=False, **args):
        reply = rpc("tools/call", name=name, arguments=args)
        assert reply["isError"] is denied, name
        assert json.loads(reply["content"][0]["text"]) == reply["structuredContent"]
        return reply["structuredContent"]

    def wait(job):
        deadline = time.monotonic() + 90
        while time.monotonic() < deadline:
            response = tool("job_status", id=job["id"])
            if response["state"] == "done":
                return
            assert response["state"] in ("queued", "running"), response
            time.sleep(0.25)
        raise TimeoutError(job["task"])

    version = run("--version").decode().split()[-1]
    core = binary.parent.parent / "MacOS/rienda-core"
    assert subprocess.check_output([core, "--version"], env=env).decode().strip() == "Rienda " + version
    catalog = tool("list_tasks")
    assert catalog == request("list") and catalog["tasks"] == ["checks", "report"]
    tools = rpc("tools/list")["tools"]
    assert {t["name"] for t in tools} == {"list_tasks", "start_task", "list_jobs",
                                           "job_status", "cancel_job", "job_preview"}
    assert request("pause")["paused"]
    run("run", "checks", denied=True)
    assert tool("start_task", task="checks", denied=True)["error"] == "queue paused by owner"
    assert not request("resume")["paused"]
    assert tool("start_task", task="unapproved", denied=True)["error"] == "task not enabled"

    # Hold the temporary worker lease so cancellation cannot race a fast job.
    queue = Path(folder) / "Library/Application Support/Rienda Tasks"
    with (queue / "worker.lock").open("rb") as lease:
        fcntl.flock(lease, fcntl.LOCK_EX | fcntl.LOCK_NB)
        pending = tool("start_task", task="report", text="Cancel me")
        assert tool("cancel_job", id=pending["id"])["state"] == "cancelled"
        assert not (queue / pending["id"]).exists()
    assert request("status", pending["id"])["state"] == "cancelled"
    report = tool("start_task", task="report", text="Rienda\nSigned bundle · ñ & <literal>")
    checks = request("run", "checks")
    wait(report)
    wait(checks)
    assert run("pdf", report["id"]).startswith(b"%PDF-")
    png = run("preview", report["id"])
    assert png.startswith(b"\x89PNG\r\n\x1a\n")
    preview = rpc("tools/call", name="job_preview", arguments={"id": report["id"]})
    assert not preview["isError"]
    image = preview["content"][1]
    assert image["type"] == "image" and image["mimeType"] == "image/png"
    assert base64.b64decode(image["data"], validate=True) == png
    history = tool("list_jobs")
    assert history == request("jobs") and "literal" not in json.dumps(history)
    assert [j["state"] for j in history["jobs"]] == ["cancelled", "done", "done"]
    print("Rienda Tasks", version, "OK: six MCP tools, reconnect, pause, cancellation, PDF, PNG and core tests.")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as home:
        exercise(Path(sys.argv[1]).resolve(strict=True), home)
