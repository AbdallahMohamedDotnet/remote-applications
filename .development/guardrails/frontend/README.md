# Frontend guardrails

Start with the [feature layout](architecture.md) and [Code Server example](../../../applications/c/code-server/ui/scripts/).
Use the [public extension API](https://github.com/futrx-com/remote.futrx/blob/main/docs/dev/installable-applications/06-extension-api.md)
and native browser modules. The named checks below run in
`tools/marketplace architecture <id>`, local validation, PRs and releases.

## Modules

- `ui-entry` Use ui/scripts/main.js with a single exported activate function and point ui.entry there when declared.
- `ui-layout` Put feature modules in ui/scripts/, static assets in assets/, markup in views/ and browser tests in tests/. Name modules for their responsibility instead of utils, common or helpers.
- `ui-wiring` Keep main.js focused on activation, registration and wiring. Move rendering, requests and helper declarations into feature modules.
- `ui-syntax` Fix the JavaScript module syntax so the browser can load this file.
- `ui-import` Use literal relative imports that resolve to shipped browser modules or JSON inside ui/. Remove private SPA, external URL and cross-application imports.
- `ui-cycle` Break circular imports by passing dependencies or moving shared behavior to its owner.
- `ui-test` Keep tests out of production dependencies. Name unit tests *.test.mjs and put browser tests in ui/tests/.
- `ui-vendor` Keep third-party code under ui/vendor/ with a LICENSE file alongside the distribution.

## Responsibilities

- `ui-api` Move backend calls and network requests into an api.js module and inject operations into the controller.
- `ui-view` Keep views independent of transport and controllers. Pass data and callbacks into the view.
- `ui-state` Keep state and validation independent of DOM, storage, network, views and controllers. Pass in plain values.

## Styling

- `ui-style` Move fixed inline styles to ui/style/, fix CSS syntax and ensure every stylesheet loads through the manifest or discovery. Remove CSS imports.
- `ui-scope` Start each selector with an application class prefixed by the application id or remote- followed by the id. Keep selectors within that surface.

## Review

Review [styling](styling.md), [accessibility](accessibility.md) and
[lifecycle](lifecycle.md). Follow the [testing guide](testing.md) for user
interactions, failure recovery and asynchronous cleanup. The checker parses
source without running it. It sees direct calls and imports. Review aliases,
computed property access, injected callbacks, generated markup and vendor code
manually. A clean static report cannot verify interaction behavior.
