import { ACTIONS, COUNT_ACTION, RESET_ACTION } from "./config.js";

// Pair each declared action with whether the backend reported it as granted.
export function actionStates(granted) {
  const held = new Set(Array.isArray(granted) ? granted : []);
  return ACTIONS.map((entry) => ({ ...entry, granted: held.has(entry.action) }));
}

export function canCount(states) {
  return states.some((state) => state.action === COUNT_ACTION && state.granted);
}

export function canReset(states) {
  return states.some((state) => state.action === RESET_ACTION && state.granted);
}

// A 403 means the backend refused an action the buttons should already have
// hidden, for example after an administrator revoked it mid-session.
export function friendlyError(error) {
  const message = String(error?.message ?? error ?? "");
  if (error?.status === 403 || /403|requires the/i.test(message)) {
    return `Not allowed: ${message}. Ask an administrator for the permission.`;
  }
  return `The backend did not answer: ${message}`;
}

export function visitsLabel(visits) {
  return Number.isInteger(visits) ? String(visits) : "unknown";
}
