import { workspaceLocation } from "./workspace/urls.js";
import { createFilesApi, listFiles } from "./files/api.js";
import { codeServerRunning } from "./applications/api.js";
import { createRemoteFilesApi } from "./opening/api.js";
import { createFileUrls } from "./opening/urls.js";
import { ICON } from "./drawer/config.js";
import { mountFilesDrawer } from "./files/controller.js";
import {
  createFileBrowserView,
  createFilesLayout,
} from "./files/view.js";
import { whenPaneSettled } from "./files/visibility.js";
import { createFileBrowser } from "./files/service.js";
import { createFileOpeningService } from "./opening/service.js";
import { createRootPrefetch, withPrefetchedRoot } from "./prefetch/service.js";
import { createFileBrowserState } from "./files/state.js";
import { browserNavigation } from "./opening/window.js";

export default function activate(remote) {
  const dependencies = {
    remoteFiles: createRemoteFilesApi(remote),
    codeServerRunning,
    urls: createFileUrls(window.location.origin),
    navigation: browserNavigation,
  };
  const prefetched = createRootPrefetch((projectId) => listFiles(remote, projectId));
  // The drawer reads the project's own installation, never another project's.
  const reachable = (target) =>
    Boolean(
      target.projectId &&
        target.chatId &&
        workspaceLocation(target.cwd) &&
        remote.backend.instances.some(
          (instance) => instance.projectId === target.projectId,
        ),
    );
  remote.ui.registerDrawer({
    id: "files",
    title: "Files",
    label: "Workspace files",
    icon: ICON,
    when: (target) => {
      if (!reachable(target)) return false;
      // The toggle is showing, so the drawer may open next.
      prefetched.warm(target.projectId);
      return true;
    },
    mount: (body, context) => mountFilesDrawer(body, context, {
      api: reachable(context)
        ? withPrefetchedRoot(createFilesApi(remote, context), prefetched, context.projectId)
        : null,
      createLayout: createFilesLayout,
      createBrowser: (api, changed) =>
        createFileBrowser(api, createFileBrowserState(changed), browserNavigation.download),
      createView: createFileBrowserView,
      createFileOpener: (target, onBlocked) =>
        createFileOpeningService(dependencies, target, onBlocked),
      whenSettled: whenPaneSettled,
    }),
  });
}
