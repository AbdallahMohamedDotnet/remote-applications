import { LinkFactory } from "./connection/linkFactory.js";
import { DesktopView } from "./desktop/desktopView.js";
import { BrowserView } from "./view/browserView.js";

const GLOBE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true">' +
  '<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/></svg>';
const COPY = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></svg>';

// The QA project that shows the headed desktop over noVNC instead of the screencast.
const QA_DESKTOP_PROJECT_ID = "fac748ef4ba2";

/** The Browser drawer beside a project's chats. */
export class BrowserDrawer {
  #remote;

  /** @param {object} remote The extension API. */
  constructor(remote) {
    this.#remote = remote;
  }

  /** Registers the drawer; returns its disposer, or nothing on hosts without drawers. */
  register() {
    if (!this.#remote.ui.registerDrawer) return undefined;
    return this.#remote.ui.registerDrawer({
      id: "browser",
      title: "Browser",
      label: "Browser",
      icon: GLOBE,
      defaultWidth: 560,
      minWidth: 320,
      when: (target) => this.#available(target),
      mount: (body, context) => this.#mount(body, context),
    });
  }

  #available(target) {
    return Boolean(target.projectId) && this.#remote.backend.available;
  }

  #mount(body, context) {
    const backend = this.#remote.backend;
    if (context.projectId === QA_DESKTOP_PROJECT_ID) {
      const desktop = new DesktopView(body, context, new LinkFactory(backend, context.projectId, context.browserDeviceId));
      return () => desktop.dispose();
    }
    const links = new LinkFactory(backend, context.projectId, context.browserDeviceId,
      (viewerId) => BrowserDrawer.#offerViewerId(context, viewerId));
    context.setStatus({ label: "Connecting", active: false });
    const view = new BrowserView(body, {
      links,
      setStatus: context.setStatus,
      projectPreviewUrl: context.projectPreviewUrl,
    });
    return () => view.dispose();
  }

  /** Lets the person hand an agent this drawer's viewer ID. */
  static #offerViewerId(context, viewerId) {
    context.setActions?.([{
      id: "copy-context",
      label: "Copy Browser viewer ID for agent",
      icon: COPY,
      onClick: () => void navigator.clipboard.writeText(viewerId),
    }]);
  }
}
