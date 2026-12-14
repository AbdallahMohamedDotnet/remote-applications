import assert from "node:assert/strict";
import test from "node:test";

import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { openFrontendExplorer, mountSettingsShowcase } from "../../../../ui/scripts/showcase/controller.js";
import { explorerMarkup, mountExplorerView } from "../../../../ui/scripts/showcase/view.js";

const settle = () => new Promise(setImmediate);

function explorerRemote(overrides = {}) {
  const calls = [];
  const logs = [];
  let popup;
  const remote = {
    apiVersion: 3,
    application: { id: "hello-remote", name: "Hello Remote", version: "1.0.0" },
    install: { global: false, projectIds: ["p1"] },
    backend: {
      available: true,
      instances: [{}],
      call: (path, options) => { calls.push(["call", path, options]); return Promise.resolve({ ok: true }); },
      fetch: (path, options) => {
        calls.push(["fetch", path, options]);
        return Promise.resolve({
          status: 200,
          headers: new Map([["Content-Type", "application/json"]]),
          json: () => Promise.resolve({ message: "hi" }),
        });
      },
      describe: () => Promise.resolve({ routes: [] }),
      url: (path) => `/backend/${path}`,
    },
    views: { url: (name) => `/views/${name}`, load: () => Promise.resolve("<p>panel</p>") },
    assets: { url: (path) => `/assets/${path}` },
    log: (...entry) => logs.push(entry),
    ui: {
      openPopup: (options) => {
        const body = document.createElement("div");
        body.innerHTML = options.html;
        popup = { body, closed: false, close() { this.closed = true; } };
        popup.cleanup = options.mount(body);
        return popup;
      },
    },
    ...overrides,
  };
  return { remote, calls, logs, popup: () => popup };
}

function click(body, action) {
  body.querySelector(`[data-showcase-action="${action}"]`).click();
}

test("the explorer shows its facts and runs each backend action", async (t) => {
  mountDOM(t);
  const { remote, calls, popup } = explorerRemote();
  const uploads = { snapshot: () => ({ count: 0, latest: null }), armPassThroughClaim() { this.armed = true; } };

  openFrontendExplorer(remote, { slot: "chat.header.actions", projectId: "p1" }, uploads);
  const { body } = popup();
  assert.equal(body.dataset.helloRemoteExplorer, "true");
  assert.equal(body.querySelector("[data-showcase-application]").textContent, "Hello Remote 1.0.0");
  assert.equal(body.querySelector("[data-showcase-install]").textContent, "project p1");
  assert.equal(body.querySelector("[data-showcase-logo]").src.endsWith("/assets/assets/logo.svg"), true);

  const output = body.querySelector("[data-showcase-output]");
  click(body, "call");
  assert.equal(output.textContent, "Working…");
  await settle();
  assert.equal(JSON.parse(output.textContent).ok, true);
  assert.equal(calls[0][1], "echo");
  assert.equal(calls[0][2].method, "POST");

  click(body, "fetch");
  await settle();
  assert.deepEqual(JSON.parse(output.textContent), {
    status: 200, contentType: "application/json", body: { message: "hi" },
  });
  click(body, "describe");
  await settle();
  assert.deepEqual(JSON.parse(output.textContent), { routes: [] });
  click(body, "url");
  await settle();
  assert.deepEqual(JSON.parse(output.textContent), {
    backend: "/backend/hello", view: "/views/panel", asset: "/assets/assets/logo.svg",
  });
  click(body, "view");
  await settle();
  assert.equal(JSON.parse(output.textContent).preview, "<p>panel</p>");
});

test("the explorer logs, arms a claim, closes and aborts on cleanup", async (t) => {
  mountDOM(t);
  const { remote, logs, popup } = explorerRemote();
  const uploads = { snapshot: () => ({ count: 0, latest: null }), armPassThroughClaim() { this.armed = true; } };
  openFrontendExplorer(remote, { slot: "s" }, uploads);
  const { body } = popup();
  const output = body.querySelector("[data-showcase-output]");

  click(body, "log");
  assert.equal(logs.length, 1);
  assert.match(output.textContent, /remote\.log/);
  click(body, "claim");
  assert.equal(uploads.armed, true);
  click(body, "close");
  assert.equal(popup().closed, true);

  popup().cleanup();
  click(body, "log");
  assert.equal(logs.length, 1);
});

test("a failing explorer action shows its error and re-enables the button", async (t) => {
  mountDOM(t);
  const { remote, popup } = explorerRemote();
  remote.backend.describe = () => Promise.reject(new Error("refused"));
  openFrontendExplorer(remote, {}, { snapshot: () => ({ count: 0, latest: null }) });
  const { body } = popup();

  click(body, "describe");
  await settle();
  assert.equal(body.querySelector("[data-showcase-output]").textContent, "Error: refused");
  assert.equal(body.querySelector('[data-showcase-action="describe"]').disabled, false);
});

test("the settings card opens the explorer and removes its listener", (t) => {
  const { host } = mountDOM(t);
  const { remote, popup } = explorerRemote();
  const dispose = mountSettingsShowcase(host, remote, {}, { snapshot: () => ({ count: 0, latest: null }) });

  host.querySelector("button").click();
  assert.ok(popup());
  dispose();
});

test("the explorer markup declares every action the view wires", (t) => {
  const { host } = mountDOM(t);
  host.innerHTML = explorerMarkup();
  const actions = [...host.querySelectorAll("[data-showcase-action]")].map((b) => b.dataset.showcaseAction);
  assert.deepEqual(actions, ["call", "fetch", "describe", "url", "view", "log", "claim", "close"]);
  assert.equal(typeof mountExplorerView, "function");
});
