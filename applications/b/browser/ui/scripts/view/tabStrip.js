import { WebAddress } from "./webAddress.js";

const GLOBE = '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/></svg>';
const CLOSE = '<svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6 6 18"/></svg>';

/** One tab's row: its icon, title button and close button. */
class TabRow {
  row = document.createElement("div");
  #title = document.createElement("button");
  #close = document.createElement("button");
  #favicon = "";

  constructor(id, { onSelect, onClose }) {
    this.#title.type = "button";
    this.#title.role = "tab";
    this.#title.className = "title";
    this.#title.onclick = () => onSelect(id);
    this.#close.type = "button";
    this.#close.className = "icon close";
    this.#close.innerHTML = CLOSE;
    this.#close.onclick = () => onClose(id);
    this.row.append(TabRow.#icon(""), this.#title, this.#close);
  }

  show(page, selected) {
    this.row.className = selected ? "tab active" : "tab";
    this.#title.ariaSelected = String(selected);
    const title = page.url === "about:blank" ? "New tab" : page.title || WebAddress.host(page.url);
    if (this.#title.textContent !== title) {
      this.#title.textContent = title;
      this.#title.title = title;
      this.#close.ariaLabel = "Close " + title;
    }
    const favicon = page.favicon || "";
    if (this.#favicon !== favicon) {
      this.#favicon = favicon;
      this.row.firstElementChild.replaceWith(TabRow.#icon(favicon));
    }
  }

  static #icon(favicon) {
    if (favicon) {
      const image = document.createElement("img");
      image.src = favicon;
      image.alt = "";
      image.onerror = () => image.replaceWith(TabRow.#icon(""));
      return image;
    }
    const dot = document.createElement("span");
    dot.className = "dot";
    dot.innerHTML = GLOBE;
    return dot;
  }
}

/** The row of tabs above the toolbar. */
export class TabStrip {
  #list;
  #handlers;
  #rows = new Map();

  /**
   * @param {HTMLElement} list The tablist element.
   * @param {{ onSelect(id: string): void, onClose(id: string): void }} handlers
   */
  constructor(list, handlers) {
    this.#list = list;
    this.#handlers = handlers;
  }

  render(pages, active) {
    const current = new Set(pages.map((page) => page.id));
    for (const [id, entry] of this.#rows) {
      if (current.has(id)) continue;
      entry.row.remove();
      this.#rows.delete(id);
    }
    // Keep buttons mounted during focus changes and tab updates. Replacing a
    // pressed button before pointerup prevents the browser from firing click.
    let next = this.#list.firstElementChild;
    for (const page of pages) {
      let entry = this.#rows.get(page.id);
      if (!entry) {
        entry = new TabRow(page.id, this.#handlers);
        this.#rows.set(page.id, entry);
      }
      entry.show(page, page.id === active);
      if (entry.row !== next) this.#list.insertBefore(entry.row, next);
      next = entry.row.nextElementSibling;
    }
  }
}
