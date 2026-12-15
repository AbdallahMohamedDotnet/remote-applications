// The actions declared in application.json, in display order. Remote enforces
// `project-use` before the panel loads; the backend enforces the other two with
// Caller.Can, and the controls mirror those checks.
export const USE_ACTION = "project-use";
export const COUNT_ACTION = "count-visits";
export const INSPECT_ACTION = "inspect";

export const ACTIONS = [
  { action: USE_ACTION, summary: "Open Hello Remote in a project" },
  { action: COUNT_ACTION, summary: "Count a greeting visit" },
  { action: INSPECT_ACTION, summary: "Inspect the container and the service" },
];
