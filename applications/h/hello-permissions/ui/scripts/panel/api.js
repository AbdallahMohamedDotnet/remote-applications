export function createPanelApi(backend, { projectId }) {
  const target = { projectId };
  return {
    hello: () => backend.call("hello", target),
    permissions: () => backend.call("permissions", target),
    count: () => backend.call("visits", { ...target, method: "POST" }),
    reset: () => backend.call("visits/reset", { ...target, method: "POST" }),
  };
}
