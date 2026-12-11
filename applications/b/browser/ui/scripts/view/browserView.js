// The Browser drawer's viewer. It runs inside Remote's page, so every id and
// style is prefixed, nothing listens on the document except visibility, and
// it stops streaming while its pane is closed. BrowserView composes the parts
// and owns what connects them: the link, the tab list and the actions.
import { AgentCursor } from "../screen/agentCursor.js";
import { CanvasInput } from "../screen/canvasInput.js";
import { DatePicker } from "../screen/datePicker.js";
import { PageCursor } from "../screen/pageCursor.js";
import { PagePointer } from "../screen/pagePointer.js";
import { Screen } from "../screen/screen.js";
import { SoftKeyboard } from "../screen/softKeyboard.js";
import { ActionMenu } from "./actionMenu.js";
import { AddressBar } from "./addressBar.js";
import { ClipboardPanel } from "./clipboardPanel.js";
import { PortMenu } from "./portMenu.js";
import { StatusLine } from "./statusLine.js";
import { TabSet } from "./tabSet.js";
import { TabStrip } from "./tabStrip.js";
import { TEMPLATE } from "./template.js";
import { Toolbar } from "./toolbar.js";
import { ToolsPanel } from "./toolsPanel.js";
import { ViewVisibility } from "./viewVisibility.js";

export class BrowserView {
  #host;
  #links;
  #setStatus;
  #elements;
  #status;
  #tabs = new TabSet();
  #link = undefined;
  #connected = false;
  #screen;
  #visibility;
  #keyboard;
  #datePicker;
  #agentCursor;
  #input;
  #toolbar;
  #address;
  #tabStrip;
  #tools;
  #clipboard;
  #menu;
  #ports;

