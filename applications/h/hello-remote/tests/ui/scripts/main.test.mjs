import assert from "node:assert/strict";
import test from "node:test";
import activate from "../../../ui/scripts/main.js";

test("the greeting action targets its own installation and ignores late replies", async () => {
  const calls = [];
  let action, panel, popup, resolve;
  const response = new Promise((done) => { resolve = done; });
  activate({
    application: { id: "hello-remote" },
    slots: { applicationsPanel: "applications" },
    events: { on() {} },
    ui: {
      addIconButton() {},
      addButton(slot, options) {
        if (options.label === "Say hello") action = options;
      },
      register(slot, render) {
        if (slot === "applications") panel = render;
      },
      openPopup(options) { popup = options; },
    },
    backend: {
      available: false,
      call(...args) {
        calls.push(args);
        return response;
      },
    },
  });

  const context = { instance: { applicationId: "hello-remote" }, projectId: "p1" };
  assert.equal(action.when(context), true);
  assert.equal(action.when({ instance: { applicationId: "other" } }), false);
  assert.equal(panel({}, context), undefined);
  assert.deepEqual(calls, []);

  action.onClick(context);
  const body = {};
  const close = popup.mount(body);
  assert.deepEqual(calls, [["hello", { projectId: "p1" }]]);
  close();
  body.textContent = "another popup";
  resolve({ message: "late reply" });
  await new Promise(setImmediate);
  assert.deepEqual(body, { textContent: "another popup" });
});
