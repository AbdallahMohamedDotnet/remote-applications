// The project's headed Chrome in the drawer, shown and driven over VNC with
// noVNC. Everything on screen is Chrome's own window, and a person's input
// reaches it as real keyboard and mouse events. On a phone, a swipe scrolls,
// a tap clicks and the keyboard button opens the on-screen keyboard.

import settings from "../config.json" with { type: "json" };
import { KeyboardInput } from "./keyboardInput.js";
import { TouchInput } from "./touchInput.js";

// X keysyms for the paste shortcut.
const CONTROL_L = 0xffe3;
const KEY_V = 0x0076;

const KEYBOARD = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="2" y="6" width="20" height="12" rx="2"/><path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M7 14h10"/></svg>';
const PASTE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="8" y="2" width="8" height="4" rx="1"/><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/></svg>';

export class BrowserView {
  #host;
  #screen;
  #url;
  #setStatus;
  #setActions;
  #rfb;
  #connecting = false;
  #failures = 0;
  #retryTimer;
  #visible = false;
  #disposed = false;
  #observer;
  #touch;
  #keyboard;
  #visibilityChanged = () => this.#checkVisible();

  /**
   * @param {HTMLElement} host The drawer body.
   * @param {object} options
   * @param {() => Promise<string>} options.url A fresh display socket URL.
   * @param {(status: { label: string, active: boolean } | null) => void} [options.setStatus]
   * @param {(actions: object[] | null) => void} [options.setActions]
   */
  constructor(host, { url, setStatus, setActions }) {
    this.#host = host;
    this.#url = url;
    this.#setStatus = setStatus;
    this.#setActions = setActions;
    const root = document.createElement("div");
    root.style.cssText = "position: relative; height: 100%; overflow: hidden;";
    this.#screen = document.createElement("div");
    this.#screen.style.cssText = "height: 100%;";
    root.append(this.#screen);
    host.replaceChildren(root);
    this.#touch = new TouchInput(this.#screen);
    this.#keyboard = new KeyboardInput(root, () => this.#rfb);
    const actions = [{ id: "paste", label: "Paste into the browser", icon: PASTE, onClick: () => void this.#paste() }];
    if (window.matchMedia?.("(any-pointer: coarse)").matches) {
      actions.unshift({ id: "keyboard", label: "Keyboard", icon: KEYBOARD, onClick: () => this.#keyboard.toggle() });
    }
    setActions?.(actions);
    // A closed drawer has no size. Disconnect then, so the browser can stop
    // when nobody uses it.
    this.#observer = new ResizeObserver(this.#visibilityChanged);
    this.#observer.observe(this.#screen);
    document.addEventListener("visibilitychange", this.#visibilityChanged);
    this.#checkVisible();
  }

  dispose() {
    this.#disposed = true;
    this.#observer.disconnect();
    document.removeEventListener("visibilitychange", this.#visibilityChanged);
    this.#touch.dispose();
    this.#keyboard.dispose();
    this.#disconnect();
    this.#setActions?.(null);
    this.#host.replaceChildren();
  }

  #checkVisible() {
    const { width, height } = this.#screen.getBoundingClientRect();
    const visible = width >= 1 && height >= 1 && !document.hidden;
    if (visible === this.#visible) return;
    this.#visible = visible;
    if (visible) void this.#connect();
    else this.#disconnect();
  }

  async #connect() {
    if (this.#disposed || !this.#visible || this.#rfb || this.#connecting) return;
    this.#connecting = true;
    this.#status(this.#failures ? "Reconnecting" : "Connecting", false);
    try {
      // Loaded on first use, so Remote's page does not carry noVNC until then.
      const [{ default: RFB }, url] = await Promise.all([import("./vendor/novnc/rfb.js"), this.#url()]);
      if (this.#disposed || !this.#visible) return;
      const rfb = new RFB(this.#screen, url, { shared: true });
      // display.resizeToDrawer: the display takes this drawer's size, for
      // everyone and for agents too. display.scaleToFit: drawers of another
      // size see it scaled to fit.
      rfb.resizeSession = settings.display.resizeToDrawer;
      rfb.scaleViewport = settings.display.scaleToFit;
      rfb.focusOnClick = !this.#keyboard.open;
      rfb.addEventListener("connect", () => {
        this.#failures = 0;
        this.#status("Connected", true);
      });
      rfb.addEventListener("disconnect", () => {
        if (this.#rfb !== rfb) return;
        this.#rfb = undefined;
        this.#retry();
      });
      // Text copied in Chrome reaches this device's clipboard when allowed.
      rfb.addEventListener("clipboard", (event) => void navigator.clipboard?.writeText(event.detail.text).catch(() => {}));
      this.#rfb = rfb;
    } catch {
      this.#retry();
    } finally {
      this.#connecting = false;
    }
  }

  #retry() {
    if (this.#disposed || !this.#visible) return;
    this.#failures++;
    this.#status("Reconnecting", false);
    const { firstDelayMs, maxDelayMs } = settings.reconnect;
    this.#retryTimer = setTimeout(() => void this.#connect(), Math.min(firstDelayMs * 2 ** (this.#failures - 1), maxDelayMs));
  }

  #disconnect() {
    clearTimeout(this.#retryTimer);
    const rfb = this.#rfb;
    this.#rfb = undefined;
    rfb?.disconnect();
  }

  /** Pastes this device's clipboard into the focused field in Chrome. */
  async #paste() {
    const rfb = this.#rfb;
    if (!rfb) return;
    let text;
    try {
      text = await navigator.clipboard.readText();
    } catch {
      this.#status("Allow clipboard access to paste", true);
      return;
    }
    if (!text || rfb !== this.#rfb) return;
    rfb.clipboardPasteFrom(text);
    rfb.sendKey(CONTROL_L, "ControlLeft", true);
    rfb.sendKey(KEY_V, "KeyV");
    rfb.sendKey(CONTROL_L, "ControlLeft", false);
    if (!this.#keyboard.open) rfb.focus();
  }

  #status(label, active) {
    this.#setStatus?.({ label, active });
  }
}
