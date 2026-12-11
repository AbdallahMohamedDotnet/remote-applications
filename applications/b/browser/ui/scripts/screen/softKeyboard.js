// The field always holds one invisible character, so Backspace on an empty
// page field still produces an input event to forward.
const MARKER = "​";

/**
 * The phone's on-screen keyboard. A hidden text area receives what is typed
 * and forwards it to the focused field of the viewed tab.
 */
export class SoftKeyboard {
  #input;
  #button;
  #screen;
  #status;

  /**
   * @param {HTMLTextAreaElement} input The hidden text area.
   * @param {HTMLButtonElement} button The toolbar's Keyboard button.
   * @param {import("./screen.js").Screen} screen
   * @param {{ show(text: string): void }} status
   */
  constructor(input, button, screen, status) {
    this.#input = input;
    this.#button = button;
    this.#screen = screen;
    this.#status = status;
    button.onclick = () => {
      input.blur();
      this.open(input.inputMode || "text");
    };
    input.addEventListener("keydown", (event) => this.#keyDown(event));
    input.addEventListener("input", (event) => this.#typed(event));
    input.addEventListener("compositionend", () => {
      setTimeout(() => {
        if (document.activeElement === input && input.value !== MARKER) this.#flushText();
      }, 0);
    });
    input.addEventListener("blur", () => { input.value = ""; });
  }

  /** Opens the keyboard with the layout a field asks for. */
  open(mode = "text") {
    if (!this.#screen.attached) return;
    this.#input.inputMode = mode;
    this.#input.value = MARKER;
    this.#input.focus({ preventScroll: true });
    this.#input.setSelectionRange(1, 1);
  }

  /** Allows opening the keyboard once a tab is attached. */
  enable() {
    this.#button.disabled = false;
  }

  /** Closes the keyboard and disables it until the next tab is attached. */
  reset() {
    this.#input.blur();
    this.#input.inputMode = "text";
    this.#button.disabled = true;
  }

  #keyDown(event) {
    if (event.isComposing || event.keyCode === 229) return;
    if (event.key !== "Enter" && event.key !== "Backspace") return;
    event.preventDefault();
    this.#sendEditingKey(event.key, event.key === "Enter" ? 13 : 8);
  }

  #typed(event) {
    if (event.isComposing) return;
    if (event.inputType === "deleteContentBackward") this.#sendEditingKey("Backspace", 8);
    else if (event.inputType === "insertLineBreak" || event.inputType === "insertParagraph") this.#sendEditingKey("Enter", 13);
    else return this.#flushText();
    this.#rearm();
  }

  #flushText() {
    const value = this.#input.value;
    const text = value.startsWith(MARKER) ? value.slice(1) : value;
    if (text) this.#send("Input.insertText", { text });
    this.#rearm();
  }

  #rearm() {
    this.#input.value = MARKER;
    this.#input.setSelectionRange(1, 1);
  }

  #sendEditingKey(key, keyCode) {
    const params = { key, code: key, windowsVirtualKeyCode: keyCode };
    this.#send("Input.dispatchKeyEvent", {
      ...params, type: key === "Enter" ? "keyDown" : "rawKeyDown",
      ...(key === "Enter" && { text: "\r" }),
    });
    this.#send("Input.dispatchKeyEvent", { ...params, type: "keyUp" });
  }

  #send(method, params) {
    void this.#screen.call(method, params).catch(() => {
      this.#status.show("Could not send keyboard input to the page.");
    });
  }
}
