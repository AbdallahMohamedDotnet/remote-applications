// QA's headed desktop: the same shared tabs, viewed through noVNC instead of
// the DevTools screencast. The service relays the VNC stream on /ws/desktop.
import { TabStrip } from "../view/tabStrip.js";

const TEMPLATE = `<header><div class="strip">
    <div id="rb-tabs" role="tablist" aria-label="Browser tabs"></div>
    <button class="icon" type="button" aria-label="New tab" title="New tab" disabled>
      <svg viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg>
    </button>
  </div></header><main></main><footer role="status"></footer>`;

export class DesktopView {
  #root = document.createElement("div");
  #screen;
  #message;
  #newTab;
  #context;
  #links;
  #tabStrip;
  #link;
  #desktop = undefined;
  #disposed = false;
  /** Display order; Chromium lists the most recently active tab first. */
  #order = [];

  /**
   * @param {HTMLElement} body The drawer body.
   * @param {object} context The drawer's mount context.
   * @param {import("../connection/linkFactory.js").LinkFactory} links
   */
  constructor(body, context, links) {
    this.#context = context;
    this.#links = links;
    this.#root.className = "rb";
    this.#root.innerHTML = TEMPLATE;
    body.append(this.#root);
    this.#screen = this.#root.querySelector("main");
    this.#message = this.#root.querySelector("footer");
    this.#newTab = this.#root.querySelector("button");
    this.#tabStrip = new TabStrip(this.#root.querySelector("[role=tablist]"), {
      onSelect: (id) => this.#act("showDesktopTab", id),
      onClose: (id) => this.#act("close", id),
    });
    this.#link = links.open({
      onOpen: () => this.#act("start"),
      onState: (state) => {
        if (state === "open") return;
        this.#newTab.disabled = true;
        this.#tabStrip.render([], undefined);
      },
      onTabs: (pages, down) => this.#showTabs(pages, down),
    });
    this.#newTab.onclick = () => this.#act("new");
    context.setStatus({ label: "Connecting noVNC", active: false });
    this.#connect().catch(() => {
      if (!this.#disposed) context.setStatus({ label: "Could not open noVNC", active: false });
    });
  }

  dispose() {
    this.#disposed = true;
    this.#link.close();
    this.#desktop?.disconnect();
    this.#root.remove();
  }

  async #act(action, id) {
    try {
      this.#message.textContent = "";
      await this.#link.rpc("action", { action, id });
      this.#desktop?.focus();
    } catch (error) {
      this.#message.textContent = error.message;
    }
  }

  /** Keeps the display order stable as selection moves between tabs. */
  #showTabs(pages, down) {
    this.#newTab.disabled = down;
    const byId = new Map(pages.map((page) => [page.id, page]));
    this.#order = this.#order.filter((id) => byId.has(id));
    for (const { id } of [...pages].reverse()) if (!this.#order.includes(id)) this.#order.push(id);
    this.#tabStrip.render(this.#order.map((id) => byId.get(id)), pages[0]?.id);
  }

  async #connect() {
    // noVNC is loaded only here: no other drawer needs it.
    const [{ default: RFB }, ticket] = await Promise.all([import("./qa-rfb.js"), this.#links.ticket()]);
    if (this.#disposed) return;
    const url = new URL(this.#links.socketUrl());
    url.pathname += "/desktop";
    url.searchParams.set("ticket", ticket);
    const desktop = this.#desktop = new RFB(this.#screen, url.href, { shared: true });
    desktop.scaleViewport = true;
    desktop.addEventListener("connect", () => this.#context.setStatus({ label: "noVNC", active: true }));
    desktop.addEventListener("disconnect", () => {
      if (!this.#disposed) this.#context.setStatus({ label: "Disconnected · reopen drawer", active: false });
    });
  }
}
