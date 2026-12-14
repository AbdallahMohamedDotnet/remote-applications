import { mountInspectionRefresh } from "../inspection/controller.js";
import { createContainerView } from "./view.js";

export function mountContainerPanel(host, api, isDisposed) {
  const view = createContainerView(host);
  return mountInspectionRefresh({
    refresh: view.refresh,
    isDisposed,
    load: api.inspect,
    onLoading: view.showLoading,
    onSuccess: view.showInfo,
    onFailure: view.showFailure,
  });
}
