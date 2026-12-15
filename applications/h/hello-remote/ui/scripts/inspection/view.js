import { isRefusal } from "../permissions/model.js";

// Owns the shared async lifecycle for the container, service, and event
// inspection panels: loading, disposal-safe completion, button state, and
// listener cleanup.
//
// When `allowed` is false the caller does not hold the permission, so nothing
// is requested: the control stays disabled and onDenied reports why. A refusal
// from the backend (a grant revoked since the panel loaded) does the same and
// stops further refreshes, so a denied panel never keeps calling.
export function mountInspectionRefresh({
  refresh,
  isDisposed,
  allowed = true,
  load,
  onLoading,
  onSuccess,
  onFailure,
  onDenied,
}) {
  let denied = !allowed;
  const deny = (error) => {
    denied = true;
    refresh.disabled = true;
    onDenied(error);
  };

  const inspect = () => {
    if (denied) return;
    refresh.disabled = true;
    onLoading();
    load()
      .then((value) => {
        if (!isDisposed()) onSuccess(value);
      })
      .catch((error) => {
        if (isDisposed()) return;
        if (isRefusal(error)) deny(error);
        else onFailure(error);
      })
      .finally(() => {
        if (!isDisposed() && !denied) refresh.disabled = false;
      });
  };

  refresh.addEventListener("click", inspect);
  if (denied) deny();
  else inspect();
  return () => refresh.removeEventListener("click", inspect);
}
