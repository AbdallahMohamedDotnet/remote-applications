import { USE_ACTION } from "../permissions/config.js";
import { isRefusal, refusalMessage } from "../permissions/model.js";
import { renderPermissionList } from "../permissions/view.js";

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
  body.textContent = isRefusal(error)
    ? refusalMessage(error, USE_ACTION)
    : `The backend did not answer: ${error.message}`;
}

// Renders the loaded panel template into host and reports a click on "Greet
// again" through onGreet. The returned view owns the greeting elements.
export function mountPanelView(host, html, onGreet) {
  host.innerHTML = html;

  const message = host.querySelector("[data-hello-message]");
  const count = host.querySelector("[data-hello-count]");
  const button = host.querySelector("[data-hello-greet]");
  const permissions = host.querySelector("[data-hello-permissions]");
  button.addEventListener("click", onGreet);

  // The greet button is on only when the caller may count visits and no call is
  // in flight. It starts off: the grants are not known yet.
  let canCount = false;
  let busy = false;
  const sync = () => {
    button.disabled = busy || !canCount;
    button.title = canCount ? "" : "Requires the count-visits permission";
  };
  sync();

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
    showDenied(error, action) {
      message.textContent = refusalMessage(error, action);
    },
    showPermissions(states) {
      renderPermissionList(permissions, states);
    },
    setCanCount(value) {
      canCount = value;
      sync();
    },
    setBusy(value) {
      busy = value;
      sync();
    },
    dispose() {
      button.removeEventListener("click", onGreet);
    },
  };
}
