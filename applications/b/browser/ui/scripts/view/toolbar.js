/** The navigation buttons, the new-tab and full-screen buttons, and the loading bar. */
export class Toolbar {
  #back;
  #forward;
  #reload;
  #newTab;
  #progress;

  /**
   * @param {object} elements
   * @param {HTMLButtonElement} elements.back
   * @param {HTMLButtonElement} elements.forward
   * @param {HTMLButtonElement} elements.reload
   * @param {HTMLButtonElement} elements.newTab
   * @param {HTMLButtonElement} elements.fullscreen
   * @param {HTMLElement} elements.progress
   * @param {HTMLElement} elements.root What full screen shows.
   * @param {object} handlers onBack, onForward, onReload, onNewTab
   * @param {{ show(text: string): void }} status
   */
  constructor({ back, forward, reload, newTab, fullscreen, progress, root }, { onBack, onForward, onReload, onNewTab }, status) {
    this.#back = back;
    this.#forward = forward;
    this.#reload = reload;
    this.#newTab = newTab;
    this.#progress = progress;
    back.onclick = () => onBack();
    forward.onclick = () => onForward();
    reload.onclick = () => onReload();
    newTab.onclick = () => onNewTab();
    fullscreen.onclick = async () => {
      try {
        if (document.fullscreenElement) await document.exitFullscreen();
        else await root.requestFullscreen();
      } catch {
        status.show("Full screen is unavailable.");
      }
    };
  }

  /** While a page loads, Reload becomes Stop. */
  setLoading(on) {
    this.#progress.hidden = !on;
    this.#reload.classList.toggle("loading", on);
    this.#reload.title = this.#reload.ariaLabel = on ? "Stop" : "Reload";
  }

  setHistory(backDisabled, forwardDisabled) {
    this.#back.disabled = backDisabled;
    this.#forward.disabled = forwardDisabled;
  }

  update({ connected, active }) {
    this.#reload.disabled = !active;
    if (!active) this.#back.disabled = this.#forward.disabled = true;
    this.#newTab.disabled = !connected;
  }

  // Keyboard shortcuts press the buttons, so a disabled one does nothing.
  back() { this.#back.click(); }
  forward() { this.#forward.click(); }
  reload() { this.#reload.click(); }
  newTab() { this.#newTab.click(); }
}
