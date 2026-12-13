import assert from "node:assert/strict";
import test from "node:test";
import { validateSettingsText } from "../../../../ui/scripts/settings/validation.js";

test("settings form accepts a complete JSON object and rejects malformed input", () => {
  assert.deepEqual(
    validateSettingsText(
      '{"editor.fontSize": 16, "files.exclude": {"**/.git": true}}',
    ),
    {
      "editor.fontSize": 16,
      "files.exclude": { "**/.git": true },
    },
  );
  for (const value of ["null", "[]", "123", "{"]) {
    assert.throws(() => validateSettingsText(value));
  }
});

test("the size limit counts UTF-8 bytes", () => {
  const size = 128 * 1024;
  const text = JSON.stringify({ x: "é".repeat((size - 8) / 2) });
  assert.doesNotThrow(() => validateSettingsText(text));
  assert.throws(() => validateSettingsText(text + " "), /128 KiB/);
});
