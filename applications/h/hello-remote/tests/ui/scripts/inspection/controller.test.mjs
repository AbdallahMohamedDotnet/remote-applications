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

test("a caller without the permission is never inspected and stays disabled", () => {
  const refresh = new EventTarget();
  refresh.disabled = false;
  const seen = [];
  const dispose = mountInspectionRefresh({
    refresh,
    isDisposed: () => false,
    allowed: false,
    load: () => { seen.push("load"); return Promise.resolve(); },
    onLoading: () => seen.push("loading"),
    onSuccess: () => seen.push("ok"),
    onFailure: () => seen.push("failed"),
    onDenied: (error) => seen.push(`denied:${error}`),
  });
  refresh.dispatchEvent(new Event("click"));
  assert.deepEqual(seen, ["denied:undefined"]);
  assert.equal(refresh.disabled, true);
  dispose();
});

test("a backend refusal denies the panel and stops further refreshes", async () => {
  const refresh = new EventTarget();
  refresh.disabled = false;
  const seen = [];
  mountInspectionRefresh({
    refresh,
    isDisposed: () => false,
    load: () => { seen.push("load"); return Promise.reject(new Error("application permission denied")); },
    onLoading: () => seen.push("loading"),
    onSuccess: () => seen.push("ok"),
    onFailure: () => seen.push("failed"),
    onDenied: () => seen.push("denied"),
  });
  await new Promise(setImmediate);
  refresh.dispatchEvent(new Event("click"));
  await new Promise(setImmediate);
  assert.deepEqual(seen, ["loading", "load", "denied"]);
  assert.equal(refresh.disabled, true);
});

test("a refusal that arrives after disposal is ignored", async () => {
  const refresh = new EventTarget();
  refresh.disabled = false;
  const seen = [];
  mountInspectionRefresh({
    refresh,
    isDisposed: () => true,
    load: () => Promise.reject(new Error("application permission denied")),
    onLoading: () => {},
    onSuccess: () => {},
    onFailure: () => seen.push("failed"),
    onDenied: () => seen.push("denied"),
  });
  await new Promise(setImmediate);
  assert.deepEqual(seen, []);
});
