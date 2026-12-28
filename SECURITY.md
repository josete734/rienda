# Rienda security model

[Español](SECURITY.es.md)

Rienda is an early desktop beta for a trusted, single-user workstation. Keep your OS, agent and browser up to date. Use a disposable user account and non-sensitive documents when evaluating an agent. The permission boundary is implemented by Rienda, with the privileges of your signed-in account.

## Report privately

Use [GitHub private vulnerability reporting](https://github.com/josete734/rienda/security/advisories/new). Include the version, platform, expected behavior and a minimal reproduction with dummy data. Do not include real tokens, QR codes, hostnames, screenshots of private windows or personal files. Please keep security reports out of public issues.

## Permission boundaries

- A client authenticates to `/mcp` using a dedicated bearer key. It can ask for one task at a time. It cannot list your windows, select one, grant itself access, pair a phone or administer agents.
- The owner reviews the task on the desktop or a paired phone. Only the owner interface obtains the approval ticket. The agent gets a separate request ID. Selecting the practice window requires no native window enumeration.
- Each grant names a source and permission level. Requests expire in two minutes. Timed grants last 2, 5 (default), 10 or 15 minutes. A successful operation resets the two-minute idle timer. Status checks do not reset it.
- **Until stopped** is an explicit desktop preference for future read and control grants. It removes both timers for the approved window, including any separately approved images. The preference persists. Each grant still requires approval and ends on Stop, Pause, revocation, agent release or exit. Reverting to a timer ends an open-ended grant. Images-only sessions always use a timer.
- Read-only results omit actionable references. In control mode the agent receives temporary references to supported buttons, scroll areas and editable controls. A new snapshot or dispatched change invalidates previous references. Adapters keep native handles on the desktop and recheck the selected target.
- **Stop**, **Pause**, revocation and expiry block subsequent actions and discard late results. The OS may already have dispatched an operation. Rienda cannot roll back a click or guarantee cancellation inside another application. Verify outcomes before retrying.
- On macOS and Windows, locking the computer, putting it to sleep or switching user ends the current grant and refuses new requests. Unlocking accepts requests again without restoring any grant. A pause chosen by the owner stays in place.
- The built-in practice run uses no agent and no real window. A request from a real agent ends it.
- The task text is the agent's stated intent. Rienda does not interpret it or prove actions match it. Treat an agent request and all shared content as untrusted. A document can contain instructions intended to mislead a model.

## Screenshots

- Only the local panel can approve images. A paired phone can decline requests or stop access. Visual mode grants no control access. Adding screenshots to a window grant requires a separate checkbox.
- **Pixels are unredacted.** Accessibility filtering cannot protect the contents of a photo. A full screen can include alerts, other windows and private data. Prefer a still whenever possible. Review the entire source and keep credentials out of view.
- Live access allows repeated screenshots until the grant expires. On Windows and Linux the browser maintains a local video track while choosing or sharing a live source. Only one image per agent request is delivered. macOS uses ScreenCaptureKit. Windows uses PrintWindow for captures paired with accessible control.
- The reviewed still remains in memory for the session. Rienda re-encodes pixels as JPEG, without saving a file or attaching it to Activity. The client and model provider may retain their own copy. Stopping cannot recall earlier results.

## Where data goes

Rienda has no telemetry, account service or hosted relay. Your MCP client, model provider, browser extensions, clipboard manager and network software are separate trust decisions.

| Data | Location and duration |
| --- | --- |
| Agent name, key digest and preferences | `Rienda/settings.json` in the OS user configuration directory. The credential itself is returned once and must be kept in the client's secret store. |
| Owner dashboard | One-time, one-minute launch code in a URL fragment, exchanged for a session in the local web view or tab. Reopening with a new code replaces the previous controller. |
| Window picker | Eligible application names and window titles are visible to the reviewing desktop or paired phone. Native adapters can retain handles and labels in memory. |
| Shared window | Accessible values and controls are returned to the authorized MCP client, which may forward them to a remote model. Accessibility data can include off-screen content. |
| Activity | Up to 100 in-memory events including time, operation, agent and application. No window titles, document contents, text arguments or keys in these events. A paired phone can also see up to five recent operations for the current grant. |
| Phone | Single-use pairing link valid for two minutes. The browser stores a token for eight hours by default. Choose **Until unpaired** before generating the QR code to remove the timer. Closing the tab leaves the pairing intact. Unpairing, disconnecting remote access or quitting invalidates it. A detected computer lock also cancels pending links and open-ended pairings. |

Configuration directories are `~/Library/Application Support` on macOS, `%AppData%` on Windows and `$XDG_CONFIG_HOME` or `~/.config` on Linux. Quitting discards active grants, pending requests and remote service state. To remove an agent, revoke it in Rienda and delete its saved client credential. To reset everything, quit Rienda, remove its settings file and delete client credentials.

## Network

- The owner dashboard binds to `127.0.0.1:47821` when available. If occupied, the OS selects another loopback port. Local MCP stays on `127.0.0.1:47822`. A local second launch can discover the panel port with a HEAD request. No credentials or launch tickets are returned. Both run in your user session. Access checks include credentials, Host and Origin validation. Anyone controlling your account, local browser or processes can compromise the dashboard.
- Remote access starts disabled. Enabling it requires Tailscale Serve and HTTPS. Rienda forwards a separate temporary listener on port 8443 of your tailnet. The route exposes MCP and the limited phone interface. It does not expose local settings. Tailscale ACLs or grants determine which devices can reach the route. Restrict it to trusted devices.
- The connection wizard binds each new agent key to either local MCP or private-network MCP. Enabling remote access does not change existing local credentials. Keys from 0.1.0 are treated as local when upgrading. Create a separate key per client. Keep your phone locked, pair only your own device and keep pairing links private.
- A paired phone can see the task, request details, eligible window titles and activity, approve or deny a request, and stop active access. It cannot create keys, change preferences or enable the network. Phone approval delegates real authority. A lost phone calls for immediate unpairing on the computer.
- Do not expose these ports with router forwarding, public tunnels, Tailscale Funnel or a public reverse proxy. HTTPS certificates for Tailscale can expose device DNS names in public certificate transparency logs. See [Tailscale HTTPS](https://tailscale.com/kb/1153/enabling-https).

## Known limits

- OS accessibility permission can be broad. Agent access is restricted by Rienda's checks. This is not an OS sandbox or a defense against malicious local software, a compromised client or a deceptive target application.
- Known password fields and some sensitive apps are filtered. Labels, titles and control metadata are supplied by applications, vary across languages and can be missing or wrong. Ordinary text containing a secret can be read. Avoid sensitive applications entirely.
- A window may display a different document under the same title, switch tabs or present changing content. A control may invoke external effects, including sending, deleting or purchasing. Stay present, use read-only where possible and stop before changing the contents of a shared window.
- Lock detection depends on the platform and desktop session. On Linux, logind may be absent or unable to report the lock state. There, pause or quit before leaving the device. Never run Rienda elevated.

## Background tasks on macOS

[Rienda Tasks](docs/tasks.md) runs as a separate stdio MCP server. Clients with access to your account’s queue can inspect and cancel jobs, see report previews and start Shortcuts you approved. The Shortcut allowlist starts empty. Review each Shortcut’s permissions and effects before adding it. Locking the screen, stopping window access or quitting Rienda leaves the queue active. To cancel all jobs and stop the queue, choose **Background tasks → Pause all**.
