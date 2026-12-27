<p align="center">
  <img src="assets/rienda.png" width="92" alt="">
</p>

<h1 align="center">Rienda</h1>
<p align="center"><strong>Give your AI agent one window, for one task.</strong></p>
<p align="center">
  <a href="https://github.com/josete734/rienda/releases/latest">Download</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="docs/clients.md">Connect an agent</a> ·
  <a href="SECURITY.md">Security</a> ·
  <a href="CONTRIBUTING.md">Build from source</a>
</p>

![Rienda showing that no window is shared, with a five-minute limit and a read-only switch](docs/home.png)

Rienda is a desktop app for macOS, Windows and Linux. It gives [MCP](https://modelcontextprotocol.io/) clients tools to read accessible text, press buttons and replace text in a window you choose. Each request shows the agent, task and permission before anything is shared.

The app runs locally. No Rienda account, telemetry, browser extension or model subscription is required. Bring your own MCP client. **This is an early beta. Start with the built-in practice window.**

## Get Rienda

| System | Download | Open |
| --- | --- | --- |
| macOS 14+ · Apple silicon and Intel | [Universal DMG](https://github.com/josete734/rienda/releases/latest/download/Rienda-macOS-universal.dmg) | Drag Rienda to Applications. Use the menu bar to reopen the panel. |
| Windows 10/11 · x64 | [Portable ZIP](https://github.com/josete734/rienda/releases/latest/download/Rienda-Windows-x64.zip) | Extract the whole folder and open `Rienda.exe`. Keep `Runtime` next to it. This beta is unsigned. |
| Debian / Ubuntu · x64 or ARM64 | [x64 DEB](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.deb) · [ARM64 DEB](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.deb) | Install the package and launch Rienda from the applications menu. |
| Other Linux desktops | [x64 archive](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.tar.gz) · [ARM64 archive](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.tar.gz) | Extract the archive and run `./rienda` inside the extracted folder in a graphical session. |

[SHA-256 checksums](https://github.com/josete734/rienda/releases/latest/download/SHA256SUMS.txt) · [All releases](https://github.com/josete734/rienda/releases)

On Windows and Linux the panel opens in your default browser. Closing the tab leaves the service running. Reopen it from the tray on Windows or launch Rienda again on Linux. Use **Settings → Quit Rienda** to close the service.

## First minute

1. Open Rienda and click **Try it**. Approve the simulated task and watch the light turn on. No agent takes part in this step. Select **End practice**.
2. Select **Connect agent**, choose your client and create a connection. Add the provided URL and credential to the client's MCP settings. The key is available only in this dialog.
3. Start a new agent session and give it this task.

   > Use Rienda to turn on the practice light. Ask for control, wait for me to choose the practice window, verify the light is on, then end access.

4. In Rienda choose **Use the practice window → Allow**. This works without listing or sharing your real windows.

For a real task, try reading a non-sensitive note. Use **Choose window**, pick the window and select **Read only**. Never share credentials, private messages, a terminal, an admin console or a payment flow.

## How it works

![Request from T3 Code to read a shopping list. The Notes window is selected with read-only access](docs/review.png)

The MCP endpoint is `http://127.0.0.1:47822/mcp`. Each agent has its own revocable key, restricted to either the local or private-network endpoint. That key permits asking for access. Only you can select a target. Rienda supports one request at a time.

- **Read only** prevents pressing buttons or editing text. You can reduce a control request to read-only.
- **Limit access** to 2, 5, 10 or 15 minutes. Two minutes without a successful window operation ends the session earlier.
- **Stop** ends the current grant. **Pause** also blocks new requests. A completed or already dispatched action cannot be undone by Rienda.
- **Locking the computer** on macOS or Windows ends access and refuses new requests. Unlocking accepts them again, unless you had paused Rienda yourself.
- **Unanswered requests** expire after two minutes. The panel shows who was asking, and Activity keeps a record, so you can have the agent try again. On macOS, a waiting request keeps the panel above other windows.
- **Remote access** is optional and off at launch. An existing Tailscale network can carry MCP over HTTPS and let a paired phone review requests. The admin panel stays local.
- **Activity** shows recent operations without the contents of fields or window titles. It lives in memory.

## Compatibility and limits

Rienda reads the accessibility tree. There is no screen recording, global mouse or keyboard control, file API or shell tool. Games, canvas-only apps and some custom controls may return very little. Rienda limits which controls an agent can target. Actions can still have effects beyond the shared window. A single button can send, purchase or delete. Read the [security model](SECURITY.md) before granting control.

- **macOS** uses Accessibility. Grant access yourself in System Settings if you want to share real windows. Screen Recording is unnecessary.
- **Windows** uses UI Automation and .NET Framework 4.8 as a regular user. Elevated and protected windows may be unavailable.
- **Linux** uses AT-SPI 2 with the system Python 3.9+, `libatspi.so.0` and `xdg-open`. Support depends on the desktop, accessibility bus and app toolkit. No X11 input injection is used.

The app and its documentation are available in English and [Spanish](README.es.md). The MCP client or model you choose may send shared information to its own provider. Check its policies and use a separate desktop profile for experiments.

[Client setup and protocol](docs/clients.md) · [Contributing and tests](CONTRIBUTING.md) · [MIT license](LICENSE) · [Related projects and design choices](docs/related-projects.md)
