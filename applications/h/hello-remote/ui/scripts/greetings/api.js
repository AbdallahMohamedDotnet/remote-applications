// Use the active surface's project, or the global install outside a project.
export function createHelloApi(backend, { projectId }) {
  const target = { projectId };
  return {
    hello: () => backend.call("hello", target),
    permissions: () => backend.call("permissions", target),
    visit: () => backend.call("visits", { ...target, method: "POST" }),
    container: () => backend.call("container", target),
    service: () => backend.call("service", target),
    describe: () => backend.describe(target),
    url: () => backend.url("hello", target),
    echo: (signal) => backend.call("echo", {
      ...target,
      method: "POST",
      body: { message: "Hello from the frontend API" },
      query: { source: "frontend-showcase" },
      headers: { "X-Hello-Remote": "frontend-showcase" },
      signal,
    }),
    async fetchHello(signal) {
      const response = await backend.fetch("hello", {
        ...target,
        headers: { "X-Hello-Remote": "frontend-showcase" },
        signal,
      });
      return {
        status: response.status,
        contentType: response.headers.get("Content-Type"),
        body: await response.json(),
      };
    },
  };
}
