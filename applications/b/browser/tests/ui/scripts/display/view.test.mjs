import test from "node:test";
import assert from "node:assert/strict";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { BrowserView } from "../../../../ui/scripts/display/view.js";

test("a collapsed mobile drawer keeps its keyboard controls without opening a connection", (t) => {
  const { host, resize } = mountDOM(t);
  window.matchMedia = () => ({ matches: true });
  let actions,
    attempts = 0;
  const view = new BrowserView(host, {
    url: () => {
      attempts++;
    },
    setActions: (value) => (actions = value),
  });
  resize(0, 0);
  assert.deepEqual(
    actions.map((action) => action.id),
    ["keyboard", "paste"],
  );
  actions[0].onClick();
  assert.equal(
    document.activeElement.getAttribute("aria-label"),
    "Type into the browser",
  );
  assert.equal(attempts, 0);
  view.dispose();
  assert.equal(actions, null);
  assert.equal(host.childElementCount, 0);
});
