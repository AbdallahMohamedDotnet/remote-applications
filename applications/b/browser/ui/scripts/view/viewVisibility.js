// Resizes settle for this long before the screencast is resized.
const RESIZE_SETTLE_MS = 120;

/**
 * Whether the pane is shown. A closed drawer has zero width and a hidden
 * browser tab is not visible; nothing streams then.
 */
export class ViewVisibility {
  #stage;
  #onChange;
  #onResize;
  #visible = !document.hidden;
  #observer;
  #timer = undefined;
  #visibilityChanged = () => this.#check();

  /**
   * @param {HTMLElement} stage
   * @param {{ onChange(visible: boolean): void, onResize(): void }} handlers
   */
  constructor(stage, { onChange, onResize }) {
    this.#stage = stage;
    this.#onChange = onChange;
    this.#onResize = onResize;
    this.#observer = new ResizeObserver(() => this.#resized());
    this.#observer.observe(stage);
    document.addEventListener("visibilitychange", this.#visibilityChanged);
  }

  get visible() {
    return this.#visible;
  }

  dispose() {
    clearTimeout(this.#timer);
    this.#observer.disconnect();
    document.removeEventListener("visibilitychange", this.#visibilityChanged);
  }

  #shown() {
    const { width, height } = this.#stage.getBoundingClientRect();
    return width >= 1 && height >= 1 && !document.hidden;
  }

  /** Reports a change of visibility; returns whether there was one. */
  #check() {
    const shown = this.#shown();
    if (shown === this.#visible) return false;
    this.#visible = shown;
    this.#onChange(shown);
    return true;
  }

  #resized() {
    if (this.#check()) return;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => this.#onResize(), RESIZE_SETTLE_MS);
  }
}
