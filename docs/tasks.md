# Queue work while your Mac is locked

[Español](tasks.es.md) · [Back to Rienda](../README.md)

To work in an existing desktop window from another Mac, use [Apple Screen Sharing](https://support.apple.com/guide/mac-help/-mh14066/mac), sign in and approve the window in Rienda. With [High Performance](https://support.apple.com/guide/mac-help/mchl1883115d/mac) and the same user account, the local displays go blank. Locking the session ends the grant.

**Rienda Tasks** keeps a separate queue running after you disconnect, while the Mac stays awake with your account signed in and the screen locked. It requires macOS 14 or newer, Go 1.24 or newer and Apple developer tools. Build this optional tool from the repository. The 0.3.1 DMG contains only the desktop app.

## Install and try it

Review the code before building. Run these commands from the repository root on the Mac that will do the work.

```sh
./scripts/install-tasks.sh
~/.local/bin/rienda-tasks list
~/.local/bin/rienda-tasks run checks
~/.local/bin/rienda-tasks jobs
```

- **checks** runs the core Go test suite compiled at install time. Changes to your working copy have no effect until you reinstall.
- **report** creates a PDF and a preview of the top of the document in a private WebKit session without loading external pages. Use the first line for the title and the rest for the body. The limit is 8192 UTF-8 bytes of plain text. Excessively tall documents can fail. Keep confidential information out of reports.
- **Shortcuts** start with an empty allowlist. You can enable specific ones as described below.

If you already use SSH to reach the Mac, replace `mini` with its alias. Submit a job and keep the 24-character ID. You can disconnect after receiving it.

```sh
printf 'Handoff\nTests passed.\nReview the report.' | ssh -T mini .local/bin/rienda-tasks run report
ssh -T mini .local/bin/rienda-tasks jobs
ssh -T mini .local/bin/rienda-tasks status ID
ssh -T mini .local/bin/rienda-tasks pdf ID > report.pdf
```

Replace `ID` with the full identifier. Wait for `done` before downloading the file. If you lose the connection before receiving a reply, check `jobs` before submitting work again.

## Use it from an agent

Configure a stdio MCP server with the absolute path to `~/.local/bin/rienda-tasks` and the argument `--stdio`. If you already have SSH access from another machine, verify the host identity in your terminal first and then use this client configuration.

```json
{
  "mcpServers": {
    "rienda_tasks": {
      "command": "ssh",
      "args": ["-T", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "mini", ".local/bin/rienda-tasks", "--stdio"]
    }
  }
}
```

Try “Use rienda_tasks to run checks on the mini. Give me the ID and check the result.” The agent can call `list_tasks`, `start_task`, `list_jobs`, `job_status`, `cancel_job` and `job_preview`. A preview shows the generated report. The tool has no desktop capture capability.

## Controls and limits

- Use `rienda-tasks stop ID` to cancel one job. **`rienda-tasks pause`** stops the queue and cancels all current and queued work. `rienda-tasks resume` accepts new submissions without replaying old ones. Stop in the desktop app, locking the screen and quitting Rienda only affect desktop grants.
- Up to eight jobs can be outstanding, one running at a time. The worker exits when the queue drains. Each job has five minutes to run. The Mac must stay awake with the account signed in. Interrupted jobs never replay automatically after a crash.
- The queue opens no listener and installs no startup service. All clients running as your OS user share it. Connect only trusted agents. Each can see the last 32 jobs, cancel them, retrieve report previews and run enabled Shortcuts. The queue lives in `~/Library/Application Support/Rienda Tasks`. The input file is removed at startup of each job. PDFs and previews expire with the corresponding history entries.
- To enable a [macOS Shortcut](https://support.apple.com/guide/shortcuts-mac/apd455c82f02/mac), review its permissions and effects, and test that it runs without interaction. Get its identifier from `shortcuts list --show-identifiers`. On the host, edit `shortcuts.json` in the queue directory and keep it at mode `0600`. Map lowercase aliases to Shortcut UUIDs, for example `{"summary":"00000000-0000-0000-0000-000000000001"}`. Replace the placeholder UUID. Delete an entry to revoke it. An agent cannot edit the allowlist through MCP.
- A Shortcut runs with your permissions. Avoid actions that transmit data, accept prompts or cause irreversible changes. Cancellation stops the process invoking the Shortcut. macOS may continue actions already started. Prior effects are not undone.
