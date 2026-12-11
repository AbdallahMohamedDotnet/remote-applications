const BUTTON_NAMES = ["left", "middle", "right"];
const TEXT_KEYS = { Enter: "\r", Tab: "\t" };
// A touch moving less than this is a tap, not a drag.
const TAP_SLOP_PX = 8;
// A mouse moving less than this between press and release is a click.
const CLICK_SLOP_PX = 5;
const DOUBLE_TAP_MS = 350;
const DOUBLE_TAP_PX = 16;
const FLING_WINDOW_MS = 80;

/**
 * A touch on the canvas: a tap becomes a click and a drag becomes wheel
 * input, with momentum when it is flung.
 */
class TouchGesture {
  id = undefined;
  #x = 0;
  #y = 0;
  #startX = 0;
  #startY = 0;
  #moved = false;
  #velocity = 0;
  #at = 0;
  #glide = 0;
  #lastTap = undefined;

  /** The input the gesture produces: a tap or a wheel step. */
  #input;

  constructor(input) {
    this.#input = input;
  }

  down(event) {
    this.stop();
    this.id = event.pointerId;
    this.#x = this.#startX = event.clientX;
    this.#y = this.#startY = event.clientY;
    this.#moved = false;
    this.#velocity = 0;
    this.#at = performance.now();
  }

  move(event) {
    if (event.pointerId !== this.id) return;
    const dx = this.#x - event.clientX;
    const dy = this.#y - event.clientY;
    if (!this.#moved && Math.hypot(event.clientX - this.#startX, event.clientY - this.#startY) < TAP_SLOP_PX) return;
    this.#moved = true;
    this.#lastTap = undefined;
    const now = performance.now();
    this.#velocity = dy / Math.max(now - this.#at, 1);
    this.#at = now;
    this.#x = event.clientX;
    this.#y = event.clientY;
    this.#input.wheel(event, dy, dx);
  }

  up(event) {
    if (event.pointerId !== this.id) return;
    this.id = undefined;
    if (!this.#moved) {
      this.#tap(event);
      return;
    }
    let velocity = performance.now() - this.#at < FLING_WINDOW_MS ? this.#velocity : 0;
    let last = performance.now();
    const coast = (time) => {
      velocity *= Math.pow(0.995, time - last);
      if (Math.abs(velocity) < 0.03) return;
      this.#input.wheel(event, velocity * (time - last));
      last = time;
      this.#glide = requestAnimationFrame(coast);
    };
    this.#glide = requestAnimationFrame(coast);
  }

  cancel(event) {
    if (event.pointerId === this.id) this.id = undefined;
  }

  /** Stops a fling's momentum. */
  stop() {
    cancelAnimationFrame(this.#glide);
  }

  #tap({ clientX, clientY }) {
    const at = performance.now();
    const last = this.#lastTap;
    const doubleTap = last && at - last.at < DOUBLE_TAP_MS && Math.hypot(clientX - last.x, clientY - last.y) < DOUBLE_TAP_PX;
    this.#lastTap = doubleTap ? undefined : { x: clientX, y: clientY, at };
    this.#input.tap({ clientX, clientY, button: 0, detail: doubleTap ? 2 : 1 }, doubleTap);
  }
}

/**
 * Forwards pointer, wheel, keyboard and clipboard input on the canvas to the
 * viewed tab, and handles the drawer's own shortcuts there.
 */
export class CanvasInput {
  #canvas;
  #screen;
  #pointer;
  #mac;
  #shortcuts;
  #onClicked;
  #onHover;
  #onLinkOpened;
  #onCopyError;
  #listeners = [];
  #touch = new TouchGesture(this);
  #primaryDown = undefined;
  #pendingMove = undefined;

