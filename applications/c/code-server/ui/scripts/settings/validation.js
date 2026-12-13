export function validateSettingsText(value) {
  if (new TextEncoder().encode(value).length > 128 * 1024) {
    throw new Error("Settings must be no larger than 128 KiB.");
  }
  let settings;
  try {
    settings = JSON.parse(value);
  } catch (error) {
    throw new Error(`Invalid JSON: ${error.message}`);
  }
  if (
    settings === null ||
    typeof settings !== "object" ||
    Array.isArray(settings)
  ) {
    throw new Error("Settings must be a JSON object.");
  }
  return settings;
}
