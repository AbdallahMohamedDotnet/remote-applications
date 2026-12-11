import { FrameCanvas } from "./frameCanvas.js";

// Render at the controlling viewer's density, capped at 2x.
const RENDER_DENSITY = 2;
const CAST = {
  low: { quality: 65, maxEdge: 960, density: 1 },
  sharp: { quality: 80, maxEdge: Infinity, density: RENDER_DENSITY },
};
// Acknowledgments slower than this, three times running, lower the quality;
// faster than the other, three times running, restore it.
const SLOW_LINK_MS = 450;
const FAST_LINK_MS = 180;
const LINK_SAMPLES = 3;

/**
 * @typedef {object} ScreenDelegate
 * @property {() => void} onDetaching Before the session ends: dismiss what
 *   belongs to the page.
 * @property {() => void} onDetached After it ended.
 * @property {() => void} onReady The session is attached.
 * @property {(text: string) => void} onError
 * @property {(loading: boolean) => void} onLoading
 * @property {(url: string) => void} onNavigated The main frame navigated.
 * @property {(backDisabled: boolean, forwardDisabled: boolean) => void} onHistory
 * @property {() => void} onViewportChanged The frames have a new size.
 */

/**
 * One DevTools session on the viewed tab. Chromium paints the page into
 * screencast frames sized to this pane, so its own window chrome and infobars
 * never reach the view. Overrides end with the session.
 */
export class Screen {
  /** The view's current link; replaced on every connection. */
  link = undefined;
  /** The page's size in CSS pixels, from the newest frame. */
  viewport = undefined;
  /** The pane's size and density the screencast is sized for. */
  castSize = undefined;
  /** The tab being attached or viewed. */
  id = undefined;
  attached = false;
  /** Bumped whenever the session ends; work for an older session is dropped. */
  generation = 0;
  loading = false;
  #lowBandwidth = false;
  #qualitySamples = 0;
  #resizeVersion = 0;
  #seq = 0;
  #pending = new Map();
  #stage;
  #isVisible;
  #delegate;
  #frames;

  /**
   * @param {object} options
   * @param {HTMLElement} options.stage The pane the page is fitted into.
   * @param {HTMLCanvasElement} options.canvas
   * @param {() => boolean} options.isVisible Whether the pane is shown.
   * @param {ScreenDelegate} options.delegate
   */
  constructor({ stage, canvas, isVisible, delegate }) {
    this.#stage = stage;
    this.#isVisible = isVisible;
    this.#delegate = delegate;
    this.#frames = new FrameCanvas(canvas, stage, this, () => delegate.onViewportChanged());
  }

