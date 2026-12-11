// The drawer's markup. It lives inside Remote's page, so every id and class is
// prefixed and styled from ui/style/browser.css.
export const TEMPLATE = `<div class="rb">
<header>
    <div class="strip">
      <div id="rb-tabs" role="tablist" aria-label="Browser tabs"></div>
      <button id="rb-new" class="icon" title="New tab (Alt+T)" aria-label="New tab">
        <svg viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg>
      </button>
      <span class="spacer"></span>
      <button id="rb-keyboard" disabled title="Open keyboard">Keyboard</button>
      <button id="rb-fullscreen" class="icon" title="Full screen" aria-label="Full screen">
        <svg viewBox="0 0 24 24"><path d="M14 4h6v6M10 20H4v-6M20 4l-6 6M4 20l6-6"/></svg>
      </button>
    </div>
    <div class="toolbar">
      <div class="pill">
        <button id="rb-back" class="icon" title="Back" aria-label="Back">
          <svg viewBox="0 0 24 24"><path d="M19 12H5M11 18l-6-6 6-6"/></svg>
        </button>
        <button id="rb-forward" class="icon" title="Forward" aria-label="Forward">
          <svg viewBox="0 0 24 24"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
        </button>
      </div>
      <div class="pill">
        <button id="rb-reload" class="icon" title="Reload" aria-label="Reload">
          <svg class="reload" viewBox="0 0 24 24"><path d="M20 11a8 8 0 1 0-2.3 5.7M20 4v7h-7"/></svg>
          <svg class="stop" viewBox="0 0 24 24"><path d="M6 6l12 12M18 6 6 18"/></svg>
        </button>
      </div>
      <form id="rb-navigate" autocomplete="off">
        <img id="rb-site-icon" alt="" hidden>
        <input id="rb-address" type="text" spellcheck="false" aria-label="Address or search query" placeholder="Search or enter address">
        <button id="rb-go" class="icon" type="submit" title="Go" aria-label="Go">
          <svg viewBox="0 0 24 24"><path d="M7 17 17 7M8 7h9v9"/></svg>
        </button>
      </form>
      <details id="rb-ports" class="pill">
        <summary class="icon" aria-label="Local web servers" title="Local web servers">
          <svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="6" rx="2"/><rect x="3" y="14" width="18" height="6" rx="2"/><path d="M7 7h.01M7 17h.01"/></svg>
        </summary>
        <div id="rb-port-list" class="menu-items"></div>
      </details>
      <details id="rb-menu" class="pill">
        <summary class="icon" aria-label="Browser actions" title="Browser actions">
          <svg viewBox="0 0 24 24"><circle cx="5" cy="12" r="1.2"/><circle cx="12" cy="12" r="1.2"/><circle cx="19" cy="12" r="1.2"/></svg>
        </summary>
        <div class="menu-items">
          <button id="rb-copy">Copy selected text</button>
          <button id="rb-paste">Paste text</button>
          <button id="rb-find">Find in page</button>
          <button id="rb-capture">Save screenshot</button>
          <button id="rb-history">Tab history</button>
          <button id="rb-reconnect">Reconnect</button>
        </div>
      </details>
    </div>
    <div id="rb-progress" hidden></div>
  </header>
  <main id="rb-stage">
    <textarea id="rb-keyboard-input" rows="1" autocomplete="off" autocapitalize="off" spellcheck="false" aria-label="Type into the browser page" tabindex="-1"></textarea>
    <canvas id="rb-screen" tabindex="0" aria-label="Page content" hidden></canvas>
    <form id="rb-clipboard" popover aria-label="Browser clipboard">
      <label id="rb-clipboard-label" for="rb-clipboard-text"></label>
      <textarea id="rb-clipboard-text" rows="3" spellcheck="false" autocomplete="off"></textarea>
      <button id="rb-clipboard-send" type="submit">Paste into page</button>
      <button id="rb-clipboard-close" type="button">Close</button>
    </form>
    <form id="rb-date-picker" popover aria-label="Choose date">
      <input id="rb-date-value" type="date" aria-label="Date">
      <button type="submit">Apply</button>
      <button id="rb-date-cancel" type="button">Cancel</button>
    </form>
    <div id="rb-agent-cursor" aria-hidden="true" hidden>
      <svg viewBox="0 0 24 24"><path d="M5 3l14 7.5-6 1.8-2.2 6.2z"/></svg>
      <span>Agent</span>
    </div>
    <section id="rb-blank" hidden>
      <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/></svg>
      <p>Search or enter an address above.</p>
    </section>
    <section id="rb-welcome">
      <p id="rb-welcome-text">Connecting to the browser…</p>
      <button id="rb-connect" hidden>Try again</button>
    </section>
    <aside id="rb-panel" hidden aria-label="Browser tools">
      <button id="rb-dismiss" class="icon" aria-label="Close browser tools">
        <svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6 6 18"/></svg>
      </button>
      <form id="rb-find-form" hidden>
        <input id="rb-query" aria-label="Find in page" placeholder="Find in page" required>
        <button>Find next</button>
      </form>
      <div id="rb-history-list" hidden></div>
    </aside>
  </main>
  <footer id="rb-message" role="status"></footer>
</div>`;
