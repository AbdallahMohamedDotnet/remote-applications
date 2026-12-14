import { mountInspectionRefresh } from "../inspection/controller.js";
import { createContainerView } from "./view.js";

export function mountContainerPanel(host, api, isDisposed, allowed) {
  const view = createContainerView(host);
  return mountInspectionRefresh({
    refresh: view.refresh,
    isDisposed,
    allowed,
    load: api.inspect,
    onLoading: view.showLoading,
    onSuccess: view.showInfo,
    onFailure: view.showFailure,
    onDenied: view.showDenied,
  });
}
