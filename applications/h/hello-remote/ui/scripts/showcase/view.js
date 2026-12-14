// Presentation for the frontend capability explorer. The controller decides
// where this UI appears and what each action does; this module owns only its
// DOM and reports the user's intent through callbacks.

export function mountSettingsCard(host, onOpen) {
  const panel = document.createElement("section");
  panel.className = "hello-remote hello-remote__showcase-card";

  const copy = document.createElement("div");
  const title = document.createElement("h4");
  title.className = "hello-remote__title";
  title.textContent = "Hello Remote frontend API";
  const note = document.createElement("p");
  note.className = "hello-remote__note";
  note.textContent = "This panel was mounted through ui.register in the project settings slot.";
  copy.append(title, note);

  const button = document.createElement("button");
  button.type = "button";
  button.className = "hello-remote__button";
  button.textContent = "Explore API";
  button.addEventListener("click", onOpen);

  panel.append(copy, button);
  host.appendChild(panel);
  return () => button.removeEventListener("click", onOpen);
}

// Fills the explorer popup body with facts, the logo and the action buttons.
// onAction receives the action name and its button; the returned view shows
// output and toggles the busy state.
export function mountExplorerView(body, { facts, logoUrl, onAction }) {
  const output = body.querySelector("[data-showcase-output]");
  const controls = new AbortController();

  setText(body, "api-version", facts.apiVersion);
  setText(body, "application", facts.application);
  setText(body, "application-id", facts.applicationId);
  setText(body, "install", facts.install);
  setText(body, "slot", facts.slot);
  setText(body, "context", facts.context);
  setText(body, "backend", facts.backend);
  setText(body, "uploads", facts.uploads);

  body.querySelector("[data-showcase-logo]").src = logoUrl;

  for (const button of body.querySelectorAll("[data-showcase-action]")) {
    button.addEventListener(
      "click",
      () => onAction(button.dataset.showcaseAction, button),
      { signal: controls.signal }
    );
  }

  return {
    signal: controls.signal,
    show(text) {
      output.textContent = text;
    },
    setBusy(button, busy) {
      button.disabled = busy;
    },
    dispose: () => controls.abort(),
  };
}

export function explorerMarkup() {
  return `
    <div class="hello-remote__explorer">
      <div class="hello-remote__explorer-heading">
        <img data-showcase-logo alt="" />
        <div>
          <h3>Extension capability explorer</h3>
          <p>Opened by a contribution in <code data-showcase-slot></code>.</p>
        </div>
      </div>
      <dl class="hello-remote__api-facts">
        <div><dt>API version</dt><dd data-showcase-api-version></dd></div>
        <div><dt>Application</dt><dd data-showcase-application></dd></div>
        <div><dt>Application ID</dt><dd data-showcase-application-id></dd></div>
        <div><dt>Installed in</dt><dd data-showcase-install></dd></div>
        <div><dt>Slot context</dt><dd data-showcase-context></dd></div>
        <div><dt>Backend</dt><dd data-showcase-backend></dd></div>
        <div><dt>Upload events seen</dt><dd data-showcase-uploads></dd></div>
      </dl>
      <div class="hello-remote__api-actions">
        <button class="hello-remote__button" type="button" data-showcase-action="call">backend.call</button>
        <button class="hello-remote__button" type="button" data-showcase-action="fetch">backend.fetch</button>
        <button class="hello-remote__button" type="button" data-showcase-action="describe">backend.describe</button>
        <button class="hello-remote__button" type="button" data-showcase-action="url">URL helpers</button>
        <button class="hello-remote__button" type="button" data-showcase-action="view">views.load</button>
        <button class="hello-remote__button" type="button" data-showcase-action="log">remote.log</button>
        <button class="hello-remote__button" type="button" data-showcase-action="claim">claim next upload</button>
        <button class="hello-remote__button" type="button" data-showcase-action="close">popup.close</button>
      </div>
      <pre class="hello-remote__api-output" data-showcase-output>Select an ability to see its result.</pre>
    </div>`;
}

function setText(root, name, value) {
  root.querySelector(`[data-showcase-${name}]`).textContent = value;
}
