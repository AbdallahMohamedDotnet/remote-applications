import assert from "node:assert/strict";
import test from "node:test";

import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { ACTIONS } from "../../../../ui/scripts/permissions/config.js";
import {
  actionStates,
  holds,
  isRefusal,
  refusalMessage,
} from "../../../../ui/scripts/permissions/model.js";
import { renderPermissionList } from "../../../../ui/scripts/permissions/view.js";

test("every declared action is listed and only reported ones are granted", () => {
  assert.deepEqual(ACTIONS.map((entry) => entry.action), ["project-use", "count-visits", "inspect"]);
  const states = actionStates(["project-use", "inspect", "unknown"]);
  assert.deepEqual(states.map((state) => state.granted), [true, false, true]);
  assert.equal(holds(states, "inspect"), true);
  assert.equal(holds(states, "count-visits"), false);
});

test("anything that is not a list grants nothing", () => {
  for (const value of [undefined, null, "inspect", {}]) {
    assert.equal(actionStates(value).some((state) => state.granted), false);
  }
});

test("only permission refusals are recognised", () => {
  assert.equal(isRefusal(new Error('requires the "inspect" permission')), true);
  assert.equal(isRefusal(new Error("application permission denied")), true);
  assert.equal(isRefusal("application permission denied"), true);
  assert.equal(isRefusal(new Error("the port 4031 is closed")), false);
  assert.equal(isRefusal(undefined), false);
});

test("a refusal reads Not allowed, quoting the backend or naming the action", () => {
  assert.match(refusalMessage(new Error("application permission denied"), "inspect"), /^Not allowed: application permission denied\./);
  assert.match(refusalMessage(undefined, "inspect"), /^Not allowed: requires the "inspect" permission\./);
  assert.match(refusalMessage("plain", "inspect"), /^Not allowed: plain\./);
});

test("the list renders one granted or denied row per action", (t) => {
  const { host } = mountDOM(t);
  const list = document.createElement("ul");
  host.append(list);
  renderPermissionList(list, actionStates(["project-use"]));
  assert.equal(list.querySelectorAll("li").length, 3);
  assert.equal(list.querySelectorAll(".hello-remote__action--granted").length, 1);
  assert.equal(list.querySelectorAll(".hello-remote__action--denied").length, 2);
  assert.match(list.textContent, /inspect.*not granted/);
});
