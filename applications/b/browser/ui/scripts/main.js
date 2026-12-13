import { BrowserExtension } from "./browserController.js";

export default function activate(remote) {
  return new BrowserExtension(remote).register();
}
