export function createTasksApi(backend, { projectId, chatId }) {
  return {
    list: () => backend.call("tasks", { projectId, query: { chatId } }),
    change: (id, method, suffix, data) =>
      backend.call(`tasks/${encodeURIComponent(id)}${suffix}`, {
        projectId, method, ...(data ? { body: data } : {}),
      }),
  };
}
