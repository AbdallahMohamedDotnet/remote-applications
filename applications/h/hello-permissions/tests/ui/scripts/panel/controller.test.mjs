import assert from "node:assert/strict";
import test from "node:test";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { mountPanel } from "../../../../ui/scripts/panel/controller.js";

function deferred() {
  let resolve; let reject;
  const promise = new Promise((a, b) => { resolve = a; reject = b; });
  return { promise, resolve, reject };
}
const tick = () => new Promise((resolve) => setTimeout(resolve, 0));

function backend(permissions, extra = {}) {
  const calls = [];
  return {
    available: true,
    calls,
    call: async (path, options = {}) => {
      calls.push(`${options.method ?? "GET"} ${path}`);
      if (extra[path]) return extra[path](options);
      if (path === "hello") return { message: "Hello, a@b.c.", visits: 4 };
      if (path === "permissions") return { permissions };
      if (path === "visits") return { visits: 5 };
      return { visits: 0, warning: path === "visits/reset" ? "not persisted: x" : undefined };
    },
  };
}
const buttons = (host) => [...host.querySelectorAll("button")];

test("panel stays quiet when no installation is running", (t) => {
  const { host } = mountDOM(t);
  assert.equal(mountPanel(host, { backend: { available: false } }, {}), undefined);
  assert.equal(host.children.length, 0);
});

test("buttons follow the granted actions and the counter works", async (t) => {
  const { host } = mountDOM(t);
  const remote = { backend: backend(["use", "count-visits"]) };
  const cleanup = mountPanel(host, remote, { projectId: "" });
  assert.deepEqual(buttons(host).map((b) => b.disabled), [true, true]);
  await tick();
  const [count, reset] = buttons(host);
  assert.equal(count.disabled, false);
  assert.equal(reset.disabled, true);
  assert.match(host.textContent, /Hello, a@b.c\./);
  assert.equal(host.querySelectorAll("li").length, 4);
  assert.match(host.querySelector(".hello-permissions__action--granted").textContent, /granted/);

  count.click();
  assert.equal(buttons(host)[0].disabled, true);
  await tick();
  assert.match(host.textContent, /visits: 5/);
  assert.deepEqual(remote.backend.calls.slice(-1), ["POST visits"]);
  cleanup();
  assert.equal(host.children.length, 0);
});

test("an administrator can reset and a warning is shown", async (t) => {
  const { host } = mountDOM(t);
  mountPanel(host, { backend: backend(["reset-visits"]) }, {});
  await tick();
  buttons(host)[1].click();
  await tick();
  assert.match(host.textContent, /visits: 0/);
  assert.match(host.textContent, /Done with a warning: not persisted: x/);
});

test("a 403 from the backend is explained and buttons recover", async (t) => {
  const { host } = mountDOM(t);
  const denied = () => { throw Object.assign(new Error('requires the "count-visits" permission'), { status: 403 }); };
  mountPanel(host, { backend: backend(["count-visits"], { visits: denied }) }, {});
  await tick();
  buttons(host)[0].click();
  await tick();
  assert.match(host.querySelector("[role=status]").textContent, /Not allowed/);
  assert.equal(buttons(host)[0].disabled, false);
});

test("a failed load shows the error and keeps actions disabled", async (t) => {
  const { host } = mountDOM(t);
  const down = () => { throw new Error("offline"); };
  mountPanel(host, { backend: backend([], { hello: down }) }, {});
  await tick();
  assert.match(host.querySelector("[role=status]").textContent, /did not answer: offline/);
  assert.deepEqual(buttons(host).map((b) => b.disabled), [true, true]);
});

test("replies after cleanup are ignored and busy clicks do not repeat", async (t) => {
  const { host } = mountDOM(t);
  const gate = deferred();
  const remote = { backend: backend(["count-visits"], { hello: () => gate.promise }) };
  const cleanup = mountPanel(host, remote, {});
  cleanup();
  gate.resolve({ message: "late", visits: 9 });
  await tick();
  assert.equal(host.textContent, "");

  const slow = deferred();
  const second = mountPanel(host, { backend: backend(["count-visits"], { visits: () => slow.promise }) }, {});
  await tick();
  const [count] = buttons(host);
  count.click();
  count.click();
  slow.resolve({ visits: 1 });
  await tick();
  second();
  slow.reject(new Error("ignored"));
});
