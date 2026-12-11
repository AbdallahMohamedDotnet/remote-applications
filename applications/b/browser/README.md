# Browser

See the [user guide](docs/user-guide.md) and [architecture overview](docs/overview.md).

Everyone with access to the project's Browser drawer shares one Chromium
context, including its open tabs and website sign-ins. Each drawer keeps its
own selected tab. Select an existing tab to see the same page someone else is
using, or open a new tab to browse alongside them. Navigation and closing a
tab affect everyone viewing that tab.

The shared context uses Chromium's on-disk profile. Tabs and site sign-ins
survive viewer disconnects and the Browser's idle shutdown. Everyone with
access to this Browser can use the same signed-in sites.

## Install and open

1. In Remote, open **Settings → Applications** and install **Browser**
   in a project. The installer downloads the pinned Chrome for Testing build,
   and creates the unprivileged `browser` user.
2. Click the **Browser drawer** globe in a chat in that project. The
   drawer starts Chromium on first use and connects automatically.

The drawer shows only the page: Chromium streams the active tab through a
DevTools screencast sized to the drawer, and clicks, scrolling, typing, and
paste are forwarded back. Chromium's own toolbar and infobars never appear.
The toolbar offers tabs, address entry and search, navigation, full screen,
find in page, PNG capture, and current-tab history. Cmd/Ctrl+L selects the
address, Cmd/Ctrl+R reloads, and Alt+T opens a new tab.

Each viewer starts with sharp JPEG frames sized for their display. Sustained
slow acknowledgments lower that viewer’s stream quality, and sustained fast
acknowledgments restore it.

A link that opens a new tab selects it in the drawer that opened it. Tabs
opened from another drawer or by an agent appear in the tab strip while you
keep viewing your current tab.

Closing the last tab leaves a blank one, so the context remains ready to use.

The device that most recently opens a tab sets its viewport and rendering
density, up to 2×. Other viewers see the live page scaled to fit their drawer.
When the latest viewer leaves, control returns to the most recent viewer still
on that tab. Tabs without a viewer use a small default viewport.

## Open links from the project terminal

Open the Browser drawer before using the CLI. Agents and terminal commands
see all shared tabs. Use `browser tabs` and `browser --tab ID` to target the
intended page. Chat turns can use the sender's selected tab as the CLI default.

```bash
browser https://example.com/
BROWSER=browser claude auth login
```

`browser URL` is short for `browser open URL`, so programs that open links
through `BROWSER` open them in the shared Chromium. The second command depends
on Claude honoring `BROWSER`. If Claude prints a link, paste it into the
drawer's address field. Run `browser help` for every command.

## How it is put together

The viewer is part of Remote's own page: the extension's scripts draw the
toolbar, tabs and canvas straight into the drawer. There is no separate page,
iframe, hostname or certificate for the application.

```mermaid
flowchart LR
    Drawer["Drawer UI (in Remote's page)"] -->|"request a connection ticket"| Backend["Browser host backend (Go)"]
    Drawer -->|"WebSocket"| Remote["Remote (session, membership)"]
    Remote -->|"relay over the LXD bridge"| Service["Browser service (in the container)"]
    Service -->|"DevTools, loopback"| Chromium
    Agent["browser command"] -->|"DevTools, loopback"| Chromium
```

- **UI** (`ui/`) sends input and toolbar commands over one socket and receives
  tab updates and binary JPEG frames on the same connection. It reconnects
  with backoff after a network interruption.

The UI is plain ES modules, one class per responsibility:

