import { applicationOrigin, workspaceLocation } from "../workspace/urls.js";
import { CODE_SERVER } from "../files/config.js";

/** Code Server's address for a file, as its own opener builds it. */
export function codeServerFileUrl(cwd, path, origin = window.location.origin) {
  const url = applicationOrigin(cwd, CODE_SERVER.subdomain, origin);
  const folder = workspaceLocation(cwd)?.path;
  if (!url || !folder || !path.startsWith("/workspace/")) return null;
  url.searchParams.set("folder", folder);
  // Keep the file parameter for link handlers and open it directly in VS Code.
  url.searchParams.set("file", path);
  const encoded = path.split("/").map(encodeURIComponent).join("/");
  url.searchParams.set("payload", JSON.stringify([["openFile", `vscode-remote://${url.host}${encoded}`]]));
  return url.toString();
}

/** The link Scratch Tab recognises as "open this file in Scratch Tab". */
export function scratchFileUrl(chatId, path) {
  return `/api/chats/${encodeURIComponent(chatId)}/ide-open?scratch=1&path=${encodeURIComponent(path)}`;
}

export function createFileUrls(origin) {
  return {
    editor: (cwd, path) => codeServerFileUrl(cwd, path, origin),
    scratch: scratchFileUrl,
    media: (chatId, path) =>
      `/api/chats/${encodeURIComponent(chatId)}/media-open?path=${encodeURIComponent(path)}`,
    download: (chatId, relative) =>
      `/api/chats/${encodeURIComponent(chatId)}/files/download?path=${encodeURIComponent(relative)}`,
    absolute: (url) => new URL(url, origin).href,
  };
}
