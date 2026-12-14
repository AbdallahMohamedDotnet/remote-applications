import assert from "node:assert/strict";
import test from "node:test";

import activate from "../../../ui/scripts/main.js";

test("registers the card action, the applications panel and the showcase", () => {
  const buttons = [];
  const panels = [];
  const slots = {
    applicationCardActions: "applications.card.actions",
    applicationsPanel: "applications.panel",
    projectSettingsPanel: "project.settings.panel",
  };
  activate({
    slots,
    application: { id: "hello-remote" },
    ui: {
      addIconButton: () => {},
      addButton: (slot, options) => buttons.push([slot, options]),
      register: (slot, render, options) => panels.push([slot, render, options]),
    },
    events: { on: () => {} },
  });

  const hello = buttons.find(([, options]) => options.label === "Say hello");
  assert.equal(hello[0], slots.applicationCardActions);
  assert.equal(hello[1].when({ instance: { applicationId: "hello-remote" } }), true);
  assert.equal(hello[1].when({ instance: { applicationId: "other" } }), false);
  const panel = panels.find(([slot]) => slot === slots.applicationsPanel);
  assert.equal(panel[2].order, 10);
});