  /**
   * @param {object} options
   * @param {HTMLCanvasElement} options.canvas
   * @param {{ call(method: string, params?: object): Promise<any>, readSelection(): Promise<string> }} options.screen
   * @param {{ point(event): object, modifiers(event): number }} options.pointer
   * @param {boolean} options.mac Whether Command, rather than Ctrl, is the shortcut key.
   * @param {{ focusAddress(): void, reload(): void, back(): void, forward(): void }} options.shortcuts
   * @param {(event, options?: { touch?: boolean }) => void} options.onClicked After a click or tap reached the page.
   * @param {(event) => void} options.onHover The pointer rests over the page.
   * @param {() => void} options.onLinkOpened A click that may open a link in a new tab.
   * @param {() => void} options.onCopyError
   */
  constructor({ canvas, screen, pointer, mac, shortcuts, onClicked, onHover, onLinkOpened, onCopyError }) {
    this.#canvas = canvas;
    this.#screen = screen;
    this.#pointer = pointer;
    this.#mac = mac;
    this.#shortcuts = shortcuts;
    this.#onClicked = onClicked;
    this.#onHover = onHover;
    this.#onLinkOpened = onLinkOpened;
    this.#onCopyError = onCopyError;

    this.#listen("pointercancel", (event) => this.#touch.cancel(event));
    this.#listen("pointerdown", (event) => this.#pointerDown(event));
    this.#listen("pointerup", (event) => this.#pointerUp(event));
    this.#listen("pointermove", (event) => this.#pointerMove(event));
    this.#listen("contextmenu", (event) => event.preventDefault());
    this.#listen("wheel", (event) => this.#wheelEvent(event), { passive: false });
    this.#listen("keydown", (event) => this.#keyDown(event));
    this.#listen("keyup", (event) => this.#keyUp(event));
    this.#listen("paste", (event) => this.#paste(event));
    this.#listen("compositionend", (event) => {
      if (event.data) this.#insertText(event.data);
    });
    this.#listen("keydown", (event) => this.#copy(event));
  }

  /** Stops a touch fling's momentum. */
  cancelMomentum() {
    this.#touch.stop();
  }

  dispose() {
    this.cancelMomentum();
    for (const [type, handler, options] of this.#listeners) this.#canvas.removeEventListener(type, handler, options);
    this.#listeners = [];
  }

  /** A tap from the touch gesture: a click, then whatever the page focused. */
  tap(tap, doubleTap) {
    this.#canvas.focus();
    this.#onLinkOpened();
    this.#mouse("mouseMoved", { ...tap, buttons: 0 });
    this.#mouse("mousePressed", { ...tap, buttons: 1 });
    void this.#mouse("mouseReleased", { ...tap, buttons: 0 }).then(() => this.#onClicked(tap, { touch: !doubleTap }));
  }

  /** Scrolls the page at the event's position. */
  wheel(event, deltaY, deltaX = 0) {
    void this.#screen.call("Input.dispatchMouseEvent", {
      type: "mouseWheel", ...this.#pointer.point(event), deltaX, deltaY,
    }).catch(() => {});
  }

  #listen(type, handler, options) {
    this.#canvas.addEventListener(type, handler, options);
    this.#listeners.push([type, handler, options]);
  }

  #mouse(type, event) {
    return this.#screen.call("Input.dispatchMouseEvent", {
      type, ...this.#pointer.point(event),
      button: type === "mouseMoved" ? (event.buttons & 1 ? "left" : "none") : BUTTON_NAMES[event.button] ?? "none",
      buttons: event.buttons,
      clickCount: type === "mouseMoved" ? 0 : Math.max(event.detail, 1),
    }).catch(() => {});
  }

  #pointerDown(event) {
    if (event.pointerType === "touch") return this.#touchDown(event);
    if (event.button === 2) return;
    this.#primaryDown = event.button === 0 ? { x: event.clientX, y: event.clientY } : undefined;
    this.#canvas.focus();
    this.#canvas.setPointerCapture(event.pointerId);
    this.#flushMove();
    this.#mouse("mousePressed", event);
  }

  #touchDown(event) {
    this.#canvas.setPointerCapture(event.pointerId);
    this.#touch.down(event);
  }

  #pointerUp(event) {
    if (event.pointerType === "touch") return this.#touch.up(event);
    if (event.button === 2) return;
    const down = this.#primaryDown;
    this.#primaryDown = undefined;
    const clicked = event.button === 0 && down &&
      Math.hypot(event.clientX - down.x, event.clientY - down.y) < CLICK_SLOP_PX;
    if (event.button === 1 || clicked) this.#onLinkOpened();
    this.#flushMove();
    const released = this.#mouse("mouseReleased", event);
    if (clicked && !this.#pointer.modifiers(event)) {
      void released.then(() => this.#onClicked(event));
    }
  }

  #pointerMove(event) {
    if (event.pointerType === "touch") return this.#touch.move(event);
    // Moves are sent once per frame, the latest one.
    if (!this.#pendingMove) requestAnimationFrame(() => this.#flushMove());
    this.#pendingMove = event;
  }

  #flushMove() {
    if (!this.#pendingMove) return;
    const event = this.#pendingMove;
    this.#pendingMove = undefined;
    this.#mouse("mouseMoved", event);
    if (!event.buttons) void this.#onHover(event);
  }

  #wheelEvent(event) {
    event.preventDefault();
    const unit = event.deltaMode === 1 ? 40 : event.deltaMode === 2 ? this.#canvas.clientHeight : 1;
    void this.#screen.call("Input.dispatchMouseEvent", {
      type: "mouseWheel", ...this.#pointer.point(event), deltaX: event.deltaX * unit, deltaY: event.deltaY * unit,
    }).catch(() => {});
  }

  #commandKey(event) {
    return this.#mac ? event.metaKey : event.ctrlKey;
  }

  #keyDown(event) {
    if (this.#shortcut(event)) return;
    if (this.#commandKey(event) && event.code === "KeyV") return;
    if (event.isComposing) return;
    event.preventDefault();
    this.#key("keyDown", event);
  }

  /** The browser's own shortcuts, handled by the drawer. */
  #shortcut(event) {
    if (!this.#commandKey(event)) return false;
    const action = {
      KeyL: () => this.#shortcuts.focusAddress(),
      KeyR: () => this.#shortcuts.reload(),
      BracketLeft: () => this.#shortcuts.back(),
      BracketRight: () => this.#shortcuts.forward(),
    }[event.code];
    if (!action) return false;
    event.preventDefault();
    action();
    return true;
  }

  #keyUp(event) {
    if (event.isComposing) return;
    event.preventDefault();
    this.#key("keyUp", event);
  }

  #key(type, event) {
    const command = event.ctrlKey || event.metaKey;
    const text = !command && (event.key.length === 1 ? event.key : TEXT_KEYS[event.key]);
    void this.#screen.call("Input.dispatchKeyEvent", {
      type: type === "keyDown" && !text ? "rawKeyDown" : type,
      modifiers: this.#pointer.modifiers(event),
      key: event.key,
      code: event.code,
      windowsVirtualKeyCode: event.keyCode,
      ...(type === "keyDown" && text && { text, unmodifiedText: text }),
      autoRepeat: event.repeat,
    }).catch(() => {});
  }

  #paste(event) {
    event.preventDefault();
    const text = event.clipboardData?.getData("text/plain");
    if (text) this.#insertText(text);
  }

  #insertText(text) {
    void this.#screen.call("Input.insertText", { text }).catch(() => {});
  }

  /** Copy and cut put the page's selection on the system clipboard. */
  async #copy(event) {
    if (!this.#commandKey(event) || !["KeyC", "KeyX"].includes(event.code)) return;
    try {
      const text = await this.#screen.readSelection();
      if (text) await navigator.clipboard.writeText(text);
    } catch {
      this.#onCopyError();
    }
  }
}
