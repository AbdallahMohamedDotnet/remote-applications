// One window per editor origin. The project slug keeps the address stable
// across reinstalls, so the name survives an application upgrade.
export function ideWindowName(url) {
  return `futrx-ide-${new URL(url).host}`;
}

export function createEditorOpener() {
  const openedWindows = new Map();
  return function openIdeWindow(url) {
    const name = ideWindowName(url);
    const known = openedWindows.get(name);
    if (known && !known.closed) {
      known.focus();
      return known;
    }
    // Cross-Origin-Opener-Policy can mark the handle closed even while
    // the editor is still open. Only the user can distinguish the two.
    if (known && !window.confirm(
      "Code Server may still be open in another tab. Open a new tab?",
    )) return null;

    const opened = window.open(url, name);
    if (!opened) return null;
    opened.opener = null;
    openedWindows.set(name, opened);
    return opened;
  };
}
