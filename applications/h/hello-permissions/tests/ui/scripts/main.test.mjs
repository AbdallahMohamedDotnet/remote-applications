import assert from "node:assert/strict";
import test from "node:test";
import activate from "../../../ui/scripts/main.js";

test("activation registers the applications panel", () => {
  const registered = [];
  const remote = {
    backend: { available: false },
    slots: { applicationsPanel: "applicationsPanel" },
    ui: { register: (slot, render, options) => registered.push({ slot, render, options }) },
  };
  activate(remote);
  assert.equal(registered.length, 1);
  assert.equal(registered[0].slot, "applicationsPanel");
  assert.equal(registered[0].render({}, { projectId: "" }), undefined);
});
