import { createHelloApi } from "./api.js";
import { mountContainerPanel } from "../container/view.js";
import { mountServicePanel } from "../service-status/view.js";

export const WAVE_ICON =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" ' +
  'stroke-linecap="round" stroke-linejoin="round" width="14" height="14">' +
  '<path d="M12 3v9M8.5 6.5v7M15.5 6.5v7M5 10v3.5a7 7 0 0 0 14 0V10"/></svg>';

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
          if (!closed) body.textContent = `The backend did not answer: ${error.message}`;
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
      if (disposed) return;
      message.textContent = `The backend did not answer: ${error.message}`;
    };

    const onClick = () => {
      button.disabled = true;
      api.visit()
        .then(show)
        .catch(fail)
        .finally(() => {
          if (!disposed) button.disabled = false;
        });
    };

    button.addEventListener("click", onClick);
    const unmountContainerPanel = mountContainerPanel(
      host,
      api.container,
      () => disposed
    );
    const unmountServicePanel = mountServicePanel(
      host,
      api.service,
      () => disposed
    );
    detach = () => {
      button.removeEventListener("click", onClick);
      unmountContainerPanel();
      unmountServicePanel();
    };

    api.hello().then(show).catch(fail);
  });

  // Anything a render function starts is its own to stop when the surface
  // unmounts. The flag matters as much as the listener: a call still in flight
  // must not write into a node the host has already emptied.
  return () => {
    disposed = true;
    detach();
  };
}
