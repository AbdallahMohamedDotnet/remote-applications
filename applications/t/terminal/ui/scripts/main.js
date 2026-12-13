import { createShellConnection } from "./shell/connection.js";
import { createShellApi } from "./shell/api.js";
import { createTerminalView } from "./terminal/view.js";
import { workspaceLocation } from "./workspace/path.js";
import { ICON } from "./drawer/config.js";
import { mountTerminal } from "./terminal/controller.js";

export default function activate(remote) {
  // Remote builds without drawers predate this application's only surface.
  if (!remote.ui.registerDrawer) return;
  // The shell belongs to the chat and runs in this project's installation.
  const reachable = (target) => Boolean(
    target.projectId && target.chatId && workspaceLocation(target.cwd) &&
      remote.backend?.instances?.some((instance) => instance.projectId === target.projectId),
  );

  remote.ui.registerDrawer({
    id: "shell",
    title: "Terminal",
    label: "Container terminal",
    icon: ICON,
    when: reachable,
    mount: (body, context) => mountTerminal(body, context, {
      reachable: reachable(context),
      createApi: () => createShellApi(remote, context.projectId),
      createView: createTerminalView,
      createConnection: createShellConnection,
    }),
  });
}
