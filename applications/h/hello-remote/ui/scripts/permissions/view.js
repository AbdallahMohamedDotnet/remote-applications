// Renders the granted/not granted list into an existing <ul>.
export function renderPermissionList(list, states) {
  list.replaceChildren(
    ...states.map((entry) => {
      const item = document.createElement("li");
      item.className = `hello-remote__action hello-remote__action--${
        entry.granted ? "granted" : "denied"
      }`;
      const key = document.createElement("code");
      key.textContent = entry.action;
      const summary = document.createElement("span");
      summary.textContent = ` ${entry.summary}: `;
      const state = document.createElement("strong");
      state.textContent = entry.granted ? "granted" : "not granted";
      item.append(key, summary, state);
      return item;
    }),
  );
}
