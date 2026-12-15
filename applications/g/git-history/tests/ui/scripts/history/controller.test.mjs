import test from "node:test";
import assert from "node:assert/strict";
import { setImmediate as tick } from "node:timers/promises";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { mountHistoryDrawer } from "../../../../ui/scripts/history/controller.js";
import { createHistoryView } from "../../../../ui/scripts/history/view.js";
import { createHistorySession } from "../../../../ui/scripts/history/service.js";

test("the drawer renders repository text safely and checkpoints local edits before switching", async (t) => {
  const { host } = mountDOM(t);
  const repo = {
    id: ".",
    name: "demo",
    relativePath: ".",
    path: "/workspace",
    currentSha: "abc1234",
    currentRef: "main",
    dirty: true,
    dirtyFiles: [" M file.txt"],
  };
  const calls = [];
  const api = {
    repos: async () => ({ repos: [repo] }),
    commits: async () => ({
      commits: [
        {
          sha: "abc1234",
          shortSha: "abc1234",
          isHead: true,
          subject: "current",
        },
        { sha: "def5678", shortSha: "def5678", subject: "<img src=x>" },
      ],
    }),
    diff: async () => ({
      diff: "diff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -1 +1 @@\n-old\n+<button>new</button>\n",
    }),
    checkout: async (...args) => {
      calls.push(args);
      return {
        repo: { ...repo, currentSha: args[1], dirty: false },
        checkpointSha: "1234567",
      };
    },
  };
  let status,
    refresh,
    stopped = false;
  const dispose = mountHistoryDrawer(
    host,
    {
      setStatus: (s) => (status = s),
      setActions: (actions) => (refresh = actions[0]),
    },
    {
      api,
      createView: createHistoryView,
      createSession: createHistorySession,
      whenShown(element, show) {
        show();
        return () => {
          stopped = true;
        };
      },
    },
  );
  await tick();
  assert.equal(status.label, "demo / root · abc1234 · main");
  assert.equal(refresh.busy, false);
  const part = (name) => host.querySelector(".git-history__" + name);
  assert.ok(part("switch").disabled);
  host.querySelector('[data-sha="def5678"]').click();
  await tick();
  assert.equal(part("commit-title").textContent, "<img src=x>");
  assert.equal(host.querySelector("img"), null);
  assert.match(part("diff").textContent, /<button>new<\/button>/);
  part("file-header").click();
  assert.equal(part("file-header").getAttribute("aria-expanded"), "false");
  part("switch").click();
  assert.deepEqual(calls, []);
  assert.match(part("checkpoint-files").textContent, /file.txt/);
  const input = part("checkpoint-message");
  assert.equal(document.activeElement, input);
  input.value = "save local edits";
  input.dispatchEvent(new Event("input"));
  part("checkpoint").dispatchEvent(new Event("submit", { cancelable: true }));
  await tick();
  assert.deepEqual(calls, [[".", "def5678", "save local edits"]]);
  assert.ok(part("checkpoint").hidden);
  assert.match(part("banner").textContent, /Checkpoint 1234567 saved/);
  dispose();
  assert.ok(stopped);
  assert.equal(host.childElementCount, 0);
});
