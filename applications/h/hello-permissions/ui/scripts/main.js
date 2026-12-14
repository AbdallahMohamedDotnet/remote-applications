import { mountPanel } from "./panel/controller.js";

export default function activate(remote) {
  // The slot renders under both scopes. context.projectId tells a project
  // surface from the server-wide one and picks which installation answers.
  remote.ui.register(
    remote.slots.applicationsPanel,
    (host, context) => mountPanel(host, remote, context),
    { order: 10 },
  );
}
