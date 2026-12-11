// How long after a click in the drawer a new tab its page opened is followed.
const POPUP_WINDOW_MS = 3000;

/**
 * The shared tabs as this drawer shows them: which one it views, and a stable
 * order. Chromium lists tabs by recent use; the strip keeps the order they
 * opened in.
 */
export class TabSet {
  /** The tabs in display order. */
  pages = [];
  /** The ID of the tab this drawer views. */
  active = undefined;
  #order = [];
  #popup = undefined;
  #version = 0;

  get selected() {
    return this.pages.find((page) => page.id === this.active);
  }

  /**
   * A click in the drawer may open a new tab. Follow it only when it was
   * opened by this drawer's tab, soon after.
   */
  expectPopup(now = Date.now()) {
    this.#popup = { opener: this.active, until: now + POPUP_WINDOW_MS };
  }

  forgetPopup() {
    this.#popup = undefined;
  }

  /** Starts a tab list request; only the latest one may apply its answer. */
  beginRefresh() {
    return ++this.#version;
  }

  isLatest(version) {
    return version === this.#version;
  }

  /** Makes every request already started stale. */
  invalidate() {
    ++this.#version;
  }

  /** Records a navigation of a tab before the next tab list arrives. */
  navigated(id, url) {
    const page = this.pages.find((item) => item.id === id);
    if (page) page.url = url;
  }

  /**
   * Applies a tab list, viewing `selected` when given, otherwise the tab
   * already viewed, a popup this drawer opened, or the first tab. Returns
   * whether anything the drawer shows changed. `current` is sorted in place.
   */
  update(current, selected, now = Date.now()) {
    this.invalidate();
    const previous = this.active;
    const popupFrom = this.#popup;
    if (popupFrom && now < popupFrom.until && this.active === popupFrom.opener) {
      const popup = current.find((page) => page.openerId === popupFrom.opener &&
        !this.pages.some((existing) => existing.id === page.id));
      if (popup) {
        selected ??= popup.id;
        this.#popup = undefined;
      }
    }
    this.active = [selected, previous].find((id) => current.some((page) => page.id === id)) ?? current[0]?.id;
    this.#order = this.#order.filter((id) => current.some((page) => page.id === id));
    for (const page of [...current].reverse()) if (!this.#order.includes(page.id)) this.#order.push(page.id);
    current.sort((a, b) => this.#order.indexOf(a.id) - this.#order.indexOf(b.id));
    if (this.active === previous && JSON.stringify(this.pages) === JSON.stringify(current)) return false;
    this.pages = current;
    return true;
  }
}
