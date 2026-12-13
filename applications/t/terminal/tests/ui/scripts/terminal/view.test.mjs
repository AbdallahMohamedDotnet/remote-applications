import test from "node:test";
import assert from "node:assert/strict";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { createTerminalView } from "../../../../ui/scripts/terminal/view.js";

test("collapsing before layout settles cancels terminal initialization", async (t) => {
  const { host, resize } = mountDOM(t);
  const visibility = [];
  const view = createTerminalView(host, {
    onVisible: (value) => visibility.push(value),
  });
  view.write("old session");
  view.reset();
  view.notice("reconnecting");
  resize(800, 600);
  resize(0, 0);
  await new Promise(requestAnimationFrame);
  assert.deepEqual(visibility, [true, false]);
  assert.deepEqual(view.size(), {});
  assert.equal(host.querySelector(".xterm"), null);
  view.dispose();
  resize(800, 600);
  assert.deepEqual(visibility, [true, false]);
  assert.equal(host.childElementCount, 0);
});
