/** Maps pointer and keyboard events on the fitted canvas to the shared page. */
export class PagePointer {
  #canvas;
  #screen;
  #mac;

  constructor(canvas, screen, mac) {
    this.#canvas = canvas;
    this.#screen = screen;
    this.#mac = mac;
  }

  /** DevTools modifier bits: Alt 1, Ctrl 2, Meta 4, Shift 8. Command on a Mac acts as Ctrl. */
  modifiers(event) {
    const mac = this.#mac;
    const meta = mac ? event.metaKey : false;
    return (event.altKey ? 1 : 0) | (event.ctrlKey || meta ? 2 : 0) | (!mac && event.metaKey ? 4 : 0) | (event.shiftKey ? 8 : 0);
  }

  /** The event's position in the page's CSS pixels, with its modifiers. */
  point(event) {
    const box = this.#canvas.getBoundingClientRect();
    const viewport = this.#screen.viewport ?? box;
    return {
      x: (event.clientX - box.left) * viewport.width / box.width,
      y: (event.clientY - box.top) * viewport.height / box.height,
      modifiers: this.modifiers(event),
    };
  }
}
