import assert from "node:assert/strict";
import test from "node:test";

import { activateFrontendShowcase } from "../../../../ui/scripts/showcase/controller.js";
import {
  backendSummary,
  contextSummary,
  installSummary,
} from "../../../../ui/scripts/showcase/format.js";

test("registers a control in every frontend extension slot", () => {
  const iconSlots = [];
  const buttonSlots = [];
  const panelSlots = [];
  const events = [];
  const slots = {
    sidebarHeaderActions: "sidebar.header.actions",
    sidebarSearchActions: "sidebar.search.actions",
    projectRowActions: "sidebar.project.actions",
    chatHeaderActions: "chat.header.actions",
    composerActions: "chat.composer.actions",
    applicationCardActions: "applications.card.actions",
    applicationsPanel: "applications.panel",
    projectSettingsPanel: "project.settings.panel",
  };
  activateFrontendShowcase({
    slots,
    application: { id: "hello-remote" },
    ui: {
      addIconButton: (slot) => iconSlots.push(slot),
      addButton: (slot) => buttonSlots.push(slot),
      register: (slot) => panelSlots.push(slot),
    },
    events: { on: (name) => events.push(name) },
  });

  assert.deepEqual(iconSlots, [
    slots.sidebarHeaderActions,
    slots.sidebarSearchActions,
    slots.projectRowActions,
    slots.chatHeaderActions,
    slots.composerActions,
  ]);
  assert.deepEqual(buttonSlots, [slots.applicationCardActions]);
  assert.deepEqual(panelSlots, [slots.projectSettingsPanel]);
  assert.deepEqual(events, ["upload.completed"]);
  // applicationsPanel is the full greeting/container panel registered by
  // main.js; together these registrations cover all eight current slots.
});

test("summarizes install visibility and slot context", () => {
  assert.equal(
    installSummary({ global: true, projectIds: ["p1"] }),
    "global, project p1"
  );
  assert.equal(
    contextSummary({ projectName: "Demo", chatId: "c1", cwd: "/workspace/demo" }),
    "project: Demo · chat: c1 · cwd: /workspace/demo"
  );
  assert.equal(contextSummary({}), "no optional fields");
});

test("summarizes backend instances", () => {
  assert.equal(backendSummary({ available: false, instances: [] }), "unavailable");
  assert.equal(
    backendSummary({ available: true, instances: [{}, {}] }),
    "2 running instances"
  );
  assert.equal(backendSummary({ available: true, instances: [{}] }), "1 running instance");
});
