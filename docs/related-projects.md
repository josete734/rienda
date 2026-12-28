# Desktop access for AI agents

[Español](related-projects.es.md)

Giving an agent desktop tools is already possible. Rienda focuses on a smaller question. When the agent asks to act, can a person on the computer or a paired phone make a clear, time-limited choice about exactly one window?

These projects explore different parts of the problem. The descriptions follow their own documentation. We have not independently audited their security or tested all their features.

## Remote access and setup

- [rdc](https://github.com/bscott/rdc) connects an MCP client to another computer through Tailscale. Its tools include screenshots, pointer input, keyboard shortcuts and clipboard operations. This is a useful reference for reaching an existing computer over a private network.
- [PortaMCP](https://github.com/TNLegend/PortaMCP) includes a desktop control center for Windows and Linux. It brings setup, authentication, file permissions, remote endpoints and server monitoring into one interface.

## Cross-platform automation

- [UIA-X](https://github.com/doucej/uia-x) uses Windows UI Automation, Linux AT-SPI and macOS Accessibility to expose desktop controls through MCP.
- [Conductor Desktop](https://github.com/yuuko-eth/conductor-desktop) combines accessibility references, image-based interaction and browser drivers. It also targets mobile devices.
- [da-mcp](https://github.com/cioinside/da-mcp) covers screenshots, OCR, keyboard and pointer operations on desktop systems. Check its platform notes for individual tool availability.
- [Cua](https://github.com/trycua/cua) provides local computer-use tooling and options for running agents in dedicated environments. A separate environment is worth considering for unattended experiments.

## Platform-specific tools

- [Peekaboo](https://github.com/openclaw/Peekaboo) is a macOS menu bar app and CLI with screen capture, accessibility inspection and MCP integration.
- [Windows-MCP](https://github.com/CursorTouch/Windows-MCP) exposes Windows desktop tools. Its documentation discusses UI Automation traversal, application exclusions and slow providers.
- [computer-use-linux](https://github.com/agent-sh/computer-use-linux) documents AT-SPI, Wayland and X11 support across several desktop environments and offers a readiness check.

## Why this design

Rienda exposes ten MCP operations and uses a separate owner interface for approval. When an agent connects, it cannot enumerate windows. The owner selects a target, can reduce the requested permission and can stop access. On the first run, both the simulated agent and a real MCP client can test the same approval flow with a practice light.

This choice limits compatibility with software that does not expose useful accessible controls. It also leaves out always-on desktop streaming and unattended global input. We want missing capabilities to be apparent to the person granting access. See the [security model](../SECURITY.md) for cases where window-level consent alone is insufficient.