  /**
   * @param {HTMLElement} host The drawer body.
   * @param {object} options
   * @param {import("../connection/linkFactory.js").LinkFactory} options.links
   * @param {(status: { label: string, active: boolean }) => void} [options.setStatus] The drawer's status line.
   * @param {(port: number) => string | undefined} [options.projectPreviewUrl] Remote's preview URL for a port.
   */
  constructor(host, { links, setStatus, projectPreviewUrl }) {
    this.#host = host;
    this.#links = links;
    this.#setStatus = setStatus;
    host.innerHTML = TEMPLATE;
    const root = host.querySelector(".rb");
    const el = (id) => root.querySelector("#rb-" + id);
    this.#elements = { blank: el("blank"), canvas: el("screen"), welcome: el("welcome"), welcomeText: el("welcome-text"), retry: el("connect") };
    const { canvas } = this.#elements;
    const stage = el("stage");
    const mac = /Mac|iPhone|iPad/.test(navigator.platform);
    const status = this.#status = new StatusLine(el("message"));

    const screen = this.#screen = new Screen({
      stage, canvas, isVisible: () => this.#visibility.visible, delegate: this.#screenDelegate(),
    });
    this.#keyboard = new SoftKeyboard(el("keyboard-input"), el("keyboard"), screen, status);
    this.#agentCursor = new AgentCursor(el("agent-cursor"), canvas, stage, screen);
    this.#visibility = new ViewVisibility(stage, {
      // A closed pane stops its live view; opening it again resumes.
      onChange: (visible) => (visible ? screen.attach(this.#tabs.active) : screen.detach()),
      onResize: () => screen.start(),
    });
    const pointer = new PagePointer(canvas, screen, mac);
    this.#datePicker = new DatePicker({
      form: el("date-picker"), value: el("date-value"), cancel: el("date-cancel"),
      canvas, screen, pointer, keyboard: this.#keyboard, status,
    });
    const pageCursor = new PageCursor(canvas, screen, pointer);
    this.#toolbar = new Toolbar({
      back: el("back"), forward: el("forward"), reload: el("reload"), newTab: el("new"),
      fullscreen: el("fullscreen"), progress: el("progress"), root,
    }, {
      onBack: () => this.#perform("back"),
      onForward: () => this.#perform("forward"),
      onReload: () => (screen.loading ? screen.call("Page.stopLoading").catch(() => {}) : this.#perform("reload")),
      onNewTab: () => this.#openNewTab(),
    }, status);
    this.#address = new AddressBar({ form: el("navigate"), input: el("address"), icon: el("site-icon"), go: el("go") }, {
      selectedPage: () => this.#tabs.selected,
      onNavigate: (url) => this.#navigate(url),
      onBlur: () => this.#render(),
    });
    this.#input = new CanvasInput({
      canvas, screen, pointer, mac,
      shortcuts: {
        focusAddress: () => this.#address.focus(),
        reload: () => this.#toolbar.reload(),
        back: () => this.#toolbar.back(),
        forward: () => this.#toolbar.forward(),
      },
      onClicked: (event, options) => this.#datePicker.followClick(event, options),
      onHover: (event) => pageCursor.update(event),
      onLinkOpened: () => this.#tabs.expectPopup(),
      onCopyError: () => status.show("Copy is unavailable in this view."),
    });
    this.#tabStrip = new TabStrip(el("tabs"), {
      onSelect: (id) => {
        this.#tabs.forgetPopup();
        this.#updateTabs([...this.#tabs.pages], id);
      },
      onClose: (id) => this.#perform("close", id),
    });
    this.#tools = new ToolsPanel({
      panel: el("panel"), dismiss: el("dismiss"), findForm: el("find-form"), query: el("query"), history: el("history-list"),
    }, { find: (text) => this.#find(text) });
    this.#clipboard = new ClipboardPanel({
      form: el("clipboard"), text: el("clipboard-text"), label: el("clipboard-label"),
      send: el("clipboard-send"), close: el("clipboard-close"),
    }, { screen, status });
    this.#elements.retry.onclick = () => this.#connect();
    this.#menu = new ActionMenu(el("menu"), {
      reconnect: () => this.#connect(),
      copy: () => this.#clipboard.copySelection(),
      paste: () => this.#clipboard.showPaste(),
      find: () => this.#tools.showFind(),
      capture: () => this.#capture(),
      history: () => this.#showHistory(),
    }, { onOpened: () => this.#ports.close() });
    this.#ports = new PortMenu(el("ports"), el("port-list"), {
      ports: () => this.#rpc("ports"),
      currentUrl: () => this.#tabs.selected?.url ?? "",
      previewUrl: (port) => projectPreviewUrl?.(port),
      open: (url) => this.#openInTab(url),
      onOpened: () => this.#menu.close(),
    });
    root.addEventListener("keydown", (event) => this.#keyDown(event));
    this.#render();
    this.#connect();
  }

  dispose() {
    this.#connected = false;
    this.#link.close();
    this.#visibility.dispose();
    this.#screen.detach();
    this.#input.dispose();
    this.#host.replaceChildren();
  }

  /** How the screen's session reaches the rest of the drawer. */
  #screenDelegate() {
    return {
      onDetaching: () => {
        this.#datePicker.close();
        this.#keyboard.reset();
      },
      onDetached: () => {
        this.#input.cancelMomentum();
        this.#agentCursor.hide();
      },
      onReady: () => {
        this.#keyboard.enable();
        this.#status.clear();
      },
      onError: (text) => this.#status.show(text),
      onLoading: (on) => this.#toolbar.setLoading(on),
      onNavigated: (url) => {
        this.#datePicker.close();
        this.#tabs.navigated(this.#screen.id, url);
        this.#render();
      },
      onHistory: (backDisabled, forwardDisabled) => this.#toolbar.setHistory(backDisabled, forwardDisabled),
      onViewportChanged: () => this.#agentCursor.hide(),
    };
  }

  // ---- Connection ----------------------------------------------------------

  #connect() {
    this.#link?.close();
    this.#link = this.#links.open({
      onState: (state, error) => this.#linkState(state, error),
      onOpen: () => void this.#startBrowser(this.#link),
      onTabs: (current, down) => this.#tabsPushed(current, down),
      onAttached: (id, error) => this.#screen.onAttached(id, error),
      onDetached: (id) => {
        if (id === this.#screen.id) this.#screen.reset();
      },
      onCdp: (event) => {
        if (this.#screen.attached) this.#screen.receive(event);
      },
      onFrame: (bytes, viewport) => {
        if (this.#screen.attached) void this.#screen.draw(bytes, viewport);
      },
      onLink: (ackMs) => this.#screen.measureLink(ackMs),
      onAgentCursor: (event) => this.#agentCursor.move(event),
    });
    this.#screen.link = this.#link;
  }

  #linkState(state, error) {
    if (state === "open") return;
    this.#connected = false;
    this.#tabs.invalidate();
    this.#screen.reset();
    this.#screen.resetQuality();
    if (state === "error") this.#showConnection("Reconnecting", error.message, true);
    else if (state === "reconnecting") this.#showConnection("Reconnecting", "Reconnecting to the browser…", true);
    else this.#showConnection("Connecting", "Connecting to the browser…");
  }

  async #startBrowser(connection) {
    try {
      await connection.rpc("action", { action: "start" });
      const current = await connection.rpc("tabs");
      if (connection !== this.#link || !connection.open) return;
      this.#connected = true;
      this.#updateTabs(current);
      this.#showConnection("Connected", "");
      if (!this.#tabs.pages.length) await this.#perform("new");
    } catch (error) {
      if (connection !== this.#link || !connection.open) return;
      this.#showConnection("Not connected", error.message, true);
    }
  }

  #tabsPushed(current, down) {
    if (!this.#connected) return;
    if (!down) {
      this.#updateTabs(current);
      return;
    }
    this.#connected = false;
    this.#screen.reset();
    this.#showConnection("Not connected", "Chromium is offline.", true);
  }

  #showConnection(label, detail, retry = false) {
    const { welcome, welcomeText, retry: retryButton } = this.#elements;
    this.#setStatus?.({ label, active: this.#connected });
    welcome.hidden = this.#connected;
    welcomeText.textContent = detail;
    retryButton.hidden = !retry;
    this.#render();
  }

  #rpc(name, args) {
    return this.#link.rpc(name, args);
  }

  // ---- Tabs ----------------------------------------------------------------

  async #refresh(selected) {
    const version = this.#tabs.beginRefresh();
    const current = await this.#rpc("tabs");
    if (this.#tabs.isLatest(version)) this.#updateTabs(current, selected);
    else if (selected) this.#updateTabs([...this.#tabs.pages], selected);
  }

  #updateTabs(current, selected) {
    if (!this.#connected) return;
    const changed = this.#tabs.update(current, selected);
    this.#screen.attach(this.#tabs.active);
    if (changed) this.#render();
  }

  #render() {
    const { pages, active, selected } = this.#tabs;
    const { blank, canvas } = this.#elements;
    const connected = this.#connected;
    this.#tabStrip.render(pages, active);
    this.#address.show(selected, connected);
    blank.hidden = !connected || !(!selected || selected.url === "about:blank");
    canvas.hidden = !connected || !selected;
    this.#toolbar.update({ connected, active: Boolean(active) });
    this.#menu.update(Boolean(active));
  }

  // ---- Actions -------------------------------------------------------------

  /** Runs a service action on a tab; failures are shown, not thrown. */
  async #perform(action, id = this.#tabs.active, value) {
    try {
      const result = await this.#rpc("action", { action, id, value });
      this.#status.clear();
      if (action === "new") {
        this.#tabs.forgetPopup();
        await this.#refresh(result.id);
      } else if (action === "close") await this.#refresh();
      return result;
    } catch (error) {
      this.#status.show(error.message);
    }
  }

  async #openNewTab() {
    if (await this.#perform("new")) this.#address.clearAndFocus();
  }

  /** Navigates the viewed tab, opening one when there is none. */
  async #navigate(url) {
    const id = this.#tabs.active ?? (await this.#perform("new"))?.id;
    if (!id) return;
    this.#elements.canvas.focus();
    await this.#perform("navigate", id, url);
  }

  /** Opens a URL, in the viewed tab only when it is empty. */
  async #openInTab(url) {
    const current = this.#tabs.selected?.url;
    const reusable = this.#tabs.active && (!current || current === "about:blank");
    const id = reusable ? this.#tabs.active : (await this.#perform("new"))?.id;
    if (id) await this.#perform("navigate", id, url);
  }

  async #find(text) {
    const found = await this.#perform("find", this.#tabs.active, text);
    if (found && !found.result?.value) this.#status.show("No match on this page.");
  }

  async #showHistory() {
    const result = await this.#perform("history");
    if (result) this.#tools.showHistory(result.entries);
  }

  /** Downloads a PNG of the viewed tab. */
  async #capture() {
    const result = await this.#perform("screenshot");
    if (!result?.data) return;
    const bytes = Uint8Array.from(atob(result.data), (char) => char.charCodeAt(0));
    const href = URL.createObjectURL(new Blob([bytes], { type: "image/png" }));
    const download = document.createElement("a");
    download.href = href;
    download.download = "browser.png";
    download.click();
    setTimeout(() => URL.revokeObjectURL(href), 1000);
  }

  #keyDown(event) {
    if (event.altKey && !event.ctrlKey && !event.metaKey && this.#connected) {
      if (event.code === "KeyL") {
        event.preventDefault();
        this.#address.focus();
      }
      if (event.code === "KeyT") {
        event.preventDefault();
        this.#toolbar.newTab();
      }
    }
    if (event.key === "Escape") {
      this.#menu.close();
      this.#ports.close();
      this.#tools.hide();
    }
  }
}
