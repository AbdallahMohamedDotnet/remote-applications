// The actions declared in application.json, in display order. `use` and
// `host-use` are enforced by Remote before the panel loads. The other two are
// enforced by the backend with Caller.Can; the buttons mirror that check.
export const ACTIONS = [
  { action: "use", label: "use", scope: "project", summary: "Open the app in a project" },
  { action: "host-use", label: "host-use", scope: "platform", summary: "Open the server-wide install" },
  { action: "count-visits", label: "count-visits", scope: "platform", summary: "Count a greeting visit" },
  { action: "reset-visits", label: "reset-visits", scope: "platform", summary: "Reset the visit counter" },
];

export const COUNT_ACTION = "count-visits";
export const RESET_ACTION = "reset-visits";
