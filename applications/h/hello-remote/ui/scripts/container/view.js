import { INSPECT_ACTION } from "../permissions/config.js";
import { refusalMessage } from "../permissions/model.js";
import { formatBytes, formatDuration } from "./format.js";

// Binds the container section of the panel template inside host.
export function createContainerView(host) {
  const refresh = host.querySelector("[data-container-refresh]");
  const status = host.querySelector("[data-container-status]");
  const facts = host.querySelector("[data-container-facts]");

  const setFact = (name, value) => {
    host.querySelector(`[data-container-${name}]`).textContent = value;
  };

  return {
    refresh,
    showLoading() {
      status.hidden = false;
      status.textContent = "Inspecting the container…";
    },
    showInfo(info) {
      setFact("name", info.name);
      setFact("hostname", info.hostname);
      setFact("os", info.operatingSystem);
      setFact("kernel", info.kernel);
      setFact("architecture", info.architecture);
      setFact("cpus", String(info.cpuCount));
      setFact("memory", formatBytes(info.memoryTotalBytes));
      setFact("uptime", formatDuration(info.uptimeSeconds));
      status.hidden = true;
      facts.hidden = false;
    },
    showFailure(error) {
      facts.hidden = true;
      status.textContent = `Container inspection failed: ${error.message}`;
    },
    showDenied(error) {
      facts.hidden = true;
      status.hidden = false;
      status.textContent = refusalMessage(error, INSPECT_ACTION);
    },
  };
}
