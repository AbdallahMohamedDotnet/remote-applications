import test from "node:test";
import assert from "node:assert/strict";
import { setImmediate as tick } from "node:timers/promises";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { mountSettingsShowcase } from "../../../../ui/scripts/explorer/controller.js";
import { createUploadTracker } from "../../../../ui/scripts/uploads/state.js";

test("the API explorer routes calls to the selected project and aborts work on close", async (t) => {
  const { host } = mountDOM(t);
  const uploads = createUploadTracker();
  const calls = [];
  let closed = false;
  const remote = {
    apiVersion: 1,
    application: { name: "Hello Remote", id: "hello-remote", version: "1" },
    install: { global: false, projectIds: ["demo"] },
    backend: {
      available: true,
      instances: [{}],
      async call(route, options) {
        calls.push([route, options]);
        return { reply: "received" };
      },
      async fetch() {
        return Response.json({ message: "hello" });
      },
      async describe() {
        throw Error("unavailable");
      },
      url: () => "/api/hello",
    },
    assets: { url: (path) => "/static/" + path },
    views: {
      url: (name) => "/views/" + name,
      load: async () => "<p>Hello</p>",
    },
    ui: {
      openPopup({ html, mount }) {
        const body = document.createElement("section");
        body.innerHTML = html;
        host.append(body);
        const dispose = mount(body);
        return {
          body,
          close() {
            closed = true;
            dispose();
            body.remove();
          },
        };
      },
    },
  };
  const cleanup = mountSettingsShowcase(
    host,
    remote,
    { projectId: "demo", slot: "settings" },
    uploads,
  );
  const launch = host.querySelector("button");
  launch.click();
  const action = (name) =>
    host.querySelector('[data-showcase-action="' + name + '"]').click();
  const output = host.querySelector("[data-showcase-output]");
  assert.equal(
    host.querySelector("[data-showcase-install]").textContent,
    "project demo",
  );
  action("call");
  await tick();
  assert.equal(calls[0][0], "echo");
  assert.equal(calls[0][1].projectId, "demo");
  assert.deepEqual(JSON.parse(output.textContent), { reply: "received" });
  action("fetch");
  await tick();
  assert.equal(JSON.parse(output.textContent).body.message, "hello");
  action("describe");
  await tick();
  assert.equal(output.textContent, "Error: unavailable");
  action("url");
  await tick();
  assert.equal(JSON.parse(output.textContent).backend, "/api/hello");
  action("view");
  await tick();
  assert.equal(JSON.parse(output.textContent).preview, "<p>Hello</p>");
  action("claim");
  assert.ok(uploads.snapshot().claimNext);
  action("close");
  assert.ok(closed);
  assert.ok(calls[0][1].signal.aborted);
  cleanup();
  launch.click();
  assert.equal(host.querySelector("[data-showcase-output]"), null);
});
