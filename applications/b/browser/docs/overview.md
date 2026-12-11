# Browser app overview

## Layers touched

| Layer | Location | Change | What changed | Why |
|---|---|---|---|---|
| Browser app | `applications/browser/` | Added | Created the Browser app. | Give Browser its own installable app. |
| Live Browser connection | `applications/browser/{infra,ui}/`; `backend/internal/transport/http/handlers/applications*` | Added / Modified | Sends the live view, tab updates, and input over one WebSocket per drawer. | Keep the view responsive on slow links. |
| Browser profile and viewer ID | `frontend/src/services/browser/`; `frontend/src/api/chat/chatStream.ts`; `backend/internal/service/{applications,prompt}/`; `backend/pkg/applications/browser_viewer.go` | Added / Modified | Shares tabs and sign-ins across the project. Chat messages still send the device ID so the agent can find the sender’s selected tab. | Let people and agents use the same Browser. |
| Browser drawer controls | `applications/browser/ui/`; `applications/browser/backend/container/internal/screenshot/` | Added | Adds tabs, navigation, search, screenshots, date entry, and reconnect. Adds copy, paste, and keyboard controls on mobile. | Let people browse from chat on desktop and phone. |
| Tab sizing | `applications/browser/backend/container/internal/service/`; `applications/browser/ui/scripts/screen/screen.js` | Added | The last device to open a tab sets its size. Other drawers scale the view to fit. | Let people use the same tab on different screens. |
| Browser setup and lifecycle | `applications/browser/{application.json,infra/}`; `backend/internal/service/container/`; `backend/internal/integration/containers/resources/`; `backend/internal/config/` | Added / Modified | Runs headless Chromium in one window. Stops it after 20 minutes of inactivity and restores the last session on startup. | Save RAM and keep tabs and site sign-ins after idle shutdown. |
| App catalog and socket support | `backend/internal/service/applications/`; `backend/internal/integration/containers/applications/`; `backend/internal/transport/http/handlers/applications*` | Added / Modified | Lets apps declare a socket port. Remote checks project access and relays the connection. | Give installed apps a secure live connection. |
| Agent Browser tools | `applications/browser/backend/container/internal/cli/`; `applications/browser/skills/browser/SKILL.md`; `backend/internal/{integration/harnesses,service/harness}/` | Added / Modified | Adds the `browser` command. Agents can see all shared tabs and pick one by ID. | Let agents work on the intended page. |
| Old built-in Browser | Former backend Browser services and `frontend/src/ui/chat/browser/` | Removed | Removes the old Browser service, routes, and drawer. The installer can reuse the old profile. | Move Browser into the app catalog. |
| Project access and previews | `backend/internal/service/{project,share}/`; `backend/internal/transport/http/{handlers,middleware}/`; `infra/templates/Caddyfile.tmpl`; `frontend/src/services/projects/` | Modified / Removed | Updates permissions, sharing, and preview routes for the new app. | Keep access within the project’s existing rules. |
| Chat and workspace UI | `frontend/src/{app,config,models,state,ui/chat}/` | Modified / Removed | Opens Browser through the installed app drawer. | Give people one place to open Browser. |
| Guides and product docs | `ARCHITECTURE.md`; `README.md`; `applications/README.md`; `docs/`; `vendors/README.md` | Added / Modified / Removed | Updates the Browser setup and usage guides. | Explain how to install and use Browser. |

## What’s inside the Browser app

| Part | What it does | Main files |
|---|---|---|
| App manifest | Declares the app, service, socket, and drawer. | `application.json` |
| Host API | Issues a short-lived connection ticket for the viewer. | `backend/api/api.go` |
| Browser service | Starts Chromium, manages shared tabs, and streams the selected tab to each viewer. | `backend/container/cmd/remote-browser/`, `backend/container/internal/service/` |
| WebSocket and HTTP handling | Handles drawer messages and local requests from the agent. | `backend/container/internal/{websocket,devtools}/`, `backend/container/internal/service/api.go` |
| Drawer connection | Opens one socket and reconnects if it drops. | `ui/scripts/connection/` (`Link`, `LinkFactory`) |
| Drawer screen and input | Shows the page and forwards mouse, touch, keyboard, and clipboard input. | `ui/scripts/screen/` (`Screen`, `CanvasInput`, …), `ui/scripts/view/` (`BrowserView`, …), `ui/style/browser.css` |
| Browser command | Lets agents list tabs, open pages, click, type, and take screenshots. | `backend/container/cmd/browser/`, `backend/container/internal/{cli,screenshot}/` |
| Install and lifecycle | Installs headless Chromium and sets up a profile that survives restarts. | `infra/{preinstall,install,uninstall}.sh`, `backend/container/internal/chrome/` |
| Agent instructions | Explains how to use Browser and pick a tab. | `skills/browser/SKILL.md` |
| Checks | Covers the connection, input, API, profile settings, Chrome installer and launcher, and the catalog entry. | `ui/tests/`, `backend/container/**/*_test.go`, `tests/` |

## How a person and the agent reach the same Browser

```mermaid
flowchart LR
    Device["Saved device ID"] --> Drawer["Browser drawer"]
    Device --> Chat["Chat prompt"]
    Drawer -->|gets a ticket| Host["Browser host API"]
    Drawer -->|connects through Remote| Service["Browser service"]
    Chat -->|sends the device ID| Prompt["Prompt service"]
    Prompt -->|passes the viewer ID| Agent["browser command"]
    Agent -->|finds the sender's selected tab| Service
    Service --> Browser["Shared Chromium profile"]
    Agent -->|uses the chosen tab| Browser
```

## What’s inside the live Browser connection

```mermaid
flowchart LR
    Drawer["Browser drawer"] <-->|one WebSocket| Relay["Remote socket relay"]
    Relay <--> Service["Browser service"]
    Service <-->|DevTools| Chrome["Headless Chromium"]
    Agent["browser command"] -->|looks up tabs| Service
    Agent -->|uses the chosen tab| Chrome
```
