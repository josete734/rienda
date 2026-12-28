<p align="center">
  <img src="assets/rienda.png" width="92" alt="">
</p>

<h1 align="center">Rienda</h1>
<p align="center"><strong>Let your agent see the screen. Choose what it can do.</strong></p>
<p align="center">
  <a href="https://github.com/josete734/rienda/releases/latest">Download</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="docs/clients.md">Connect an agent</a> ·
  <a href="SECURITY.md">Security</a> ·
  <a href="CONTRIBUTING.md">Build from source</a>
</p>

<p align="center">
  <a href="https://github.com/josete734/rienda/actions/workflows/checks.yml"><img alt="Desktop checks" src="https://github.com/josete734/rienda/actions/workflows/checks.yml/badge.svg"></a>
  <a href="https://github.com/josete734/rienda/releases/latest"><img alt="GitHub release" src="https://img.shields.io/github/v/release/josete734/rienda?color=cb481d"></a>
  <a href="LICENSE"><img alt="MIT" src="https://img.shields.io/badge/license-MIT-285846"></a>
</p>

![Previewing a screenshot before sharing it with T3 Code](docs/vision.png)

**Rienda connects your desktop to an [MCP](https://modelcontextprotocol.io/) agent.** Show it a chart, ask it to find a setting or let it correct a field. You choose the source, the time limit and whether it can act.

The panel runs on macOS, Windows and Linux. Connect T3 Code, Codex, Claude Code or another client over HTTP or stdio. No Rienda account or extension required. Your AI client may send shared content to its provider.

## Try a task

| Ask your agent | Your decision | What it gets |
| --- | --- | --- |
| “Which day saw the largest increase?” | Share a still image of a chart. | The same image and any crops it requests. |
| “Compare the layout before and after I resize it.” | Allow live screenshots of a window or display. | One image per request during the session. |
| “Find the export option.” | Pick a window and grant read-only access. | Accessible controls and their values. |
| “Turn on the light and check the result.” | Allow control of the practice window. | It can find the switch, press it and verify the change. |

### What the model sees

Two actual `screenshot` calls returned these images using sample data. The first shows the whole week. The second isolates the jump from **14 to 32 km** between Friday and Saturday.

| Shared image · 1080 × 520 | Crop · 412 × 352 |
| --- | --- |
| ![Seven days of cycling distances](docs/chart.jpg) | ![Friday through Sunday](docs/crop.jpg) |

Open **Examples** for six tasks you can copy. [See the MCP flow and arguments for all ten tools](docs/clients.md#tool-sequence).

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

| Choose a window | Follow the session |
| --- | --- |
| ![Notes selected in read-only mode](docs/review.png) | ![Recent activity, screenshot count and Stop button](docs/sharing.png) |

<details>
<summary>See the home screen and six examples</summary>

![Home screen](docs/home.png)
![Example tasks to copy](docs/examples.png)

</details>

**Approve images on the computer.** Paste or choose a picture, or pick a source to preview. The default shares one image. Choose **Live screenshots** to allow new captures until the session ends. A full display may reveal notifications, passwords and other windows. Close private content first.

Visual mode only returns images. Actions require a separate window control grant. On macOS and Windows you can also allow screenshots of that specific window with a checkbox. A paired phone can stop visual sessions and decline requests.

The MCP endpoint is `http://127.0.0.1:47822/mcp`. Each agent has its own revocable key, restricted to either the local or private-network endpoint. That key permits asking for access. Only you can select a target. Rienda supports one request at a time.

- **Read only** prevents pressing buttons, scrolling or editing text. You can reduce a control request to read-only.
- **Limit access** to 2, 5, 10 or 15 minutes. Two minutes without a successful window operation ends the session earlier.
- **Stop** ends the current grant. **Pause** also blocks new requests. A completed or already dispatched action cannot be undone by Rienda.
- **Locking the computer** on macOS or Windows ends access and refuses new requests. Unlocking accepts them again, unless you had paused Rienda yourself.
- **Unanswered requests** expire after two minutes. The panel shows who was asking, and Activity keeps a record, so you can have the agent try again. On macOS, a waiting request keeps the panel above other windows.
- **Remote access** is optional and off at launch. An existing Tailscale network can carry MCP over HTTPS and let a paired phone review requests. The admin panel stays local.
- **Activity** shows recent operations without the contents of fields or window titles. It lives in memory.

## Compatibility and limits

Rienda reads the accessibility tree. Visual mode also works with apps that lack accessible text. Control still requires accessible elements. There is no global mouse or keyboard input, file API or shell tool. Games, canvas-only apps and some custom controls may return very little. Rienda limits which controls an agent can target. Actions can still have effects beyond the shared window. A single button can send, purchase or delete. Read the [security model](SECURITY.md) before granting control.

- **macOS** uses Accessibility. Grant access yourself in System Settings if you want to share real windows. Native screenshots require Screen Recording permission. Sharing an existing image does not.
- **Windows** uses UI Automation and .NET Framework 4.8 as a regular user. Elevated and protected windows may be unavailable.
- **Linux** uses AT-SPI 2 with the system Python 3.9+, `libatspi.so.0` and `xdg-open`. Support depends on the desktop, accessibility bus and app toolkit. For screenshots, use the browser’s display picker or paste an image.

The app and its documentation are available in English and [Spanish](README.es.md). The MCP client or model you choose may send shared information to its own provider. Check its policies and use a separate desktop profile for experiments.

[Client setup and protocol](docs/clients.md) · [Contributing and tests](CONTRIBUTING.md) · [MIT license](LICENSE) · [Related projects and design choices](docs/related-projects.md)
