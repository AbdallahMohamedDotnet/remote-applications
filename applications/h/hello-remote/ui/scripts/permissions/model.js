import { ACTIONS } from "./config.js";

// Pairs each declared action with whether the backend reported it as granted.
// Anything but an array counts as nothing granted.
export function actionStates(granted) {
  const held = new Set(Array.isArray(granted) ? granted : []);
  return ACTIONS.map((entry) => ({ ...entry, granted: held.has(entry.action) }));
}

export function holds(states, action) {
  return states.some((state) => state.action === action && state.granted);
}

// remote.backend.call throws a plain Error carrying the backend's error text.
// The backend refuses with `requires the "<action>" permission`; Remote's own
// gate says "application permission denied".
export function isRefusal(error) {
  return /requires the ".+" permission|application permission denied/i.test(
    String(error?.message ?? error ?? ""),
  );
}

// `action` words the message when nothing was requested, so there is no backend
// text to quote: the control was simply never enabled.
export function refusalMessage(error, action) {
  const reason = error ? String(error.message ?? error) : `requires the "${action}" permission`;
  return `Not allowed: ${reason}. Ask an administrator for the permission.`;
}
