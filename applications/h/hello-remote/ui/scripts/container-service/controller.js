import { mountInspectionRefresh } from "../inspection/controller.js";
import { createServiceView } from "./view.js";

export function mountServicePanel(host, api, isDisposed) {
  const view = createServiceView(host);
  return mountInspectionRefresh({
    refresh: view.refresh,
    isDisposed,
    load: api.inspect,
    onLoading: view.showLoading,
    onSuccess: view.showInfo,
    onFailure: view.showFailure,
  });
}
