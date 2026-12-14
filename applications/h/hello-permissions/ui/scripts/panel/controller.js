import { createPanelApi } from "./api.js";
import { actionStates, canCount, canReset, friendlyError, visitsLabel } from "./model.js";
import { createPanelView } from "./view.js";

// Mounts synchronously and returns cleanup. Replies that arrive after cleanup
// are ignored.
export function mountPanel(host, remote, context) {
  // No running installation answers on this surface, so stay quiet.
  if (!remote.backend.available) return undefined;

  const api = createPanelApi(remote.backend, { projectId: context.projectId });
  let closed = false;
  let busy = false;
  const state = {
    greeting: "Calling the backend…",
    visits: visitsLabel(undefined),
    status: "",
    actions: actionStates([]),
    ready: false,
    canCount: false,
    canReset: false,
  };

  const view = createPanelView(host, {
    onCount: () => run(api.count),
    onReset: () => run(api.reset),
  });

  function show() {
    if (closed) return;
    state.canCount = state.ready && !busy && canCount(state.actions);
    state.canReset = state.ready && !busy && canReset(state.actions);
    view.render(state);
  }

  function applyCounter(reply) {
    state.visits = visitsLabel(reply.visits);
    state.status = reply.warning ? `Done with a warning: ${reply.warning}` : "";
  }

  async function run(operation) {
    if (closed || busy) return;
    busy = true;
    show();
    try {
      applyCounter(await operation());
    } catch (error) {
      if (!closed) state.status = friendlyError(error);
    } finally {
      busy = false;
      show();
    }
  }

  async function load() {
    try {
      const [hello, permissions] = await Promise.all([api.hello(), api.permissions()]);
      if (closed) return;
      state.greeting = hello.message;
      state.visits = visitsLabel(hello.visits);
      state.actions = actionStates(permissions.permissions);
      state.ready = true;
    } catch (error) {
      if (closed) return;
      state.greeting = "";
      state.status = friendlyError(error);
    }
    show();
  }

  show();
  void load();

  return () => {
    closed = true;
    view.dispose();
  };
}
