import test from "node:test";
import assert from "node:assert/strict";
import { setImmediate as tick } from "node:timers/promises";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { readFile } from "node:fs/promises";
import { renderPanel } from "../../../../ui/scripts/greetings/controller.js";

test("the panel counts visits, recovers from a failed greeting and detaches its button", async (t) => {
  const { host } = mountDOM(t);
  const html = await readFile(
    new URL("../../../../ui/views/panel.html", import.meta.url),
    "utf8",
  );
  let visits = 0;
  const dispose = renderPanel(
    host,
    {
      views: { load: async () => html },
      backend: {
        available: true,
        async call(route, options) {
          if (route === "hello") return { message: "Welcome", visits: 0 };
          if (route === "visits") {
            assert.equal(options.method, "POST");
            if (++visits === 1) throw Error("offline");
            return { warning: "event delivery failed", visits: 1 };
          }
          return { name: "demo", message: "ready" };
        },
      },
    },
    { projectId: "p1" },
  );
  await tick();
  const button = host.querySelector("[data-hello-greet]");
  const message = host.querySelector("[data-hello-message]");
  assert.equal(message.textContent, "Welcome");
  button.click();
  assert.ok(button.disabled);
  await tick();
  assert.match(message.textContent, /offline/);
  assert.equal(button.disabled, false);
  button.click();
  await tick();
  assert.equal(host.querySelector("[data-hello-count]").textContent, "1");
  assert.match(message.textContent, /event delivery failed/);
  dispose();
  button.click();
  assert.equal(visits, 2);
});
