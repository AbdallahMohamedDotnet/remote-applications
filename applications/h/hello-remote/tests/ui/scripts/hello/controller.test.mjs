import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { mountHelloPanel, openHelloPopup } from "../../../../ui/scripts/hello/controller.js";

const PANEL = readFileSync(new URL("../../../../ui/views/panel.html", import.meta.url), "utf8");
const settle = () => new Promise(setImmediate);

function fakeRemote(handlers, { available = true } = {}) {
  const calls = [];
  return {
    calls,
    backend: {
      available,
      call: (path, options) => {
        calls.push([path, options]);
        return handlers[path](options);
      },
    },
    views: { load: () => Promise.resolve(PANEL) },
    ui: { openPopup: (popup) => popup.mount(document.createElement("div")) },
  };
}

const facts = {
  name: "c1", hostname: "h", operatingSystem: "Ubuntu", kernel: "Linux", architecture: "x",
  cpuCount: 2, memoryTotalBytes: 2 * 1024 ** 3, uptimeSeconds: 60,
};
const service = {
  service: "hello-remote", version: "v", provisionedVersion: "1", externalPort: 1, internalPort: 2,
  message: "ok",
};

test("the panel shows the greeting, counts a visit and calls the project's install", async (t) => {
  const { host } = mountDOM(t);
  const remote = fakeRemote({
    hello: () => Promise.resolve({ message: "Hello, a@b.c.", visits: 1 }),
    visits: () => Promise.resolve({ visits: 2 }),
    container: () => Promise.resolve(facts),
    service: () => Promise.resolve(service),
  });

  const dispose = mountHelloPanel(host, remote, { projectId: "p1" });
  await settle();
  assert.equal(host.querySelector("[data-hello-message]").textContent, "Hello, a@b.c.");
  assert.equal(host.querySelector("[data-hello-count]").textContent, "1");

  host.querySelector("[data-hello-greet]").click();
  assert.equal(host.querySelector("[data-hello-greet]").disabled, true);
  await settle();
  assert.equal(host.querySelector("[data-hello-count]").textContent, "2");
  assert.equal(host.querySelector("[data-hello-greet]").disabled, false);
  assert.deepEqual(remote.calls.find(([path]) => path === "visits"), [
    "visits",
    { projectId: "p1", method: "POST" },
  ]);

  dispose();
  host.querySelector("[data-hello-greet]").click();
  assert.equal(remote.calls.filter(([path]) => path === "visits").length, 1);
});

test("the panel reports a counted visit's warning and a failing backend", async (t) => {
  const { host } = mountDOM(t);
  let fail = false;
  const remote = fakeRemote({
    hello: () => Promise.resolve({ message: "Hi", visits: 0 }),
    visits: () => fail
      ? Promise.reject(new Error("down"))
      : Promise.resolve({ visits: 1, warning: "not persisted: no data directory" }),
    container: () => Promise.resolve(facts),
    service: () => Promise.resolve(service),
  });

  mountHelloPanel(host, remote, {});
  await settle();
  host.querySelector("[data-hello-greet]").click();
  await settle();
  assert.equal(
    host.querySelector("[data-hello-message]").textContent,
    "Greeting counted with a warning: not persisted: no data directory",
  );
  fail = true;
  host.querySelector("[data-hello-greet]").click();
  await settle();
  assert.equal(host.querySelector("[data-hello-message]").textContent, "The backend did not answer: down");
});

test("the panel stays quiet when no install is running or after disposal", async (t) => {
  const { host } = mountDOM(t);
  const idle = fakeRemote({}, { available: false });
  assert.equal(mountHelloPanel(host, idle, {}), undefined);
  assert.equal(host.innerHTML, "");

  const remote = fakeRemote({
    hello: () => Promise.resolve({ message: "late" }),
    container: () => Promise.resolve(facts),
    service: () => Promise.resolve(service),
  });
  mountHelloPanel(host, remote, {})();
  await settle();
  assert.equal(host.innerHTML, "");
  assert.deepEqual(remote.calls, []);
});

test("the greeting popup shows the reply or the failure", async (t) => {
  mountDOM(t);
  let reply = Promise.resolve({ message: "Hello, x.", scope: "project" });
  const remote = fakeRemote({ hello: () => reply });
  let body;
  remote.ui.openPopup = (popup) => {
    body = document.createElement("div");
    popup.mount(body);
  };

  openHelloPopup(remote, { projectId: "p1" });
  assert.equal(body.textContent, "Calling the backend…");
  await settle();
  assert.equal(body.querySelector(".hello-remote__reply").textContent, "Hello, x.");
  assert.match(body.querySelector(".hello-remote__note").textContent, /^project install/);
  assert.deepEqual(remote.calls, [["hello", { projectId: "p1" }]]);

  reply = Promise.reject(new Error("nope"));
  openHelloPopup(remote, {});
  await settle();
  assert.equal(body.textContent, "The backend did not answer: nope");
});
