const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { tmpdir } = require("node:os");
const { reportCiResult, clearReadyLabel } = require("./ci-report.cjs");

test("current SHA gates feedback, labels follow validation, threads follow findings", async (t) => {
  const reportDir = fs.mkdtempSync(path.join(tmpdir(), "ci-report-"));
  t.after(() => fs.rmSync(reportDir, { recursive: true, force: true }));
  const file = "applications/d/demo/backend/main.go";
  const issue = { labels: ["ready to merge"] };
  const comments = [],
    summaries = [];
  let resolved = false,
    replies = 0;
  const pulls = {
    list: () => [
      { number: 1, head: { sha: "abc", repo: { full_name: "fork/apps" } } },
    ],
    listFiles: () => [
      {
        filename: file,
        patch: "@@ -0,0 +1,2 @@\n+package main\n+func extra() {}",
      },
    ],
    listReviewComments: () => comments,
    createReview: (review) => {
      for (const comment of review.comments)
        comments.push({
          ...comment,
          id: 1,
          node_id: "comment",
          user: { type: "Bot" },
        });
    },
    updateReviewComment: ({ body }) => {
      comments[0].body = body;
    },
    createReplyForReviewComment: () => replies++,
  };
  const issues = {
    get: () => ({ data: issue }),
    getLabel: () => ({}),
    addLabels: ({ labels }) => issue.labels.push(...labels),
    removeLabel: ({ name }) => {
      issue.labels = issue.labels.filter((label) => label !== name);
    },
    listComments: () => summaries,
    createComment: ({ body }) => {
      summaries.push({ body, id: 2, user: { type: "Bot" } });
      return { data: {} };
    },
    deleteComment: () => summaries.pop(),
  };
  const github = {
    rest: { pulls, issues },
    paginate: (fn) => fn(),
    graphql: (query) => {
      if (query.includes("mutation")) {
        resolved = !query.includes("unresolveReviewThread");
        return;
      }
      return {
        repository: {
          pullRequest: {
            reviewThreads: {
              nodes: [
                {
                  id: "thread",
                  isResolved: resolved,
                  comments: { nodes: [{ id: "comment" }] },
                },
              ],
            },
          },
        },
      };
    },
  };
  const options = {
    github,
    context: { repo: { owner: "org", repo: "apps" } },
    core: { info() {}, warning: assert.fail },
    headRepo: "fork/apps",
    headSha: "abc",
    reportDir,
  };
  const report = (problems, rejected) => {
    const filename = path.join(reportDir, "architecture.json");
    if (problems) fs.writeFileSync(filename, JSON.stringify({ problems }));
    else fs.rmSync(filename);
    return reportCiResult({ ...options, rejected });
  };
  await clearReadyLabel({ ...options, headSha: "old" });
  assert.deepEqual(issue.labels, ["ready to merge"]);
  await clearReadyLabel(options);
  assert.deepEqual(issue.labels, []);
  const problem = {
    rule: "wiring",
    file,
    line: 2,
    code: "extra",
    why: "@someone <script>",
    guardrail: {
      section: "Executables",
      anchor: "executables",
      path: ".development/guardrails/backend/README.md",
      quote: "Keep main small.",
    },
  };
  await report([problem, { ...problem, line: 9, code: "outside" }], true);
  assert.deepEqual(issue.labels, ["rejected", "architecture violation"]);
  assert.equal(comments.length, 1);
  assert.equal(summaries.length, 1);
  assert.match(comments[0].body, /Keep main small/);
  assert.doesNotMatch(comments[0].body, /@someone|<script>/);
  resolved = true;
  await report([problem], true);
  assert.equal(resolved, false);
  assert.equal(replies, 1);
  assert.equal(comments.length, 1);
  assert.equal(summaries.length, 0);
  await report(undefined, true);
  assert.equal(resolved, false);
  await report([], true);
  assert.equal(resolved, true);
  assert.deepEqual(issue.labels, ["rejected"]);
  await report([], false);
  assert.deepEqual(issue.labels, ["ready to merge"]);
});
