export function installSummary(install) {
  const locations = [];
  if (install.global) locations.push("global");
  locations.push(...install.projectIds.map((id) => `project ${id}`));
  return locations.join(", ") || "nowhere";
}

export function contextSummary(context) {
  const values = [
    ["scope", context.scope],
    ["project", context.projectName ?? context.projectId],
    ["chat", context.chatId],
    ["cwd", context.cwd],
    ["instance", context.instance?.id],
  ].filter(([, value]) => value);
  return values.length ? values.map(([name, value]) => `${name}: ${value}`).join(" · ") : "no optional fields";
}

export function backendSummary(backend) {
  return backend.available
    ? `${backend.instances.length} running instance${backend.instances.length === 1 ? "" : "s"}`
    : "unavailable";
}
