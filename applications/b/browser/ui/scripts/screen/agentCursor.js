const VISIBLE_MS = 4000;

/** Shows where an agent clicked. Only explicit agent input is displayed. */
export class AgentCursor {
  #element;
  #canvas;
  #stage;
  #screen;
  #timer = undefined;

  constructor(element, canvas, stage, screen) {
    this.#element = element;
    this.#canvas = canvas;
    this.#stage = stage;
    this.#screen = screen;
  }

  /** Places the cursor at a point in page CSS pixels. */
  move({ type, x, y }) {
    const viewport = this.#screen.viewport;
    if (!viewport || !Number.isFinite(x) || !Number.isFinite(y)) return;
    const element = this.#element;
    const box = this.#canvas.getBoundingClientRect();
    const stageBox = this.#stage.getBoundingClientRect();
    element.hidden = false;
    element.style.transform = `translate(${box.left - stageBox.left + x * box.width / viewport.width}px, ${box.top - stageBox.top + y * box.height / viewport.height}px)`;
    if (type === "down") {
      // Restart the click animation.
      element.classList.remove("click");
      void element.offsetWidth;
      element.classList.add("click");
    }
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => this.hide(), VISIBLE_MS);
  }

  hide() {
    clearTimeout(this.#timer);
    this.#element.hidden = true;
  }
}
