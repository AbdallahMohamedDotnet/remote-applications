import { BrowserDrawer } from "./drawer.js";

/** Remote calls this once per session with the extension API. */
export default function activate(remote) {
  return new BrowserDrawer(remote).register();
}
