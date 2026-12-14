export function showPopupPending(body) {
  body.textContent = "Calling the backend…";
}

export function showPopupReply(body, reply) {
  body.innerHTML = "";
  const line = document.createElement("p");
  line.className = "hello-remote__reply";
  line.textContent = reply.message;
  const note = document.createElement("p");
  note.className = "hello-remote__note";
  note.textContent =
    `${reply.scope} install · answered by a process the server built from backend/`;
  body.append(line, note);
}

export function showPopupFailure(body, error) {
  body.textContent = `The backend did not answer: ${error.message}`;
}

// Renders the loaded panel template into host and reports a click on "Greet
// again" through onGreet. The returned view owns the greeting elements.
export function mountPanelView(host, html, onGreet) {
  host.innerHTML = html;

  const message = host.querySelector("[data-hello-message]");
  const count = host.querySelector("[data-hello-count]");
  const button = host.querySelector("[data-hello-greet]");
  button.addEventListener("click", onGreet);

  return {
    showReply(reply) {
      if (reply.warning) {
        message.textContent = `Greeting counted with a warning: ${reply.warning}`;
      } else if (reply.message) {
        message.textContent = reply.message;
      }
      if (typeof reply.visits === "number") count.textContent = String(reply.visits);
    },
    showFailure(error) {
      message.textContent = `The backend did not answer: ${error.message}`;
    },
    setBusy(busy) {
      button.disabled = busy;
    },
    dispose() {
      button.removeEventListener("click", onGreet);
    },
  };
}
