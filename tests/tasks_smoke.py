"""Test the signed or ad hoc Tasks helper using only a temporary account directory."""
import json
import os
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

    def wait(job):
        deadline = time.monotonic() + 90
        while time.monotonic() < deadline:
            response = request("status", job["id"])
            if response["state"] == "done":
                return
            assert response["state"] in ("queued", "running"), response
            time.sleep(0.25)
        raise TimeoutError(job["task"])

    version = run("--version").decode().split()[-1]
    core = binary.parent.parent / "MacOS/rienda-core"
    assert subprocess.check_output([core, "--version"], env=env).decode().strip() == "Rienda " + version
    assert request("list")["tasks"] == ["checks", "report"]
    message = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/list"}) + "\n"
    tools = request("--stdio", text=message)["result"]["tools"]
    assert {t["name"] for t in tools} == {"list_tasks", "start_task", "list_jobs",
                                           "job_status", "cancel_job", "job_preview"}
    assert request("pause")["paused"]
    run("run", "checks", denied=True)
    assert not request("resume")["paused"]
    run("run", "unapproved", denied=True)
    # Every command exits before the next one starts, just as on separate SSH calls.
    report = request("run", "report", text="Rienda\nSigned bundle · ñ & <literal>")
    checks = request("run", "checks")
    wait(report)
    wait(checks)
    assert run("pdf", report["id"]).startswith(b"%PDF-")
    assert run("preview", report["id"]).startswith(b"\x89PNG\r\n\x1a\n")
    assert b"literal" not in run("jobs")
    assert len(request("jobs")["jobs"]) == 2
    print("Rienda Tasks", version, "OK: stdio, pause, separate clients, PDF, PNG and core tests.")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as home:
        exercise(Path(sys.argv[1]).resolve(strict=True), home)
