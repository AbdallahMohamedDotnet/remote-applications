/**
 * The canvas the screencast is drawn on, fitted into the pane. Only the
 * newest frame is decoded; frames that arrive while one is decoding replace
 * each other instead of queueing behind it.
 */
export class FrameCanvas {
  #canvas;
  #stage;
  #screen;
  #onViewportChanged;
  #next = undefined;
  #decoding = false;

  constructor(canvas, stage, screen, onViewportChanged) {
    this.#canvas = canvas;
    this.#stage = stage;
    this.#screen = screen;
    this.#onViewportChanged = onViewportChanged;
  }

  /** Scales the canvas to fit the pane, keeping the page's aspect ratio. */
  fit() {
    const { width, height } = this.#screen.viewport ?? this.#screen.castSize;
    const scale = Math.min(this.#stage.clientWidth / width, this.#stage.clientHeight / height);
    this.#canvas.style.width = `${width * scale}px`;
    this.#canvas.style.height = `${height * scale}px`;
  }

  clear() {
    this.#canvas.width = this.#canvas.height = 1;
  }

  async draw(data, viewport) {
    const screen = this.#screen;
    if (viewport && viewport.tab !== screen.id) return;
    this.#next = { data, viewport, generation: screen.generation };
    if (this.#decoding) return;
    this.#decoding = true;
    while (this.#next) {
      const frame = this.#next;
      this.#next = undefined;
      try {
        const image = await createImageBitmap(new Blob([frame.data], { type: "image/jpeg" }));
        if (frame.generation === screen.generation) this.#paint(image, frame.viewport ?? screen.castSize);
        image.close();
      } catch { /* A truncated frame; the next one replaces it. */ }
    }
    this.#decoding = false;
  }

  #paint(image, viewport) {
    const canvas = this.#canvas;
    if (viewport !== this.#screen.viewport) {
      this.#screen.viewport = viewport;
      this.#onViewportChanged();
      this.fit();
    }
    if (canvas.width !== image.width) canvas.width = image.width;
    if (canvas.height !== image.height) canvas.height = image.height;
    canvas.getContext("2d").drawImage(image, 0, 0);
  }
}
