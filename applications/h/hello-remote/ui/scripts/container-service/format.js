export function portSummary(externalPort, internalPort) {
  if (!Number.isInteger(externalPort) || !Number.isInteger(internalPort)) {
    return "Unknown";
  }
  return `127.0.0.1:${externalPort} → container:${internalPort}/tcp`;
}