  attach(id) {
    if (id === this.id) return;
    this.detach();
    if (!id || !this.#isVisible() || !this.link.attach(id)) return;
    this.id = id;
  }

  onAttached(id, error) {
    if (id !== this.id) return;
    if (error) {
      this.reset();
      this.#delegate.onError(error);
      return;
    }
    this.attached = true;
    this.#delegate.onReady();
    void this.call("Page.enable").catch(() => {});
    void this.call("Inspector.enable").catch(() => {});
    void this.call("Emulation.setFocusEmulationEnabled", { enabled: true }).catch(() => {});
    void this.start();
    void this.syncHistory();
  }

  /** Forgets the session without telling the service. */
  reset() {
    this.#delegate.onDetaching();
    this.generation++;
    this.id = undefined;
    this.attached = false;
    this.viewport = undefined;
    this.castSize = undefined;
    this.#frames.clear();
    this.#delegate.onDetached();
    for (const { reject } of this.#pending.values()) reject(new Error("Tab closed."));
    this.#pending.clear();
    this.#setLoading(false);
  }

  detach() {
    if (this.id) this.link?.detach();
    this.reset();
  }

  /** A new connection starts at full quality. */
  resetQuality() {
    this.#lowBandwidth = false;
    this.#qualitySamples = 0;
  }

  /** Sends one DevTools command to the viewed tab. */
  call(method, params = {}) {
    const id = ++this.#seq;
    if (!this.attached || !this.link.cdp({ id, method, params })) {
      return Promise.reject(new Error("Not connected."));
    }
    return new Promise((resolve, reject) => this.#pending.set(id, { resolve, reject }));
  }

  /** Sizes the page to the pane and (re)starts the screencast. */
  async start() {
    if (!this.attached) return;
    const generation = this.generation;
    const resizeVersion = ++this.#resizeVersion;
    const { width, height } = this.#stage.getBoundingClientRect();
    if (width < 1 || height < 1) return;
    const scale = Math.min(window.devicePixelRatio || 1, RENDER_DENSITY);
    this.castSize = { width, height, scale };
    this.#frames.fit();
    try {
      await this.call("Emulation.setDeviceMetricsOverride", {
        width: Math.round(width), height: Math.round(height), deviceScaleFactor: scale, mobile: false,
      });
      if (generation !== this.generation || resizeVersion !== this.#resizeVersion) return;
      await this.#restartCast();
    } catch { /* The session closed while resizing. */ }
  }

  async #restartCast() {
    const { quality, maxEdge, density } = CAST[this.#lowBandwidth ? "low" : "sharp"];
    if (!this.castSize) return;
    const { width, height, scale } = this.castSize;
    const pixels = Math.min(scale, maxEdge / Math.max(width, height), density);
    // Both commands travel in order on the same socket, with no round trip between them.
    await Promise.all([
      this.call("Page.stopScreencast"),
      this.call("Page.startScreencast", {
        format: "jpeg", quality,
        maxWidth: Math.max(1, Math.round(width * pixels)),
        maxHeight: Math.max(1, Math.round(height * pixels)),
      }),
    ]);
  }

  /** Switches stream quality on sustained slow or fast acknowledgments. */
  measureLink(ackMs) {
    const shouldSwitch = this.#lowBandwidth ? ackMs < FAST_LINK_MS : ackMs > SLOW_LINK_MS;
    this.#qualitySamples = shouldSwitch ? this.#qualitySamples + 1 : 0;
    if (this.#qualitySamples < LINK_SAMPLES) return;
    this.#qualitySamples = 0;
    this.#lowBandwidth = !this.#lowBandwidth;
    if (this.attached) void this.#restartCast().catch(() => {});
  }

  async syncHistory() {
    try {
      const { currentIndex, entries } = await this.call("Page.getNavigationHistory");
      this.#delegate.onHistory(currentIndex <= 0, currentIndex >= entries.length - 1);
    } catch { /* The session closed. */ }
  }

  /** Draws a screencast frame. */
  draw(bytes, viewport) {
    return this.#frames.draw(bytes, viewport);
  }

  /** The text selected in the page, or in its focused field. */
  async readSelection() {
    const { result, exceptionDetails } = await this.call("Runtime.evaluate", {
      expression: `(() => {
      const field = document.activeElement;
      if (typeof field?.selectionStart === 'number') {
        return field.value.slice(field.selectionStart, field.selectionEnd);
      }
      return String(getSelection());
    })()`,
      returnByValue: true,
    });
    if (exceptionDetails) throw new Error("Could not read the page selection.");
    return result.value;
  }

  /** Handles a reply or an event from the tab. */
  receive(message) {
    if (message.id) {
      const waiter = this.#pending.get(message.id);
      this.#pending.delete(message.id);
      if (message.error) waiter?.reject(new Error(message.error.message));
      else waiter?.resolve(message.result);
      return;
    }
    const { method, params } = message;
    if (method === "Page.frameStartedLoading" || method === "Page.frameStoppedLoading") {
      this.#setLoading(method === "Page.frameStartedLoading");
    } else if (method === "Page.loadEventFired") {
      // A navigation can replace the surface while a screencast is running.
      void this.start();
    } else if (method === "Page.frameNavigated" && !params.frame.parentId) {
      this.#delegate.onNavigated(params.frame.url);
      void this.syncHistory();
    } else if (method === "Inspector.targetCrashed") {
      this.#setLoading(false);
      this.#delegate.onError("This page crashed. Reload to try again.");
    } else if (method === "Page.navigatedWithinDocument") {
      void this.syncHistory();
    } else if (method === "Page.javascriptDialogOpening") {
      this.#answerDialog(params);
    }
  }

  #answerDialog({ type, message, defaultPrompt }) {
    const accept = type === "alert" ? (alert(message), true)
      : type === "prompt" ? prompt(message, defaultPrompt) : confirm(message);
    void this.call("Page.handleJavaScriptDialog", {
      accept: accept !== null && accept !== false,
      ...(typeof accept === "string" && { promptText: accept }),
    }).catch(() => {});
  }

  #setLoading(on) {
    this.loading = on;
    this.#delegate.onLoading(on);
  }
}
