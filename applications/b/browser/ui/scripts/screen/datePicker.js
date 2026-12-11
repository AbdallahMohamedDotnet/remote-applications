// Runs in the page: the focused date field under the point, or, after a tap,
// the keyboard layout a focused text field wants.
const FOCUSED_FIELD = (x, y, touch) => `(() => {
        let field = document.activeElement;
        while (field?.shadowRoot?.activeElement) field = field.shadowRoot.activeElement;
        if (field?.matches('input[type=date]:enabled:not([readonly])') &&
            field.contains(document.elementFromPoint(${x}, ${y}))) return field;
        if (!${touch} || !field || field.matches(':disabled, [readonly]')) return null;
        const textInput = field instanceof HTMLInputElement &&
          ['text', 'search', 'email', 'url', 'tel', 'number', 'password'].includes(field.type);
        if (!textInput && !(field instanceof HTMLTextAreaElement) && !field.isContentEditable) return null;
        return field.inputMode || ({ number: 'decimal', tel: 'tel', email: 'email', url: 'url', search: 'search' })[field.type] || 'text';
      })()`;

const READ_FIELD = `function () {
        return { value: this.value, min: this.min, max: this.max, step: this.step, open: this.matches(':open') };
      }`;

const SET_VALUE = `function (value) {
        if (!this.isConnected || !this.matches('input[type=date]:enabled:not([readonly])')) return false;
        if (this.value === value) return true;
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(this, value);
        this.dispatchEvent(new Event('input', { bubbles: true, composed: true }));
        this.dispatchEvent(new Event('change', { bubbles: true }));
        return this.value === value;
      }`;

const ESCAPE = { key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 };

/**
 * Follows a click on the page. A date field gets the drawer's own date picker,
 * since Chromium's picker is not part of the screencast. After a tap, a text
 * field opens the phone's keyboard.
 */
export class DatePicker {
  #form;
  #value;
  #canvas;
  #screen;
  #pointer;
  #keyboard;
  #status;
  /** The page's date field, as a DevTools object, while the picker is open. */
  #target = undefined;

  /**
   * @param {object} options
   * @param {HTMLFormElement} options.form The picker popover.
   * @param {HTMLInputElement} options.value Its date input.
   * @param {HTMLButtonElement} options.cancel
   * @param {HTMLCanvasElement} options.canvas
   * @param {import("./screen.js").Screen} options.screen
   * @param {import("./pagePointer.js").PagePointer} options.pointer
   * @param {import("./softKeyboard.js").SoftKeyboard} options.keyboard
   * @param {{ show(text: string): void }} options.status
   */
  constructor({ form, value, cancel, canvas, screen, pointer, keyboard, status }) {
    this.#form = form;
    this.#value = value;
    this.#canvas = canvas;
    this.#screen = screen;
    this.#pointer = pointer;
    this.#keyboard = keyboard;
    this.#status = status;
    form.addEventListener("toggle", () => {
      if (!form.matches(":popover-open")) this.close();
    });
    cancel.onclick = () => {
      this.close();
      canvas.focus();
    };
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      void this.#apply();
    });
  }

  /** Handles what a click at the event's position focused. */
  async followClick(event, { touch = false } = {}) {
    const screen = this.#screen;
    const { x, y } = this.#pointer.point(event);
    const { clientX, clientY } = event;
    const generation = screen.generation;
    let objectId;
    try {
      const { result } = await screen.call("Runtime.evaluate", { expression: FOCUSED_FIELD(x, y, touch) });
      if (typeof result.value === "string") {
        if (result.value !== "none" && this.#stillFocused(generation)) this.#keyboard.open(result.value);
        return;
      }
      objectId = result.objectId;
      if (!objectId || !this.#stillFocused(generation)) return;
      const { result: { value: field } } = await screen.call("Runtime.callFunctionOn", {
        objectId, functionDeclaration: READ_FIELD, returnByValue: true,
      });
      if (!this.#stillFocused(generation) || !field) return;
      if (field.open) {
        // Close Chromium's own picker, which the viewer cannot see.
        void screen.call("Input.dispatchKeyEvent", { type: "rawKeyDown", ...ESCAPE }).catch(() => {});
        void screen.call("Input.dispatchKeyEvent", { type: "keyUp", ...ESCAPE }).catch(() => {});
      }
      this.close();
      this.#target = { objectId, generation };
      this.#show(field, clientX, clientY);
    } catch { /* The page navigated or disconnected. */ }
    finally {
      if (objectId && generation === screen.generation && this.#target?.objectId !== objectId) {
        void screen.call("Runtime.releaseObject", { objectId }).catch(() => {});
      }
    }
  }

  /** Closes the picker and releases the page's field. */
  close() {
    const target = this.#target;
    this.#target = undefined;
    this.#form.hidePopover();
    if (target?.generation === this.#screen.generation) {
      void this.#screen.call("Runtime.releaseObject", { objectId: target.objectId }).catch(() => {});
    }
  }

  #stillFocused(generation) {
    return generation === this.#screen.generation && document.activeElement === this.#canvas;
  }

  #show(field, clientX, clientY) {
    for (const name of ["value", "min", "max", "step"]) this.#value[name] = field[name];
    this.#form.style.left = Math.max(8, Math.min(clientX, window.innerWidth - 300)) + "px";
    this.#form.style.top = Math.max(8, Math.min(clientY + 8, window.innerHeight - 64)) + "px";
    this.#form.showPopover();
    this.#value.focus();
    try { this.#value.showPicker(); } catch { /* The visible date input can also open its picker directly. */ }
  }

  async #apply() {
    const target = this.#target;
    if (!target) return;
    try {
      const { result } = await this.#screen.call("Runtime.callFunctionOn", {
        objectId: target.objectId,
        functionDeclaration: SET_VALUE,
        arguments: [{ value: this.#value.value }],
        returnByValue: true,
      });
      if (this.#target !== target) return;
      if (!result.value) throw new Error("Date rejected.");
      this.close();
      this.#canvas.focus();
    } catch {
      if (this.#target === target) {
        this.close();
        this.#status.show("Could not set the date on this page.");
      }
    }
  }
}
