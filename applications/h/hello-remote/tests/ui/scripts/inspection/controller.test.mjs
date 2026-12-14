import assert from "node:assert/strict";
import test from "node:test";

import { mountInspectionRefresh } from "../../../../ui/scripts/inspection/controller.js";

test("refreshing reloads, and cleanup removes the listener", async () => {
  const refresh = new EventTarget();
  refresh.disabled = false;
  const seen = [];
  const dispose = mountInspectionRefresh({
    refresh,
    isDisposed: () => false,
    load: () => Promise.resolve(seen.length),
    onLoading: () => seen.push("loading"),
    onSuccess: (value) => seen.push(`ok:${value}`),
    onFailure: () => seen.push("failed"),
  });
  await new Promise(setImmediate);
  refresh.dispatchEvent(new Event("click"));
  await new Promise(setImmediate);
  assert.deepEqual(seen, ["loading", "ok:1", "loading", "ok:3"]);

  dispose();
  refresh.dispatchEvent(new Event("click"));
  assert.equal(seen.length, 4);
});
