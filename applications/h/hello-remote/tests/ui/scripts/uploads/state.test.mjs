import assert from "node:assert/strict";
import test from "node:test";

import { createUploadTracker } from "../../../../ui/scripts/uploads/state.js";

test("an unarmed tracker only counts uploads", () => {
  const uploads = createUploadTracker();
  const upload = { path: "/a", claim: () => assert.fail("claimed an unarmed upload") };
  assert.equal(uploads.observe(upload), false);
  assert.deepEqual(uploads.snapshot(), { count: 1, latest: upload, claimNext: false, claimed: 0 });
});

test("an armed upload claim preserves the original attachment path", async () => {
  const uploads = createUploadTracker();
  uploads.armPassThroughClaim();
  let claimed;
  const upload = {
    path: "/workspace/.uploads/demo.txt",
    claim: (work) => { claimed = work; },
  };

  assert.equal(uploads.observe(upload), true);
  assert.equal(uploads.snapshot().claimNext, false);
  assert.equal(await claimed, "/workspace/.uploads/demo.txt");
  assert.equal(uploads.snapshot().claimed, 1);
});
