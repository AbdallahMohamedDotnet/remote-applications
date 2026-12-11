/** The menu of web servers listening in the project container. */
export class PortMenu {
  #details;
  #list;
  #source;

  /**
   * @param {HTMLDetailsElement} details
   * @param {HTMLElement} list
   * @param {object} source
   * @param {() => Promise<{ port: number, name: string }[]>} source.ports
   * @param {() => string} source.currentUrl The viewed tab's URL.
   * @param {(port: number) => string | undefined} source.previewUrl Remote's preview URL for a port, if any.
   * @param {(url: string) => void} source.open Opens a server.
   * @param {() => void} source.onOpened
   */
  constructor(details, list, source) {
    this.#details = details;
    this.#list = list;
    this.#source = source;
    details.addEventListener("toggle", () => {
      if (!details.open) return;
      source.onOpened();
      void this.load();
    });
  }

  close() {
    this.#details.open = false;
  }

  async load() {
    this.#say("Looking for web servers…");
    try {
      const found = await this.#source.ports();
      const current = this.#source.currentUrl();
      const items = found.map((server) => this.#item(server, current));
      if (items.length) this.#list.replaceChildren(...items);
      else this.#say("No web servers found.");
    } catch {
      this.#say("Could not list ports.");
    }
  }

  #item({ port, name }, current) {
    const item = document.createElement("button");
    const targetUrl = this.#source.previewUrl(port) ?? `http://localhost:${port}/`;
    item.role = "menuitemradio";
    item.textContent = `${name} · :${port}`;
    item.setAttribute("aria-checked", PortMenu.#shows(current, targetUrl, port));
    item.onclick = () => {
      this.close();
      void this.#source.open(targetUrl);
    };
    return item;
  }

  /** Whether the viewed tab already shows this server. */
  static #shows(current, targetUrl, port) {
    return Boolean(current && (new URL(current).origin === new URL(targetUrl).origin ||
      (/^https?:\/\/(localhost|127\.0\.0\.1):/.test(current) && new URL(current).port === String(port))));
  }

  #say(text) {
    this.#list.replaceChildren(Object.assign(document.createElement("p"), { textContent: text }));
  }
}
