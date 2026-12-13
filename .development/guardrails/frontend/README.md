# Frontend guardrails

## Modules

- `ui-entry` Point ui.entry at an existing JavaScript module under ui/scripts/ so activation has a clear entry point.
- `ui-syntax` Fix the JavaScript module syntax so the browser can load this file.
- `ui-import` Use relative static imports and re-exports that resolve to shipped files inside ui/. Remove dependencies on the SPA, remote URLs and other apps.

Keep activation focused on registering contributions and wiring dependencies.
Organize growing features into views, state and services where useful. Use the
public extension API. Return disposers for listeners, subscriptions, timers and
resources. Check repeated mount and unmount, project changes and stale requests.

The checker parses .js and .mjs modules without executing them. It skips tests
and vendored code in directories named tests or vendor, and .test.* files.
Review dynamic imports, API use, disposal and third-party licenses manually.

## Styling

Declare styles in the manifest, scope selectors to the application, and use
Remote theme tokens. Check both themes and narrow viewports. See the
[extension API](https://github.com/futrx-com/remote.futrx/blob/main/docs/dev/installable-applications/06-extension-api.md).
