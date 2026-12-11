import { WebAddress } from "./webAddress.js";

/** The address and search field, with the viewed site's icon. */
export class AddressBar {
  #input;
  #icon;

  /**
   * @param {object} elements form, input, icon and go
   * @param {object} handlers
   * @param {() => object | undefined} handlers.selectedPage The viewed tab.
   * @param {(url: string) => void} handlers.onNavigate
   * @param {() => void} handlers.onBlur
   */
  constructor({ form, input, icon, go }, { selectedPage, onNavigate, onBlur }) {
    this.#input = input;
    this.#icon = icon;
    // While editing, the field shows the whole URL rather than the host.
    input.addEventListener("focus", () => {
      const selected = selectedPage();
      if (selected && selected.url !== "about:blank") input.value = selected.url;
      input.select();
    });
    // The first click selects the whole address. The default press-and-release
    // would place a caret or start a drag selection from wherever the pointer
    // landed, so a little pointer movement left only part of the text selected.
    input.addEventListener("mousedown", (event) => {
      if (document.activeElement === input || event.button !== 0) return;
      event.preventDefault();
      this.focus();
    });
    input.addEventListener("blur", () => onBlur());
    // Keep focus in the field so the typed text survives the click.
    go.addEventListener("mousedown", (event) => event.preventDefault());
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      const url = WebAddress.resolve(input.value);
      if (url) void onNavigate(url);
    });
  }

  /** Shows the viewed tab's host and icon, unless the field is being edited. */
  show(selected, connected) {
    const blank = !selected || selected.url === "about:blank";
    if (document.activeElement !== this.#input) this.#input.value = blank ? "" : WebAddress.host(selected.url);
    this.#icon.hidden = blank || !selected.favicon;
    if (selected?.favicon && this.#icon.getAttribute("src") !== selected.favicon) this.#icon.src = selected.favicon;
    this.#input.disabled = !connected;
  }

  focus() {
    this.#input.focus();
    this.#input.select();
  }

  /** Ready for a new tab's address. */
  clearAndFocus() {
    this.#input.value = "";
    this.#input.focus();
  }
}
