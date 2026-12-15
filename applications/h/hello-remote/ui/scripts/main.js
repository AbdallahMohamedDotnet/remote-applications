// Entry module for the Hello Remote example.
//
// The default export runs once, after sign-in, with the extension API. It adds
// controls across every extension slot plus the applications panel. Together
// they expose the complete frontend API and call this application's own Go
// backend. The host wires backend/internal/hello to the publishers in
// backend/internal/events.

import { renderPanel, sayHello, WAVE_ICON } from "./greetings/controller.js";
import { activateFrontendShowcase } from "./showcase/controller.js";

export default function activate(remote) {
  activateFrontendShowcase(remote);

  // Per-instance action. The slot renders for every installed application, so
  // `when` is what keeps this button on this application's cards.
  remote.ui.addButton(remote.slots.applicationCardActions, {
    label: "Say hello",
    title: "Call this install's Go backend",
    icon: WAVE_ICON,
    variant: "solid",
    order: -10,
    when: (context) => context.instance?.applicationId === remote.application.id,
    onClick: (context) => sayHello(remote, context),
  });

  // Scope-level panel, below the applications list. It renders under both
  // scopes; `context.projectId` is what tells a project surface from the
  // global one, and it is also what picks which install a call reaches.
  remote.ui.register(
    remote.slots.applicationsPanel,
    (host, context) => renderPanel(host, remote, context),
    { order: 10 }
  );
}
