export function mountSettingsView(body, instanceId, submit) {
  const form = document.createElement("form");
  form.className = "code-server-settings";

  const label = document.createElement("label");
  label.textContent = "VS Code settings.json";
  const editor = document.createElement("textarea");
  editor.id = `code-server-settings-${instanceId}`;
  editor.spellcheck = false;
  editor.disabled = true;
  label.htmlFor = editor.id;

  const help = document.createElement("p");
  help.textContent =
    "These settings apply to this project's Code Server. Some changes may need an editor reload.";
  const status = document.createElement("p");
  status.setAttribute("role", "status");
  status.textContent = "Loading settings…";

  const actions = document.createElement("div");
  actions.className = "code-server-settings__actions";
  const save = document.createElement("button");
  save.type = "submit";
  save.textContent = "Save settings";
  save.disabled = true;
  actions.append(save);
  form.append(label, editor, help, status, actions);
  body.replaceChildren(form);

  function onSubmit(event) {
    event.preventDefault();
    return submit(editor.value);
  }
  form.addEventListener("submit", onSubmit);

  return {
    render({ phase, message, value }) {
      if (value !== undefined) editor.value = value;
      editor.disabled = phase === "loading" || phase === "unavailable";
      editor.readOnly = phase === "saving";
      save.disabled = editor.disabled || editor.readOnly;
      status.textContent = message;
    },
    dispose() {
      form.removeEventListener("submit", onSubmit);
    },
  };
}
