import { createHistoryApi, hasRepositories } from "./history/api.js";
import { ICON } from "./history/config.js";
import { mountHistoryDrawer } from "./history/controller.js";
import { createHistoryView } from "./history/view.js";
import { whenShown } from "./history/visibility.js";
import { createHistorySession } from "./history/service.js";
import { createRepositoryAvailability } from "./repositories/service.js";
import { reachable } from "./workspace/path.js";

export default function activate(remote) {
  if (!remote.ui.registerDrawer) return;
  // A host without refreshVisibility cannot reveal the toggle once a
  // repository is found, so there it shows whenever the drawer could work.
  const refreshVisibility =
    typeof remote.ui.refreshVisibility === "function"
      ? () => remote.ui.refreshVisibility()
      : null;
  const availability = createRepositoryAvailability({
    check: (projectId) => hasRepositories(createHistoryApi(remote, projectId)),
    changed: () => refreshVisibility?.(),
  });

  remote.ui.registerDrawer({
    id: "history",
    title: "History",
    label: "Git history",
    icon: ICON,
    defaultWidth: 820,
    when: (target) =>
      reachable(remote, target) &&
      (!refreshVisibility || availability.visible(target.projectId)),
    mount: (body, context) =>
      mountHistoryDrawer(body, context, {
        api: reachable(remote, context)
          ? createHistoryApi(remote, context.projectId)
          : null,
        createSession: createHistorySession,
        createView: createHistoryView,
        whenShown,
      }),
  });

  // The agent may have just created or cloned a repository.
  remote.events.on("chat.run.finished", (event) => {
    if (reachable(remote, event)) availability.runFinished(event.projectId);
  });
}
