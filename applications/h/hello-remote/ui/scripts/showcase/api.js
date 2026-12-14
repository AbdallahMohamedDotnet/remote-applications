// The backend and view operations the explorer demonstrates. Each one is
// bound to the slot's project target and to the explorer's abort signal.
export function createShowcaseApi(remote, target, signal) {
  return {
    echo: () => remote.backend.call("echo", {
      ...target,
      method: "POST",
      body: { message: "Hello from the frontend API" },
      query: { source: "frontend-showcase" },
      headers: { "X-Hello-Remote": "frontend-showcase" },
      signal,
    }),

    async fetchHello() {
      const response = await remote.backend.fetch("hello", {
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

    describe: () => remote.backend.describe(target),

    urls: () => ({
      backend: remote.backend.url("hello", target),
      view: remote.views.url("panel"),
      asset: remote.assets.url("assets/logo.svg"),
    }),

    async panelPreview() {
      const html = await remote.views.load("panel");
      return { name: "panel", characters: html.length, preview: html.slice(0, 180) };
    },
  };
}
