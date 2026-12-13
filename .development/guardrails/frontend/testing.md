# Testing a UI feature

A unit test must match a sibling source file. For example, put
`shell/api.test.mjs` beside `shell/api.js`. The entry test belongs at
`ui/scripts/main.test.mjs`. Use Node's test runner and inject the smallest
required slice of the public extension API.

The full check enforces [UI coverage](../coverage.md). Each new or changed
script contributes to the changed-line total. Node measures code it runs
directly. Keep browser interactions in Chromium and exercise the underlying
logic in unit tests too.

Browser tests belong at `ui/tests/browser.test.mjs` or
`ui/tests/<feature>.browser.test.mjs`. Keep harness modules at
`ui/tests/support/<name>.mjs`. Importing Playwright or Puppeteer from a unit
test fails the architecture check. The PR and release workflows install
Chromium and enable browser tests for applications they validate.
Terminal's browser test gets its server URL from the Go test harness. The
standalone Node pass skips that same file because it has no server URL.

From the marketplace root, run these checks for Code Server.

```sh
tools/marketplace architecture code-server
node --test applications/c/code-server/ui/scripts/{main,editor/*,settings/*}.test.mjs
tools/marketplace check code-server
```

The [setup guide](../../setup/README.md) explains sparse checkout and Remote's
disposable catalog checkout. For the browser test, use an environment with
Playwright resolvable by Node and the corresponding Chromium installed.

```sh
FUTRX_BROWSER_TEST=1 tools/marketplace check code-server
```

The [browser test](../../../applications/c/code-server/ui/tests/browser.test.mjs)
loads the manifest's entry and stylesheet in Chromium, supplies a simulated
Remote host and controls when backend calls finish. It checks keyboard saves,
validation, retries, delayed replies after close, both themes and a narrow
viewport. Without the flag the local browser test is skipped.

For real installation testing follow the [QA guide](../../qa/README.md).
Verify the running instance's settings and editor links, switch projects and
reopen the popup after an upgrade. Test keyboard focus inside Remote's actual
popup chrome. Record the checks performed and any steps left unverified.
