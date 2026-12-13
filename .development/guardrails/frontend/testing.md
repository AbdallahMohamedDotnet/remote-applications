# Testing a UI feature

Keep unit tests beside their owners as `*.test.mjs`. Use Node's test runner
and inject the smallest required slice of the public extension API. Keep
browser harnesses and integration fixtures in `ui/tests/`.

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
viewport. Without the flag the browser test is skipped.

For real installation testing follow the [QA guide](../../qa/README.md).
Verify the running instance's settings and editor links, switch projects and
reopen the popup after an upgrade. Test keyboard focus inside Remote's actual
popup chrome. Record the checks performed and any steps left unverified.
