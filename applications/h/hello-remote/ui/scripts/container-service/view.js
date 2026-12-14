import { portSummary } from "./format.js";

// Binds the supervised service section of the panel template inside host.
export function createServiceView(host) {
  const refresh = host.querySelector("[data-service-refresh]");
  const status = host.querySelector("[data-service-status]");
  const facts = host.querySelector("[data-service-facts]");

  const setFact = (name, value) => {
    host.querySelector(`[data-service-${name}]`).textContent = value;
  };

  return {
    refresh,
    showLoading() {
      status.textContent = "Calling the supervised service…";
    },
    showInfo(info) {
      setFact("unit", info.service);
      setFact("version", info.version);
      setFact("provisioning", info.provisionedVersion);
      setFact("ports", portSummary(info.externalPort, info.internalPort));
      status.textContent = info.message;
      facts.hidden = false;
    },
    showFailure(error) {
      facts.hidden = true;
      status.textContent = `Service inspection failed: ${error.message}`;
    },
  };
}