| Folder | Classes |
|---|---|
| `ui/scripts/` | `BrowserDrawer` (`drawer.js`) registers the drawer; `main.js` only activates it |
| `ui/scripts/connection/` | `Link`, the socket with its reconnects and requests; `LinkFactory`, which mints tickets |
| `ui/scripts/view/` | `BrowserView`, the composition root, with `TabSet` (the tab model), `TabStrip`, `Toolbar`, `AddressBar`, `ActionMenu`, `PortMenu`, `ToolsPanel`, `ClipboardPanel`, `StatusLine`, `ViewVisibility` and `WebAddress` |
| `ui/scripts/screen/` | `Screen`, the DevTools session on the viewed tab, with `FrameCanvas`, `CanvasInput`, `PagePointer`, `SoftKeyboard`, `DatePicker`, `AgentCursor` and `PageCursor` |
| `ui/scripts/desktop/` | `DesktopView`, QA's noVNC desktop, which alone loads the vendored noVNC |
- **Host backend** (`backend/`) issues a short-lived, single-use ticket signed
  with the install's access token.
- **Service** (`remote-browser serve`) subscribes to Chromium's tab events. It
  limits the number of frames in flight and keeps the newest pending frame,
  so a slow link does not build up a queue of stale images.

Everything that runs in the container is Go in `backend/container/`, which
Remote builds inside the container and installs in `/usr/local/bin`:

| Program | Source | What it does |
|---|---|---|
| `remote-browser` | `cmd/remote-browser` | `serve`: the service behind the drawer's socket. `chrome install|start|stop|restart|status`: Chromium's installer and launcher. |
| `browser` | `cmd/browser` | The agents' and terminal's command. |

| Package | Owns |
|---|---|
| `internal/service` | Viewers, tickets, the shared session, tab actions, port discovery, idle shutdown |
| `internal/chrome` | The pinned build (`chrome.json`), its download, and the supervised launch |
| `internal/devtools` | Chromium's DevTools HTTP endpoints, one-shot commands and sessions |
| `internal/websocket` | RFC 6455 framing for the drawer's socket and DevTools |
| `internal/cli` | The `browser` command |
| `internal/screenshot` | Private PNG captures under `/tmp/browser` |

`infra/` holds only provisioning: `install.sh` (system libraries, Chrome, the
`browser` user, profile migration), `preinstall.sh` (retires the files of
versions before 0.7) and `uninstall.sh`.

## Chromium, sandbox, and profile

Headless Chromium runs as the unprivileged `browser` user with its sandbox
**on**, supervised by `browser-chrome` with a 1.5 GB memory cap and a two-core
CPU cap. Its DevTools port listens on
`127.0.0.1:9222` only, and agents drive the same instance through it.

Chromium's default profile is `/workspace/.browser/profile` and survives
container replacement. Browser restores the last session on startup so session
cookies and open tabs survive the idle shutdown. Remote re-owns the workspace
to container root whenever a project container launches, so the launcher gives
the profile back to the `browser` user on every start. On first install a
profile left by the retired built-in Agent Browser
(`/workspace/.browser-gui/profile`) is copied there.

If Chromium's sandbox cannot start on a host (for example unprivileged user
namespaces are disabled), the launcher logs the reason to
`/workspace/.browser/browser.log`. Running
`touch /workspace/.browser/allow-no-sandbox` then starts Chromium
without the sandbox; do this only where the container is the sole boundary.

## Updating Chrome

Set the Chrome for Testing version and both Linux archive SHA-256 values in
[backend/container/internal/chrome/chrome.json](backend/container/internal/chrome/chrome.json),
which `remote-browser` embeds, and bump the Browser version in `application.json`.
Before publishing Browser, the marketplace release workflow verifies or creates
the `browser-chrome-<version>` mirror. The installer checks the same digest
whether it downloads from Google or falls back to the marketplace mirror.

## Lifecycle

Remote supervises the service as `remote-browser.service`, listening on port
8856 inside the container for the authenticated socket relay. Chromium is
controlled with `remote-browser chrome start|stop|restart|status` as root. The
app stops Chromium after 20 minutes with no request to the service and no open
DevTools connection. Uninstalling stops it and removes the programs and the
Chrome install; the profile is preserved.

Upgrading from a version before 0.7 replaces the Node service with the Go
programs: `infra/preinstall.sh` removes the old files from `/opt/remote-browser`
and the old `browser` link, and Remote restarts `remote-browser.service` with
the new command. A running Chromium keeps running.
