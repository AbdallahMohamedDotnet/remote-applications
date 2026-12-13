export function createSettingsApi(backend, instanceId) {
  return {
    load: () => backend.call("settings", { instanceId }),
    save: (settings) =>
      backend.call("settings", {
        instanceId,
        method: "POST",
        body: { settings },
      }),
  };
}
