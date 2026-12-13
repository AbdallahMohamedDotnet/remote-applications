import { socketUrl, InstructionsApi } from "./socketApi.js";
import settings from "../config.json" with { type: "json" };
import { BrowserView } from "./browserView.js";
import { InstructionsPanel } from "./instructionsPanel.js";

const GLOBE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true">' +
  '<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/></svg>';

/**
 * Browser in Remote's interface: the drawer beside a project's chats, and the
 * rules for agents on the project's settings page.
 */
export class BrowserExtension {
  #remote;

  /** @param {object} remote The extension API. */
  constructor(remote) {
    this.#remote = remote;
  }

  /** Registers both; returns their disposer, or nothing on hosts without either. */
  register() {
    const { ui, slots } = this.#remote;
    const disposers = [];
    if (ui.registerDrawer) disposers.push(this.#registerDrawer());
    if (ui.register && slots?.projectSettingsPanel) disposers.push(this.#registerSettings());
    if (!disposers.length) return undefined;
    return () => disposers.forEach((dispose) => dispose());
  }

  // Remote's socket relay serves project installs, so both show in projects
  // that have Browser installed.
  #inProject(projectId) {
    return Boolean(projectId) && (this.#remote.install?.projectIds?.includes(projectId) ?? true);
  }

  #socket(projectId, path) {
    return () => socketUrl(this.#remote.application.id, projectId, window.location.origin, fetch, path);
  }

  #registerDrawer() {
    return this.#remote.ui.registerDrawer({
      id: "browser",
      title: "Browser",
      label: "Browser",
      icon: GLOBE,
      defaultWidth: settings.drawer.defaultWidth,
      minWidth: settings.drawer.minWidth,
      when: (target) => this.#inProject(target.projectId),
      mount: (body, context) => {
        const view = new BrowserView(body, {
          url: this.#socket(context.projectId, "ws"),
          setStatus: context.setStatus,
          setActions: context.setActions,
        });
        return () => view.dispose();
      },
    });
  }

  #registerSettings() {
    const { ui, slots } = this.#remote;
    return ui.register(
      slots.projectSettingsPanel,
      (host, context) => new InstructionsPanel(new InstructionsApi(this.#socket(context.projectId, "instructions"))).mount(host),
      { when: (context) => context.scope === "project" && this.#inProject(context.projectId) },
    );
  }
}
