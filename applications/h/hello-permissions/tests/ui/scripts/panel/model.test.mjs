import assert from "node:assert/strict";
import test from "node:test";
import { actionStates, canCount, canReset, friendlyError, visitsLabel } from "../../../../ui/scripts/panel/model.js";

test("all four declared actions are listed with their granted state", () => {
  const states = actionStates(["host-use", "count-visits"], "global");
  assert.deepEqual(states.map((s) => [s.action, s.applicable, s.granted]), [
    ["use", false, false], ["host-use", true, true], ["count-visits", true, true], ["reset-visits", true, false],
  ]);
  assert.equal(canCount(states), true);
  assert.equal(canReset(states), false);
});

test("a project installation only applies the project action", () => {
  const states = actionStates(["use", "count-visits"], "project");
  assert.deepEqual(states.map((s) => [s.action, s.applicable, s.granted]), [
    ["use", true, true], ["host-use", false, false], ["count-visits", false, false], ["reset-visits", false, false],
  ]);
  assert.equal(canCount(states), false);
});

test("a missing or malformed permission list grants nothing", () => {
  for (const value of [undefined, null, "use", []]) {
    const states = actionStates(value, "global");
    assert.equal(states.some((s) => s.granted), false);
    assert.equal(canCount(states) || canReset(states), false);
  }
});

test("a refusal is explained and other failures name the backend", () => {
  assert.match(friendlyError(new Error("application permission denied")), /Not allowed/);
  assert.match(friendlyError(new Error('requires the "reset-visits" permission')), /Ask an administrator/);
  assert.match(friendlyError(new Error("offline")), /did not answer: offline/);
  assert.match(friendlyError(undefined), /did not answer/);
});

test("visits label shows unknown until a count arrives", () => {
  assert.equal(visitsLabel(3), "3");
  assert.equal(visitsLabel(undefined), "unknown");
});
