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
const ALL = { permissions: ["use", "count-visits", "inspect"] };
const service = {
  service: "hello-remote", version: "v", provisionedVersion: "1", externalPort: 1, internalPort: 2,
  message: "ok",
};

test("the panel shows the greeting, counts a visit and calls the project's install", async (t) => {
  const { host } = mountDOM(t);
  const remote = fakeRemote({
    hello: () => Promise.resolve({ message: "Hello, a@b.c.", visits: 1 }),
    permissions: () => Promise.resolve(ALL),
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
    permissions: () => Promise.resolve(ALL),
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
    permissions: () => Promise.resolve(ALL),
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

const paths = (remote) => remote.calls.map(([path, options]) => `${options?.method ?? "GET"} ${path}`);

function remoteWith(permissions, extra = {}) {
  return fakeRemote({
    hello: () => Promise.resolve({ message: "Hello, a@b.c.", visits: 3 }),
    permissions: () => Promise.resolve({ permissions }),
    visits: () => Promise.resolve({ visits: 4 }),
    container: () => Promise.resolve(facts),
    service: () => Promise.resolve(service),
    ...extra,
  });
}

test("the panel lists the granted actions and enables every control when all are held", async (t) => {
  const { host } = mountDOM(t);
  mountHelloPanel(host, remoteWith(["use", "count-visits", "inspect"]), { projectId: "p1" });
  await settle();

  const items = [...host.querySelectorAll("[data-hello-permissions] li")];
  assert.deepEqual(items.map((item) => item.textContent.match(/granted$|not granted$/)[0]), [
    "granted", "granted", "granted",
  ]);
  assert.equal(host.querySelector("[data-hello-greet]").disabled, false);
  assert.equal(host.querySelector("[data-container-refresh]").disabled, false);
  assert.equal(host.querySelector("[data-service-refresh]").disabled, false);
});

test("without count-visits the greet control is disabled and never counts", async (t) => {
  const { host } = mountDOM(t);
  const remote = remoteWith(["use", "inspect"]);
  mountHelloPanel(host, remote, { projectId: "p1" });
  await settle();

  const greet = host.querySelector("[data-hello-greet]");
  assert.equal(greet.disabled, true);
  assert.match(host.querySelector("[data-hello-permissions]").textContent, /count-visits.*not granted/);
  assert.equal(host.querySelector("[data-container-refresh]").disabled, false);
  greet.click();
  await settle();
  assert.equal(paths(remote).includes("POST visits"), false);
});

test("without inspect nothing is inspected, the refresh controls stay disabled and say Not allowed", async (t) => {
  const { host } = mountDOM(t);
  const remote = remoteWith(["use", "count-visits"]);
  mountHelloPanel(host, remote, { projectId: "p1" });
  await settle();

  assert.equal(paths(remote).some((call) => call.endsWith("container") || call.endsWith("service")), false);
  for (const name of ["container", "service"]) {
    assert.equal(host.querySelector(`[data-${name}-refresh]`).disabled, true);
    assert.match(host.querySelector(`[data-${name}-status]`).textContent, /^Not allowed: requires the "inspect" permission/);
    host.querySelector(`[data-${name}-refresh]`).click();
  }
  await settle();
  assert.equal(paths(remote).some((call) => call.endsWith("container") || call.endsWith("service")), false);
  assert.equal(host.querySelector("[data-hello-greet]").disabled, false);
});

test("a refused count shows Not allowed, disables the control and re-reads the grants", async (t) => {
  const { host } = mountDOM(t);
  let granted = ["use", "count-visits", "inspect"];
  const remote = remoteWith(granted, {
    permissions: () => Promise.resolve({ permissions: granted }),
    visits: () => {
      granted = ["use", "inspect"];
      return Promise.reject(new Error('requires the "count-visits" permission'));
    },
  });
  mountHelloPanel(host, remote, { projectId: "p1" });
  await settle();
  host.querySelector("[data-hello-greet]").click();
  await settle();

  assert.match(host.querySelector("[data-hello-message]").textContent, /^Not allowed: requires the "count-visits"/);
  assert.equal(host.querySelector("[data-hello-greet]").disabled, true);
  assert.match(host.querySelector("[data-hello-permissions]").textContent, /count-visits.*not granted/);
  assert.equal(paths(remote).filter((call) => call === "GET permissions").length, 2);
});

test("a refused inspection stops refreshing instead of retrying", async (t) => {
  const { host } = mountDOM(t);
  const remote = remoteWith(["use", "inspect"], {
    container: () => Promise.reject(new Error("application permission denied")),
  });
  mountHelloPanel(host, remote, { projectId: "p1" });
  await settle();

  assert.match(host.querySelector("[data-container-status]").textContent, /^Not allowed: application permission denied/);
  assert.equal(host.querySelector("[data-container-refresh]").disabled, true);
  host.querySelector("[data-container-refresh]").click();
  await settle();
  assert.equal(paths(remote).filter((call) => call === "GET container").length, 1);
  assert.equal(host.querySelector("[data-service-refresh]").disabled, false);
});

test("an unreadable permission list leaves the gated controls off and is reported", async (t) => {
  const { host } = mountDOM(t);
  const remote = remoteWith([], { permissions: () => Promise.reject(new Error("down")) });
  mountHelloPanel(host, remote, {});
  await settle();

  assert.equal(host.querySelector("[data-hello-greet]").disabled, true);
  assert.equal(host.querySelector("[data-container-refresh]").disabled, true);
  assert.equal(paths(remote).some((call) => call.endsWith("container")), false);
});

test("disposal before the grants arrive mounts nothing", async (t) => {
  const { host } = mountDOM(t);
  const remote = remoteWith(["use", "count-visits", "inspect"]);
  const dispose = mountHelloPanel(host, remote, {});
  await Promise.resolve();
  await Promise.resolve();
  dispose();
  await settle();
  assert.equal(paths(remote).some((call) => call.endsWith("container") || call.endsWith("service")), false);
});

test("the greeting popup does not count a visit", async (t) => {
  mountDOM(t);
  const remote = fakeRemote({ hello: () => Promise.resolve({ message: "Hi", scope: "project" }) });
  openHelloPopup(remote, { projectId: "p1" });
  await settle();
  assert.deepEqual(paths(remote), ["GET hello"]);
});

const DENIED = () => Promise.reject(new Error("application permission denied"));

test("Remote's gate refusal on hello shows Not allowed in the panel and the popup", async (t) => {
  const { host } = mountDOM(t);
  mountHelloPanel(host, remoteWith(["use"], { hello: DENIED }), { projectId: "p1" });
  await settle();
  assert.match(host.querySelector("[data-hello-message]").textContent, /^Not allowed: application permission denied/);

  const remote = fakeRemote({ hello: DENIED });
  let body;
  remote.ui.openPopup = (popup) => {
    body = document.createElement("div");
    popup.mount(body);
  };
  openHelloPopup(remote, {});
  await settle();
  assert.match(body.textContent, /^Not allowed: application permission denied/);
});

test("a refused permission read shows Not allowed and mounts denied sections", async (t) => {
  const { host } = mountDOM(t);
  const remote = remoteWith([], { permissions: DENIED });
  mountHelloPanel(host, remote, {});
  await settle();
  assert.match(host.querySelector("[data-hello-message]").textContent, /^Not allowed/);
  assert.equal(host.querySelector("[data-container-refresh]").disabled, true);
  assert.equal(paths(remote).some((call) => call.endsWith("container")), false);
});

test("a re-read after a refused count keeps the Not allowed message", async (t) => {
  const { host } = mountDOM(t);
  let reads = 0;
  const remote = remoteWith([], {
    permissions: () => (reads++ === 0
      ? Promise.resolve({ permissions: ["count-visits"] })
      : Promise.reject(new Error("application permission denied"))),
    visits: () => Promise.reject(new Error('requires the "count-visits" permission')),
  });
  mountHelloPanel(host, remote, {});
  await settle();
  host.querySelector("[data-hello-greet]").click();
  await settle();
  assert.match(host.querySelector("[data-hello-message]").textContent, /^Not allowed: requires the "count-visits"/);
});

test("a non-refusal permission failure is reported and does not read as a denial", async (t) => {
  const { host } = mountDOM(t);
  const remote = remoteWith([], { permissions: () => Promise.reject(new Error("502 bad gateway")) });
  mountHelloPanel(host, remote, {});
  await settle();
  assert.equal(host.querySelector("[data-hello-message]").textContent, "The backend did not answer: 502 bad gateway");
  assert.equal(host.querySelector("[data-hello-permissions]").children.length, 0);
  assert.equal(host.querySelector("[data-container-status]").textContent, "Inspecting the container…");
  assert.equal(paths(remote).some((call) => call.endsWith("container") || call.endsWith("service")), false);
});
