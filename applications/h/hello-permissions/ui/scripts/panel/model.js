import { ACTIONS, COUNT_ACTION, RESET_ACTION } from "./config.js";

// Remote only stamps actions whose scope matches the installation: project
// actions on a project install, platform actions on a global one.
export function actionScope(installScope) {
  return installScope === "project" ? "project" : "platform";
}

// Pair each declared action with whether it applies on this installation and,
// if so, whether the backend reported it as granted.
export function actionStates(granted, installScope) {
  const held = new Set(Array.isArray(granted) ? granted : []);
  const here = actionScope(installScope);
  return ACTIONS.map((entry) => {
    const applicable = entry.scope === here;
    return { ...entry, applicable, granted: applicable && held.has(entry.action) };
  });
}

export function canCount(states) {
  return states.some((state) => state.action === COUNT_ACTION && state.granted);
}

export function canReset(states) {
  return states.some((state) => state.action === RESET_ACTION && state.granted);
}

// A 403 means the backend refused an action the buttons should already have
// hidden, for example after an administrator revoked it mid-session.
export function isRefusal(error) {
  return /403|requires the|permission denied/i.test(String(error?.message ?? error ?? ""));
}

export function friendlyError(error) {
  const message = String(error?.message ?? error ?? "");
  if (isRefusal(error)) {
    return `Not allowed: ${message}. Ask an administrator for the permission.`;
  }
  return `The backend did not answer: ${message}`;
}

export function visitsLabel(visits) {
  return Number.isInteger(visits) ? String(visits) : "unknown";
}
