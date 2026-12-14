import assert from "node:assert/strict";
import test from "node:test";

import { uploadSummary } from "../../../../ui/scripts/uploads/format.js";

test("summarizes observed uploads and pass-through claims", () => {
  assert.equal(
    uploadSummary({ count: 0, latest: null }),
    "0 · upload.completed is being observed",
  );
  assert.equal(
    uploadSummary({ count: 1, latest: { fileName: "demo.txt", size: 12 } }),
    "1 · latest: demo.txt (12 bytes)",
  );
  assert.equal(
    uploadSummary({ count: 0, latest: null, claimNext: true, claimed: 0 }),
    "0 · upload.completed is being observed · pass-through claim armed",
  );
  assert.equal(
    uploadSummary({ count: 2, latest: null, claimNext: false, claimed: 2 }),
    "2 · upload.completed is being observed · 2 pass-through claims",
  );
});
