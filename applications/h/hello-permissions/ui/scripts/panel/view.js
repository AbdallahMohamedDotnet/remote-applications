function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

// Renders the panel inside host and reports clicks through callbacks. Call
// render(state) with plain values whenever they change.
export function createPanelView(host, { onCount, onReset }) {
  const root = element("section", "hello-permissions");
  root.append(element("h4", "hello-permissions__title", "Hello Permissions"));
  const greeting = element("p", "hello-permissions__message", "Calling the backend…");
  const list = element("ul", "hello-permissions__actions");
  list.setAttribute("aria-label", "Declared permissions");
  const count = element("button", "hello-permissions__button", "Count visit");
  count.type = "button";
  const reset = element("button", "hello-permissions__button", "Reset");
  reset.type = "button";
  const visits = element("strong", null, "…");
  const counter = element("span", "hello-permissions__count", "visits: ");
  counter.append(visits);
  const row = element("div", "hello-permissions__row");
  row.append(count, reset, counter);
  const status = element("p", "hello-permissions__note");
  status.setAttribute("role", "status");
  root.append(greeting, list, row, status);

  count.addEventListener("click", onCount);
  reset.addEventListener("click", onReset);
  host.replaceChildren(root);

  return {
    render(state) {
      greeting.textContent = state.greeting;
      visits.textContent = state.visits;
      status.textContent = state.status;
      count.disabled = !state.canCount;
      reset.disabled = !state.canReset;
      list.replaceChildren(
        ...state.actions.map((entry) => {
          const item = element("li", "hello-permissions__action");
          const stateClass = !entry.applicable ? "na" : entry.granted ? "granted" : "denied";
          item.classList.add(`hello-permissions__action--${stateClass}`);
          item.append(
            element("code", null, entry.label),
            element("span", null, ` ${entry.summary}: `),
            element("strong", null, !entry.applicable ? "not applicable here" : entry.granted ? "granted" : "not granted"),
          );
          return item;
        }),
      );
    },
    dispose() {
      count.removeEventListener("click", onCount);
      reset.removeEventListener("click", onReset);
      host.replaceChildren();
    },
  };
}
