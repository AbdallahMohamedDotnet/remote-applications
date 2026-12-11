// Menu items that act on the viewed tab.
const TAB_ITEMS = ["find", "capture", "history", "copy", "paste"];

/** The toolbar's "…" menu. */
export class ActionMenu {
  #details;
  #items = new Map();

  /**
   * @param {HTMLDetailsElement} details
   * @param {Record<string, () => void>} actions One per item, by its id without `rb-`.
   * @param {{ onOpened(): void }} handlers
   */
  constructor(details, actions, { onOpened }) {
    this.#details = details;
    for (const [name, action] of Object.entries(actions)) {
      const item = details.querySelector("#rb-" + name);
      item.onclick = () => action();
      this.#items.set(name, item);
    }
    for (const item of details.querySelectorAll("button")) item.addEventListener("click", () => this.close());
    details.addEventListener("toggle", () => {
      if (details.open) onOpened();
    });
  }

  update(active) {
    for (const name of TAB_ITEMS) this.#items.get(name).disabled = !active;
  }

  close() {
    this.#details.open = false;
  }
}
