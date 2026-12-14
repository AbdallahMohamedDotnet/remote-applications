import assert from "node:assert/strict";
import test from "node:test";
import { actionStates, canCount, canReset, friendlyError, visitsLabel } from "../../../../ui/scripts/panel/model.js";

test("all four declared actions are listed with their granted state", () => {
  const states = actionStates(["use", "count-visits"]);
  assert.deepEqual(states.map((s) => [s.action, s.granted]), [
    ["use", true], ["host-use", false], ["count-visits", true], ["reset-visits", false],
  ]);
  assert.equal(canCount(states), true);
  assert.equal(canReset(states), false);
});

test("a missing or malformed permission list grants nothing", () => {
  for (const value of [undefined, null, "use", []]) {
    const states = actionStates(value);
    assert.equal(states.some((s) => s.granted), false);
    assert.equal(canCount(states) || canReset(states), false);
  }
});

test("a refusal is explained and other failures name the backend", () => {
  assert.match(friendlyError(Object.assign(new Error("x"), { status: 403 })), /Not allowed/);
  assert.match(friendlyError(new Error('requires the "reset-visits" permission')), /Ask an administrator/);
  assert.match(friendlyError(new Error("offline")), /did not answer: offline/);
  assert.match(friendlyError(undefined), /did not answer/);
});

test("visits label shows unknown until a count arrives", () => {
  assert.equal(visitsLabel(3), "3");
  assert.equal(visitsLabel(undefined), "unknown");
});
