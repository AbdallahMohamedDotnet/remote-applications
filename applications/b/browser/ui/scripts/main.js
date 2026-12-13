import { BrowserExtension } from "./display/controller.js";

export default function activate(remote) {
  return new BrowserExtension(remote).register();
}
