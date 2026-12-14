import test from "node:test";
import assert from "node:assert/strict";
import { setImmediate as tick } from "node:timers/promises";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { InstructionsPanel } from "../../../../ui/scripts/instructions/view.js";

test("load, save and reset the project's instructions", async (t) => {
  const { host } = mountDOM(t);
  const calls = [];
  const dispose = new InstructionsPanel({
    async exchange(request) {
      calls.push(request);
      return {
        text: request?.text ?? "current",
        defaults: "original",
        custom: request?.text !== "original",
      };
    },
  }).mount(host);
  const text = host.querySelector("textarea");
  const save = host.querySelector("[data-save]");
  assert.ok(save.disabled);
  await tick();
  assert.equal(text.value, "current");
  text.value = "revised";
  save.click();
  assert.ok(text.disabled);
  await tick();
  host.querySelector("[data-defaults]").click();
  assert.equal(text.value, "original");
  save.click();
  await tick();
  assert.deepEqual(calls, [
    undefined,
    { text: "revised" },
    { text: "original" },
  ]);
  assert.match(
    host.querySelector("[role=status]").textContent,
    /default rules/,
  );
  dispose();
});

test("a failed load keeps the empty form locked", async (t) => {
  const { host } = mountDOM(t);
  const dispose = new InstructionsPanel({
    async exchange() {
      throw Error("offline");
    },
  }).mount(host);
  await tick();
  assert.match(host.textContent, /offline/);
  assert.ok(host.querySelector("[data-save]").disabled);
  dispose();
});
