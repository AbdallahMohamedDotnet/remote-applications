/**
 * Copy and paste on a phone, where the page's selection and the system
 * clipboard cannot be reached directly: the text is shown in a field the
 * person copies from or pastes into.
 */
export class ClipboardPanel {
  #form;
  #text;
  #label;
  #send;
  #screen;
  #status;
  /** The session the panel was opened for; a paste goes nowhere else. */
  #generation = undefined;

  /**
   * @param {object} elements form, text, label, send and close
   * @param {object} owners
   * @param {import("../screen/screen.js").Screen} owners.screen
   * @param {{ show(text: string): void }} owners.status
   */
  constructor({ form, text, label, send, close }, { screen, status }) {
    this.#form = form;
    this.#text = text;
    this.#label = label;
    this.#send = send;
    this.#screen = screen;
    this.#status = status;
    close.onclick = () => form.hidePopover();
    form.addEventListener("toggle", () => {
      if (!form.matches(":popover-open")) text.value = "";
    });
    form.onsubmit = (event) => {
      event.preventDefault();
      void this.#paste();
    };
  }

  /** Shows the page's selected text to copy. */
  async copySelection() {
    const generation = this.#screen.generation;
    try {
      const text = await this.#screen.readSelection();
      if (generation !== this.#screen.generation) return;
      if (text) this.#show(true, text);
      else this.#status.show("Select text on the page first. Double-tap to select a word.");
    } catch {
      this.#status.show("Could not read the selected text.");
    }
  }

  /** Opens a field to paste text into the page from. */
  showPaste() {
    this.#show(false);
  }

  #show(copy, value = "") {
    this.#generation = this.#screen.generation;
    this.#text.readOnly = copy;
    this.#text.value = value;
    this.#label.textContent = copy ? "Touch and hold the text, then choose Copy." : "Touch and hold the field, then choose Paste.";
    this.#send.hidden = copy;
    this.#form.showPopover();
    this.#text.focus();
    if (copy) this.#text.select();
  }

  async #paste() {
    if (this.#text.readOnly || !this.#text.value) return;
    if (this.#generation !== this.#screen.generation) {
      this.#form.hidePopover();
      this.#status.show("The viewed tab changed. Open Paste text again.");
      return;
    }
    this.#send.disabled = true;
    try {
      await this.#screen.call("Input.insertText", { text: this.#text.value });
      this.#form.hidePopover();
    } catch {
      this.#status.show("Could not paste into this page.");
    } finally {
      this.#send.disabled = false;
    }
  }
}
