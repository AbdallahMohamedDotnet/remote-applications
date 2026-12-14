import { createContainerApi } from "../container/api.js";
import { mountContainerPanel } from "../container/controller.js";
import { createServiceApi } from "../container-service/api.js";
import { mountServicePanel } from "../container-service/controller.js";
import { COUNT_ACTION, INSPECT_ACTION, USE_ACTION } from "../permissions/config.js";
import { actionStates, holds, isRefusal } from "../permissions/model.js";
import { createHelloApi } from "./api.js";
import {
  mountPanelView,
  showPopupFailure,
  showPopupPending,
  showPopupReply,
} from "./view.js";

// A call resolves to one running install: the project's when `projectId` is
// given, the global one otherwise. Passing the slot's context is what makes an
// extension follow the surface the user is actually on.
function target(context) {
  return { projectId: context.projectId };
}

export function openHelloPopup(remote, context) {
  remote.ui.openPopup({
    title: "Hello Remote",
    width: 420,
    mount: (body) => {
      showPopupPending(body);
      createHelloApi(remote.backend, target(context))
        .hello()
        .then((reply) => showPopupReply(body, reply))
        .catch((error) => showPopupFailure(body, error));
    },
  });
}

// The slot host calls render synchronously and keeps whatever it returns as
// the cleanup for that contribution — so a render function that is itself
// `async` returns a promise, not a disposer, and has nothing to unwind with.
// This one stays synchronous and does its awaiting inside.
export function mountHelloPanel(host, remote, context) {
  // available is false when no install of this application is running — including on
  // a surface where it was never installed. Degrading here is what keeps the
  // panel quiet instead of throwing on every render.
  if (!remote.backend.available) return;

  let disposed = false;
  let detach = () => {};
  const isDisposed = () => disposed;
  const hello = createHelloApi(remote.backend, target(context));

  void remote.views.load("panel").then((html) => {
    if (disposed) return;

    const show = (reply) => {
      if (!disposed) view.showReply(reply);
    };
    // A refusal (for example Remote's own gate on `use`) is "Not allowed", not
    // a backend that failed to answer.
    const fail = (error) => {
      if (disposed) return;
      if (isRefusal(error)) view.showDenied(error, USE_ACTION);
      else view.showFailure(error);
    };
    // The grants are read from the backend because UI extensions are not given
    // them. A refused read means nothing is granted. Any other failure leaves
    // the grants unknown (null) and is reported only when `report` is set, so a
    // failed re-read never replaces a refusal message already on screen.
    const readGrants = (report) =>
      hello
        .permissions()
        .then((reply) => actionStates(reply.permissions))
        .catch((error) => {
          if (isRefusal(error)) {
            if (report) fail(error);
            return actionStates([]);
          }
          if (report) fail(error);
          return null;
        });
    const applyGrants = (states) => {
      if (disposed || !states) return;
      view.showPermissions(states);
      view.setCanCount(holds(states, COUNT_ACTION));
    };
    const onGreet = () => {
      view.setBusy(true);
      hello
        .countVisit()
        .then(show)
        .catch((error) => {
          if (disposed) return;
          if (!isRefusal(error)) return fail(error);
          // A refusal means the grants changed since the panel loaded.
          view.showDenied(error, COUNT_ACTION);
          view.setCanCount(false);
          return readGrants(false).then(applyGrants);
        })
        .finally(() => {
          if (!disposed) view.setBusy(false);
        });
    };

    const view = mountPanelView(host, html, onGreet);
    let unmountInspections = () => {};
    detach = () => {
      view.dispose();
      unmountInspections();
    };

    hello.hello().then(show).catch(fail);
    // Inspection starts only once the grants are known, and only when held, so
    // a caller without `inspect` never triggers a refused call.
    void readGrants(true).then((states) => {
      // Unknown grants (not a refusal): the failure is shown and the
      // inspection sections stay unmounted rather than reading as denied.
      if (disposed || !states) return;
      applyGrants(states);
      const allowed = holds(states, INSPECT_ACTION);
      const unmountContainerPanel = mountContainerPanel(
        host,
        createContainerApi(remote.backend, target(context)),
        isDisposed,
        allowed
      );
      const unmountServicePanel = mountServicePanel(
        host,
        createServiceApi(remote.backend, target(context)),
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
