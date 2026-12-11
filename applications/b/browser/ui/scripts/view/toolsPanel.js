/** The side panel with find-in-page and the tab's history. */
export class ToolsPanel {
  #panel;
  #findForm;
  #query;
  #history;

  /**
   * @param {object} elements panel, dismiss, findForm, query and history
   * @param {{ find(text: string): void }} handlers
   */
  constructor({ panel, dismiss, findForm, query, history }, { find }) {
    this.#panel = panel;
    this.#findForm = findForm;
    this.#query = query;
    this.#history = history;
    dismiss.onclick = () => this.hide();
    findForm.onsubmit = (event) => {
      event.preventDefault();
      void find(query.value);
    };
  }

  showFind() {
    this.#show(this.#findForm);
    this.#query.focus();
  }

  /** Lists navigation history entries, newest first. */
  showHistory(entries) {
    const title = document.createElement("strong");
    title.textContent = "Tab history";
    const items = [...entries].reverse().map((entry) => {
      const item = document.createElement("p");
      item.textContent = entry.title || entry.url;
      item.title = entry.url;
      return item;
    });
    this.#history.replaceChildren(title, ...items);
    this.#show(this.#history);
  }

  hide() {
    this.#show(undefined);
  }

  #show(section) {
    this.#panel.hidden = !section;
    this.#findForm.hidden = section !== this.#findForm;
    this.#history.hidden = section !== this.#history;
  }
}
