const CHECK_EVERY_MS = 120;

/** Gives the canvas the mouse cursor the page shows under the pointer. */
export class PageCursor {
  #canvas;
  #screen;
  #pointer;
  #checkedAt = 0;

  constructor(canvas, screen, pointer) {
    this.#canvas = canvas;
    this.#screen = screen;
    this.#pointer = pointer;
  }

  async update(event) {
    if (Date.now() - this.#checkedAt < CHECK_EVERY_MS) return;
    this.#checkedAt = Date.now();
    const { x, y } = this.#pointer.point(event);
    try {
      const { result } = await this.#screen.call("Runtime.evaluate", {
        expression: `(() => { const node = document.elementFromPoint(${x}, ${y}); return node ? getComputedStyle(node).cursor : 'auto'; })()`,
        returnByValue: true,
      });
      const value = String(result.value);
      this.#canvas.style.cursor = /^[a-z-]+$/.test(value) && value !== "auto" ? value : "default";
    } catch { /* Page busy. */ }
  }
}
