# Contributing to Rienda

[Español](CONTRIBUTING.es.md)

Start with a small change that you can test using synthetic data. Report security issues [privately](SECURITY.md). For UI bugs include the OS, locale, theme, app version and a minimal reproduction. Redact credentials, personal information, device names and pairing links.

## Layout

- The Go standard library implements the permission state machine in `access.go`, credential storage in `config.go`, the MCP endpoint in `mcp.go` and the separate web interfaces in `http.go`.
- `bridge.go` carries newline-delimited JSON over private process pipes. Each build uses one adapter from `native/` for the host desktop. Swift calls macOS Accessibility, C# calls Windows UI Automation and Python calls AT-SPI on Linux. Keep native handles and selectors out of MCP responses.
- `ui/` is the shared panel. Assets are embedded at compile time. Every text needs English and Spanish, which `tests/strings.cjs` checks. The menu bar and tray texts live in `native/`. No JS package installation is required.
- User documentation exists in both languages. Files ending in `.es.md` are the Spanish versions. Update both in the same change.
- `network.go` owns the optional foreground Tailscale Serve route. `qr.go` generates pairing codes locally. `scripts/art.go` renders the knot artwork.

## Local checks

Use Go 1.24 or newer and Node. From the repository root, run the same checks as CI (use Git Bash on Windows). Run the second command on platforms that support the Go race detector.

```sh
./scripts/check.sh
go test -race -count=2 ./...
```

With ShellCheck, actionlint and jscpd on your PATH, `./scripts/check.sh --audit` also checks shell scripts, workflows and duplicated blocks in tracked source files. To measure allocations for 200 controls and a synthetic 1080p JPEG, run the following command on the same machine before and after a change.

```sh
go test -run '^$' -bench 'ReadControls|PrepareFrame' -benchmem -count=3 .
```

The opt-in test below creates an in-memory fixture with a fake desktop, a time-limited local panel and no access to real applications. Open the first local URL in a disposable browser profile. It contains a single-use dashboard code. Do not copy the log into an issue. The fixture exits after four minutes or when you quit from Settings.

```sh
RIENDA_TEST_UI=1 go test -v -run '^TestPanelFixture$' -count=1 .
```

Set `RIENDA_TEST_COMPANION=1` as well to test the phone page in a second browser context on the same host. This exercises the permission flow on loopback. It does not start Tailscale.

## Build a package

All scripts write to `dist/`. The public workflow runs build and protocol checks on each supported OS. Native UI tests belong on disposable desktops containing no sensitive windows.

### macOS

Use Xcode with a macOS 14+ SDK, Swift, Go and the platform command line tools. The app combines arm64 and x86_64 binaries. Local builds are ad hoc signed.

```sh
./scripts/package-macos.sh
```

Maintainers can set `RIENDA_SIGN_IDENTITY` to a Developer ID Application identity for a signed distribution build. Submit the signed outer disk image to Apple's notary service with your own credentials. Staple and validate the ticket, verify the mounted app and assess the DMG with Gatekeeper before publishing. See [Apple's distribution guide](https://developer.apple.com/documentation/xcode/packaging-mac-software-for-distribution). Never store credentials or certificates in Git.

### Windows

Use x64 Windows with Go, PowerShell and .NET Framework 4.8. Build the Windows Forms tray app and portable ZIP from PowerShell.

```powershell
./scripts/package-windows.ps1
```

Set `RIENDA_TEST_WINDOWS=1` only in a dedicated interactive test session to exercise a synthetic Forms window. If Windows reports a locked input desktop, the smoke test verifies refusal and reports the skipped control actions.

### Linux

Build on Linux with Go. With `dpkg-deb` available, the script produces a DEB in addition to the portable archive. For the native smoke test use a disposable system with GTK 3, AT-SPI, D-Bus, Xvfb and Python 3.

```sh
./scripts/package-linux.sh amd64
./scripts/package-linux.sh arm64
dbus-run-session -- xvfb-run -a /usr/bin/python3 tests/linux_smoke.py
```

## Before opening a change

Exercise read-only and control grants, denied and expired requests, reference reuse, pause, revocation and exit. Confirm that no credential, title or text argument is recorded in Activity. Keep the desktop picker under human control. Do not add a fallback to raw input, arbitrary commands or an unauthenticated listener. Document any platform you could not test.

Release maintainers create a draft targeting the exact tested commit on `main`. The manual **Attach desktop packages** workflow only uploads Windows and Linux packages to that draft. Add the independently signed and notarized Mac image, verify the downloaded archives and publish checksums before making the release public. The version lives in `config.go`, `native/mac/Info.plist` and `native/windows/rienda.manifest`. A test keeps them equal.

## Verify public downloads

After publishing, a maintainer can run **Verify public downloads** on the main branch. Supply the published tag and the SHA-256 of the local checksum manifest. The test fetches the public downloads without credentials, validates the manifest before using it, and exercises the downloaded packages on five disposable GitHub runners.

The macOS jobs also assess the signed disk image and run the actual bundled panel in a test WebKit view without requesting Accessibility. Windows starts the tray app. Linux drives only an isolated GTK window through the released MCP endpoint. These jobs do not enable Tailscale or touch a personal desktop.
