/** The drawer's footer line: the result of the last action, or an error. */
export class StatusLine {
  #element;

  constructor(element) {
    this.#element = element;
  }

  show(text) {
    this.#element.textContent = text;
  }

  clear() {
    this.#element.textContent = "";
  }
}
