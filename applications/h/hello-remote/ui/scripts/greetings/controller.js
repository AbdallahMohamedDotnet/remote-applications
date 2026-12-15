import { createHelloApi } from "./api.js";
import { mountContainerPanel } from "../container/view.js";
import { COUNT_ACTION, INSPECT_ACTION, USE_ACTION } from "../permissions/config.js";
import { actionStates, holds, isRefusal, refusalMessage } from "../permissions/model.js";
import { renderPermissionList } from "../permissions/view.js";
import { mountServicePanel } from "../service-status/view.js";

export const WAVE_ICON =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" ' +
  'stroke-linecap="round" stroke-linejoin="round" width="14" height="14">' +
  '<path d="M12 3v9M8.5 6.5v7M15.5 6.5v7M5 10v3.5a7 7 0 0 0 14 0V10"/></svg>';

// A refusal (for example Remote's own gate on `project-use`) is "Not allowed",
// not a backend that failed to answer.
function failureMessage(error) {
  return isRefusal(error)
    ? refusalMessage(error, USE_ACTION)
    : `The backend did not answer: ${error.message}`;
}

export function sayHello(remote, context) {
  remote.ui.openPopup({
    title: "Hello Remote",
    width: 420,
    mount: (body) => {
      let closed = false;
      body.textContent = "Calling the backend…";
      createHelloApi(remote.backend, context).hello()
        .then((reply) => {
          if (closed) return;
          body.innerHTML = "";
          const line = document.createElement("p");
          line.className = "hello-remote__reply";
          line.textContent = reply.message;
          const note = document.createElement("p");
          note.className = "hello-remote__note";
          note.textContent =
            `${reply.scope} install · answered by a process the server built from backend/`;
          body.append(line, note);
        })
        .catch((error) => {
          if (!closed) body.textContent = failureMessage(error);
        });
      return () => { closed = true; };
    },
  });
}

// The slot host calls render synchronously and keeps whatever it returns as
// the cleanup for that contribution — so a render function that is itself
// `async` returns a promise, not a disposer, and has nothing to unwind with.
// This one stays synchronous and does its awaiting inside.
export function renderPanel(host, remote, context) {
  // available is false when no install of this application is running — including on
  // a surface where it was never installed. Degrading here is what keeps the
  // panel quiet instead of throwing on every render.
  if (!remote.backend.available) return;

  const api = createHelloApi(remote.backend, context);
  let disposed = false;
  let detach = () => {};

  void remote.views.load("panel").then((html) => {
    if (disposed) return;
    host.innerHTML = html;

    const message = host.querySelector("[data-hello-message]");
    const count = host.querySelector("[data-hello-count]");
    const button = host.querySelector("[data-hello-greet]");
    const permissions = host.querySelector("[data-hello-permissions]");

    // The greet button is on only when the caller may count visits and no call
    // is in flight. It starts off: the grants are not known yet.
    let canCount = false;
    let busy = false;
    const syncButton = () => {
      button.disabled = busy || !canCount;
      button.title = canCount ? "" : "Requires the count-visits permission";
    };
    syncButton();

    const show = (reply) => {
      if (disposed) return;
      if (reply.warning) {
        message.textContent = `Greeting counted with a warning: ${reply.warning}`;
      } else if (reply.message) {
        message.textContent = reply.message;
      }
      if (typeof reply.visits === "number") count.textContent = String(reply.visits);
    };
    const fail = (error) => {
      if (!disposed) message.textContent = failureMessage(error);
    };

    // The grants are read from the backend because UI extensions are not given
    // them. A refused read means nothing is granted. Any other failure leaves
    // the grants unknown (null). Failures are shown only when `report` is set,
    // so a failed re-read never replaces a refusal message already on screen.
    const readGrants = (report) =>
      api.permissions()
        .then((reply) => actionStates(reply.permissions))
        .catch((error) => {
          if (report) fail(error);
          return isRefusal(error) ? actionStates([]) : null;
        });
    const applyGrants = (states) => {
      if (disposed || !states) return;
      renderPermissionList(permissions, states);
      canCount = holds(states, COUNT_ACTION);
      syncButton();
    };

    const onClick = () => {
      busy = true;
      syncButton();
      api.visit()
        .then(show)
        .catch((error) => {
          if (disposed) return;
          if (!isRefusal(error)) return fail(error);
          // A refusal means the grants changed since the panel loaded.
          message.textContent = refusalMessage(error, COUNT_ACTION);
          canCount = false;
          return readGrants(false).then(applyGrants);
        })
        .finally(() => {
          if (disposed) return;
          busy = false;
          syncButton();
        });
    };

    button.addEventListener("click", onClick);
    let unmountInspections = () => {};
    detach = () => {
      button.removeEventListener("click", onClick);
      unmountInspections();
    };

    api.hello().then(show).catch(fail);
    // Inspection starts only once the grants are known, and only when held, so
    // a caller without `inspect` never triggers a refused call.
    void readGrants(true).then((states) => {
      // Unknown grants (not a refusal): the failure is shown and the
      // inspection sections stay unmounted rather than reading as denied.
      if (disposed || !states) return;
      applyGrants(states);
      const allowed = holds(states, INSPECT_ACTION);
      const isDisposed = () => disposed;
      const unmountContainerPanel = mountContainerPanel(
        host,
        api.container,
        isDisposed,
        allowed
      );
      const unmountServicePanel = mountServicePanel(
        host,
        api.service,
        isDisposed,
        allowed
      );
      unmountInspections = () => {
        unmountContainerPanel();
        unmountServicePanel();
      };
    });
  });

  // Anything a render function starts is its own to stop when the surface
  // unmounts. The flag matters as much as the listener: a call still in flight
  // must not write into a node the host has already emptied.
  return () => {
    disposed = true;
    detach();
  };
}
