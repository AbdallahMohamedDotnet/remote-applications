import assert from "node:assert/strict";
import test from "node:test";
import { createPanelApi } from "../../../../ui/scripts/panel/api.js";

test("calls target the installation and use POST for changes", async () => {
  const calls = [];
  const api = createPanelApi({ call: async (path, options) => { calls.push([path, options]); return {}; } }, { projectId: "p1" });
  await api.hello();
  await api.permissions();
  await api.count();
  await api.reset();
  assert.deepEqual(calls, [
    ["hello", { projectId: "p1" }],
    ["permissions", { projectId: "p1" }],
    ["visits", { projectId: "p1", method: "POST" }],
    ["visits/reset", { projectId: "p1", method: "POST" }],
  ]);
});
