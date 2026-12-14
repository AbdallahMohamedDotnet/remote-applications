export function uploadSummary(observedUploads) {
  const claim = observedUploads.claimNext
    ? " · pass-through claim armed"
    : observedUploads.claimed
      ? ` · ${observedUploads.claimed} pass-through claim${observedUploads.claimed === 1 ? "" : "s"}`
      : "";
  if (!observedUploads.latest) {
    return `${observedUploads.count} · upload.completed is being observed${claim}`;
  }
  return `${observedUploads.count} · latest: ${observedUploads.latest.fileName} (${observedUploads.latest.size} bytes)${claim}`;
}
