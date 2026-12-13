// Chat cwd is the host path to the bind-mounted project workspace.
const WORKSPACE =
  /^\/var\/lib\/remote\/projects\/([a-z0-9][a-z0-9-]*)\/workspace(?:\/(.*))?$/;

export function workspaceIdeUrl(
  cwd,
  installed,
  subdomain,
  origin = window.location.origin,
) {
  const match = WORKSPACE.exec(cwd || "");
  if (
    !match ||
    !installed ||
    match[1].length > 63 ||
    match[1].endsWith("-") ||
    match[1].includes("--")
  ) {
    return null;
  }
  if (
    !/^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(subdomain || "") ||
    subdomain.includes("--")
  ) {
    return null;
  }
  if (subdomain.length + 2 + match[1].length > 63) return null;
  const base = new URL(origin);
  base.hostname = `${subdomain}--${match[1]}.${base.hostname}`;
  base.pathname = "/";
  base.searchParams.set(
    "folder",
    match[2] ? `/workspace/${match[2]}` : "/workspace",
  );
  return base.toString();
}

export function fileIdeUrl(
  { cwd, path, line, column },
  installed,
  subdomain,
  origin = window.location.origin,
) {
  const url = workspaceIdeUrl(cwd, installed, subdomain, origin);
  if (
    !url ||
    typeof path !== "string" ||
    (path !== "/workspace" && !path.startsWith("/workspace/"))
  )
    return null;
  if (path === "/workspace") return url;
  const result = new URL(url);
  result.searchParams.set("file", path);
  const encoded = path.split("/").map(encodeURIComponent).join("/");
  let uri = `vscode-remote://${result.host}${encoded}`;
  const positioned = Number.isInteger(Number(line)) && Number(line) > 0;
  if (positioned) {
    uri += ":" + Number(line);
    if (Number.isInteger(Number(column)) && Number(column) > 0)
      uri += ":" + Number(column);
  }
  const payload = [["openFile", uri]];
  if (positioned) payload.push(["gotoLineMode", "true"]);
  result.searchParams.set("payload", JSON.stringify(payload));
  return result.toString();
}
