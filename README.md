<h1 align="center"><img src="assets/rienda.png" width="48" height="48" align="center" alt=""> Rienda</h1>

<p align="center">
  <strong>Let your AI agent do the clicking.</strong><br>
  Choose a window. Your agent can type, click, scroll and check the result over MCP.
</p>

<p align="center">
  <a href="#install"><strong>Download</strong></a> &nbsp;·&nbsp;
  <a href="docs/clients.md">Connect an agent</a> &nbsp;·&nbsp;
  <a href="#work-from-another-computer">Remote access</a> &nbsp;·&nbsp;
  <a href="docs/tasks.md">Mac tasks</a> &nbsp;·&nbsp;
  <a href="README.es.md"><strong>Español</strong></a>
</p>

![Rienda on macOS. An MCP client enters “Review the budget” in Faro, clicks Add and verifies that the list now has three tasks.](docs/rienda.gif)

<p align="center"><sub>Real MCP session on a Mac mini. Faro is a <a href="tests/Faro.swift">sample desktop app</a> with fictional data. <a href="docs/clients.md#run-the-demo">Run the demo</a></sub></p>

Rienda is an open-source [MCP](https://modelcontextprotocol.io/) server for **macOS, Windows and Linux**. Connect [Codex](docs/clients.md#codex), [Claude Code](docs/clients.md#claude-code), [T3 Code](docs/clients.md#t3-code) or another compatible client over HTTP or stdio. It runs on your computer without a Rienda account.

## Give it a job

- **Organize a project.** “Add ‘Review the budget’ if it’s missing. Check the list for duplicates.”
- **Edit a draft.** “Fix the typo in the title, leave the rest alone and read it back to me.”
- **Check a long list.** “Scroll through the visible tasks and tell me which ones are missing a due date.”

You choose the window and grant **Read only** or **Read and control**. During the task the agent works directly with the app’s accessible controls. It can check a change before moving on. **Stop** ends access at any time.

## Install

| System | Download | Open |
| --- | --- | --- |
| macOS 14+ · Apple silicon and Intel | [Universal DMG](https://github.com/josete734/rienda/releases/latest/download/Rienda-macOS-universal.dmg) | Developer ID signed and notarized by Apple. Drag Rienda to Applications and open it there. |
| Windows 10/11 · x64 | [Portable ZIP](https://github.com/josete734/rienda/releases/latest/download/Rienda-Windows-x64.zip) | Extract the whole folder and open `Rienda.exe`. Keep `Runtime` next to it. This beta is unsigned. |
| Debian / Ubuntu · x64 or ARM64 | [x64 DEB](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.deb) · [ARM64 DEB](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.deb) | Install the package and launch Rienda from the applications menu. |
| Other Linux desktops | [x64 archive](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.tar.gz) · [ARM64 archive](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.tar.gz) | Extract the archive and run `./rienda` inside the extracted folder in a graphical session. |

[SHA-256 checksums](https://github.com/josete734/rienda/releases/latest/download/SHA256SUMS.txt) · [All releases](https://github.com/josete734/rienda/releases)

On Windows and Linux the panel opens in your default browser. Closing the tab leaves the service running. Reopen it from the tray on Windows or launch Rienda again on Linux. Use **Settings → Quit Rienda** to close the service.

## Try it with your agent

1. Open **Connect agent**, choose your client and [configure MCP](docs/clients.md). Store the key in your client’s secret settings. Rienda shows it once.
2. Start a fresh session with your agent and paste this request.

   > Use Rienda to request control of the practice window. Write “Ready” in Note, read again, and click Light if it’s off. Check both values and end access.

3. Select **Use the practice window → Allow**. The note and light are built in. Your other windows stay private.

| You approve one window | Your agent does the work |
| --- | --- |
| ![Approve a practice task with read and control](docs/review.png) | ![The light is on and the note reads Ready. The panel shows Stop and recent actions.](docs/sharing.png) |

<details>
<summary>Explore Rienda’s home screen and six ready-to-copy tasks</summary>

![Connection, duration and read-only settings](docs/home.png)
![Tasks to copy into an agent](docs/examples.png)

</details>

## Work from another computer

Run Rienda where your apps are open. Connect an agent on your other computer over [private Tailscale HTTPS](docs/clients.md#another-computer-or-a-phone). Pair your phone to choose windows, approve requests or stop access from your desk or across the room.

- **Window duration** defaults to 5 minutes with a 2-minute idle timeout. Choose **∞ → Until stopped** before approval to remove both timers for future window grants. The agent can still end the task.
- **Phone pairing** lasts 8 hours by default. Choose **Until unpaired** before creating the QR code to keep the pairing. Closing the tab leaves it paired. Requests and unused QR codes expire after 2 minutes.
- **Locking the host** on macOS or Windows ends window access and open-ended pairing. Quitting Rienda clears both. On Linux, lock detection depends on the desktop. Stop access manually before leaving.

### Leave a job running on a locked Mac

Open **Rienda → Background tasks** in the menu bar. [Connect the Rienda Tasks MCP server](docs/tasks.md#use-it-from-an-agent) to create PDFs, run Rienda’s tests or start approved Shortcuts. Try this request.

> Turn my notes into a PDF, give me the job ID and show me the preview when it’s done.

The queue keeps working while the screen is locked, as long as the Mac stays awake and signed in. **Pause all** cancels the jobs. To work in a window, unlock the computer and approve it again.

## What works

Rienda uses Accessibility on macOS, UI Automation on Windows and AT-SPI on Linux. An app has to expose the controls you want to use. Games, custom canvases and elevated windows can be inaccessible. There’s no global mouse, keyboard or shell tool.

**Images are optional.** On macOS and Windows you can also allow screenshots of the chosen window. A separate, timed images-only mode shares a reviewed still or a live source without control. See [the ten MCP tools](docs/clients.md#tool-sequence).

<details>
<summary>System requirements and privacy</summary>

- **macOS** requires Accessibility for real windows and Screen Recording for native screenshots. Approve these in System Settings yourself.
- **Windows** uses .NET Framework 4.8 as a regular user.
- **Linux** needs a graphical desktop with AT-SPI 2, system Python 3.9+, `libatspi.so.0` and `xdg-open`. Use the browser picker or paste an image for visual tasks.

Each agent has a revocable key for either local or private-network access. The local MCP URL is `http://127.0.0.1:47822/mcp`. Keep credentials and sensitive windows private. An action can have effects beyond a window, and Stop cannot undo a dispatched click. Your client may send shared information to its model provider.

</details>

[Security](SECURITY.md) · [Build and test](CONTRIBUTING.md) · [Design choices](docs/related-projects.md) · [MIT license](LICENSE)
