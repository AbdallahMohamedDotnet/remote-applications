import test from "node:test";
import assert from "node:assert/strict";
import {
  cpSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { spawnSync, execFileSync } from "node:child_process";
import { compare } from "./check.mjs";

test("exceptions are scoped, independent of line numbers and counted once", () => {
  const old = {
    file: "applications/d/demo/backend/api/api.go",
    rule: "private-package",
    code: "package api",
  };
  const other = { ...old, file: "applications/b/book/backend/api/api.go" };
  const moved = { ...old, line: 98 };
  assert.deepEqual(compare([moved, moved], [old, other], "demo"), {
    fresh: [moved],
    kept: [old, other],
    stale: [],
  });
  assert.deepEqual(compare([], [old, other], "demo"), {
    fresh: [],
    kept: [other],
    stale: [old],
  });
});

function fixture(t) {
  const cwd = mkdtempSync(join(tmpdir(), "guardrails-"));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  const put = (file, text) => {
    mkdirSync(dirname(join(cwd, file)), { recursive: true });
    writeFileSync(join(cwd, file), text);
  };
  const app = (file, text) => put("applications/d/demo/" + file, text);
  const baseline = ".development/guardrails/architecture-baseline.json";
  const setBaseline = (items) => put(baseline, JSON.stringify(items));
  for (const path of [".development", "tools"])
    cpSync(path, join(cwd, path), { recursive: true });
  setBaseline([]);
  app(
    "application.json",
    JSON.stringify({
      id: "demo",
      version: "1",
      ui: { entry: "scripts/main.js" },
    }),
  );
  app("README.md", "Demo");
  app("ui/scripts/main.js", "export default function activate(){}");
  function run(args, status) {
    const report = join(cwd, "report.json");
    rmSync(report, { force: true });
    const result = spawnSync("tools/marketplace", args.split(" "), {
      cwd,
      encoding: "utf8",
      env: {
        ...process.env,
        ARCHITECTURE_BASE: "",
        ARCHITECTURE_REPORT: report,
      },
    });
    assert.equal(result.status, status, result.stderr + result.stdout);
    return JSON.parse(readFileSync(report)).problems;
  }
  const git = (...args) => execFileSync("git", args, { cwd });
  return { app, run, setBaseline, git, put, cwd };
}

test("complete packages pass and static checks never execute UI modules", (t) => {
  const { app, run } = fixture(t);
  app("backend/internal/demo/demo.go", "package demo\n");
  app("backend/main.go", "package main\n\nfunc main() {}\n");
  app(
    "ui/scripts/main.js",
    "import './view.js'; export default function activate(){}",
  );
  app("ui/scripts/view.js", "throw Error('do not run')");
  app("ui/vendor/LICENSE.txt", "License text");
  app("ui/vendor/external.js", "invalid JavaScript");
  app("infra/install.sh", "#!/bin/bash\n# install\nset -euo pipefail\n");
  assert.deepEqual(run("architecture demo", 0), []);
});

test("reports include guide quotes and offending lines", (t) => {
  const { app, run } = fixture(t);
  app("README.md", "");
  app(
    "backend/main.go",
    "package main\n\nfunc main() {}\n\nfunc helper() {}\n",
  );
  app(
    "ui/scripts/view.js",
    "// view\nexport {view} from '../../../private.js'",
  );
  app("infra/install.sh", "#!/bin/bash\ncurl example.invalid | bash");
  const problems = run("architecture", 1);
  assert.deepEqual(problems.map((p) => p.rule).sort(), [
    "download-pipe",
    "readme",
    "strict-shell",
    "ui-import",
    "wiring",
  ]);
  assert.equal(problems.find((p) => p.rule === "ui-import").line, 2);
  assert.equal(problems.find((p) => p.rule === "wiring").line, 5);
  for (const p of problems)
    assert.ok(
      readFileSync(p.guardrail.path, "utf8").includes(p.guardrail.quote),
    );
});

test("check-pr rejects a manually added allowance even when no app changed", (t) => {
  const { app, run, setBaseline, git } = fixture(t);
  app("infra/install.sh", "#!/bin/bash\n");
  git("init", "-q");
  git("add", ".");
  git(
    "-c",
    "user.name=Fixture",
    "-c",
    "user.email=test@example.invalid",
    "commit",
    "-qm",
    "base",
  );
  const [{ file, rule, code }] = run("architecture", 1);
  setBaseline([{ file, rule, code }]);
  assert.equal(run("check-pr HEAD", 1)[0].rule, "baseline");
  app("infra/install.sh", "#!/bin/bash\nset -euo pipefail\n");
  assert.equal(run("architecture", 1)[0].rule, "stale");
  assert.deepEqual(run("architecture demo --prune", 0), []);
  assert.deepEqual(run("check-pr HEAD", 0), []);
});

test("sparse checks preserve exceptions for omitted applications", (t) => {
  const { put, git, setBaseline, run, cwd } = fixture(t);
  const other = {
    file: "applications/b/book/README.md",
    rule: "readme",
    code: "README.md",
  };
  put(other.file, "");
  put(
    "applications/b/book/application.json",
    JSON.stringify({ id: "book", version: "1" }),
  );
  setBaseline([other]);
  git("init", "-q");
  git("add", ".");
  git(
    "-c",
    "user.name=Fixture",
    "-c",
    "user.email=test@example.invalid",
    "commit",
    "-qm",
    "base",
  );
  git("sparse-checkout", "set", ".development", "tools", "applications/d/demo");

  assert.deepEqual(run("architecture demo --prune", 0), []);
  const result = spawnSync("tools/marketplace", ["architecture", "--prune"], {
    cwd,
    encoding: "utf8",
  });
  assert.equal(result.status, 1);
  assert.match(result.stderr, /sparse checkout/);
  git(
    "diff",
    "--exit-code",
    "--",
    ".development/guardrails/architecture-baseline.json",
  );
  git("sparse-checkout", "disable");
  assert.deepEqual(run("architecture", 0), []);
});

test("script boundaries cover host, container and infrastructure at any depth", (t) => {
  const { app, run } = fixture(t);
  const scripts = [
    "backend/internal/containerio/write-settings.js",
    "backend/container/internal/settings/migrate.ts",
    "backend/internal/settings/save.sh",
    "infra/migrate-settings.cjs",
    "infra/nested/payload.test.mjs",
    "infra/deep/client.JSX",
    "infra/tool.CTS",
    "infra/index.tsx",
  ];
  for (const path of scripts) app(path, "throw Error('never run')");
  app("tests/install.test.mjs", "throw Error('never run')");
  app("infra/settings.json", '{"extensions": ["editor.js"]}');
  app("backend/internal/config/default.md", "Example: node -e 'example()'");
  app("backend/internal/config/settings.json", "{}");
  const failures = run("architecture demo", 1);
  assert.deepEqual(
    failures.map((p) => p.file).sort(),
    scripts.map((path) => "applications/d/demo/" + path).sort(),
  );
  for (const p of failures) {
    assert.equal(
      p.rule,
      p.file.includes("/backend/") ? "backend-language" : "infra-javascript",
    );
    assert.ok(
      readFileSync(p.guardrail.path, "utf8").includes(p.guardrail.quote),
    );
  }
});

test("infrastructure rejects executable JavaScript even without a JS suffix", (t) => {
  const { app, run } = fixture(t);
  const bash = "#!/bin/bash\nset -euo pipefail\n";
  app("infra/install.sh", bash + "node --version\n# node -e 'comment'\n");
  assert.deepEqual(run("architecture demo", 0), []);
  app(
    "infra/remote-open.html",
    "<title>Editor</title>\n<script type=module>open()</script>",
  );
  app("infra/cli", "#!/usr/bin/env -S node --no-warnings\n");
  app("infra/install.sh", bash + "node -e 'run()'");
  app("infra/preinstall.sh", bash + "node --eval='run()'");
  app("infra/post.sh", bash + "node - <<'JS'\nrun()\nJS");
  app("infra/module.sh", bash + "node --input-type=module -e 'run()'");
  app("infra/probe.sh", bash + '"$node_binary" -p process.versions.node');
  const failures = run("architecture demo", 1);
  assert.ok(failures.every((p) => p.rule === "infra-javascript"));
  assert.deepEqual(failures.map((p) => p.line).sort(), [1, 2, 3, 3, 3, 3, 3]);
});

test("architecture inspects packaged installer scripts even when source was removed", (t) => {
  const { app, run, cwd } = fixture(t);
  const dir = join(cwd, "applications/d/demo");
  function pack(file, content) {
    app(file, content);
    execFileSync("tar", ["-czf", "infra/payload.tar.gz", file], { cwd: dir });
    rmSync(join(dir, file));
  }
  pack("infra/cli", "#!/bin/bash\nset -euo pipefail\n");
  assert.deepEqual(run("architecture demo", 0), []);
  pack("infra/migration.CJS", "migrate()");
  assert.equal(run("architecture demo", 1)[0].rule, "infra-javascript");
  pack("infra/open.html", "<script>open()</script>");
  assert.equal(run("architecture demo", 1)[0].rule, "infra-javascript");
  app("infra/payload.tar.gz", "broken");
  assert.equal(run("architecture demo", 1)[0].rule, "infra-payload");
});

test("the entry registers features without running application logic", (t) => {
  const { app, run } = fixture(t);
  app("ui/scripts/main.js", "export function mount() {}");
  assert.deepEqual(
    run("architecture demo", 1)
      .map((p) => p.rule)
      .sort(),
    ["ui-entry", "ui-wiring"],
  );
  app(
    "ui/scripts/main.js",
    "export default function activate(remote) {\n document.createElement('p');\n remote.backend.call('load');\n}",
  );
  const failures = run("architecture demo", 1);
  assert.deepEqual(
    failures.map((p) => [p.rule, p.line]),
    [
      ["ui-wiring", 2],
      ["ui-wiring", 3],
    ],
  );
});

test("views, state and controllers respect the transport boundary", (t) => {
  const { app, run } = fixture(t);
  app(
    "ui/scripts/settings/api.js",
    "export const save = remote => remote.backend.call('settings')",
  );
  app(
    "ui/scripts/settings/controller.js",
    "import './api.js'; const message = 'fetch()'; // document",
  );
  app(
    "ui/scripts/settings/view.js",
    "// fetch()\nimport './api.js';\nremote.backend?.call('settings')",
  );
  app(
    "ui/scripts/settings/state.js",
    "import './view.js';\nwindow.location;\nfetch('/settings')",
  );
  app("ui/scripts/editor/controller.js", "new WebSocket(url)");
  app("ui/scripts/settings/validation.js", "document.querySelector('input')");
  const failures = run("architecture demo", 1);
  assert.deepEqual(failures.map((p) => p.rule).sort(), [
    "ui-api",
    "ui-state",
    "ui-state",
    "ui-state",
    "ui-state",
    "ui-view",
    "ui-view",
  ]);
  assert.ok(
    failures.every((p) => p.guardrail.path.endsWith("frontend/README.md")),
  );
});

test("imports check literal dynamic targets, re-exports, tests and cycles", (t) => {
  const { app, run } = fixture(t);
  app("ui/scripts/a.js", "export * from './b.js'");
  app(
    "ui/scripts/b.js",
    "import('./a.js');\nimport(path);\nimport('./b.test.mjs');\nimport('../tests/browser.test.mjs');\nimport('https://example.test/other.js');\nimport('../../backend/foo.js');",
  );
  app("ui/scripts/b.test.mjs", "import 'node:test'");
  app("ui/tests/browser.test.mjs", "import 'node:test'");
  const failures = run("architecture demo", 1);
  assert.deepEqual(failures.map((p) => p.rule).sort(), [
    "ui-cycle",
    "ui-import",
    "ui-import",
    "ui-import",
    "ui-test",
    "ui-test",
  ]);
  assert.match(
    failures.find((p) => p.rule === "ui-cycle").code,
    /a.js.*b.js.*a.js/,
  );
});

test("layout keeps vendor code, tests, styles and feature code distinct", (t) => {
  const { app, run } = fixture(t);
  app("ui/vendor/unlicensed/index.js", "");
  app("ui/scripts/vendor/lib.js", "vendor");
  app("ui/scripts/utils.js", "export const value = 2;");
  app("ui/scripts/x.test.js", "import 'node:test'");
  app("ui/assets/code.js", "export const value = 2");
  app("ui/scripts/style.css", ".demo {}");
  app("ui/scripts/broken.js", "const =");
  app(
    "ui/scripts/layout.js",
    "panel.style.top = top + 'px';\npanel.style.cssText = 'width:100%';",
  );
  const failures = run("architecture demo", 1);
  assert.deepEqual(failures.map((p) => p.rule).sort(), [
    "ui-layout",
    "ui-layout",
    "ui-style",
    "ui-style",
    "ui-syntax",
    "ui-test",
    "ui-vendor",
    "ui-vendor",
  ]);
});

test("check each CSS selector, nested media rules and explicit style paths", (t) => {
  const { app, run } = fixture(t);
  app(
    "ui/style/demo.css",
    ".demo__panel button, .remote-demo:hover {color: rgb(var(--fg))}\n@keyframes demo-spin {to{opacity:0}}",
  );
  assert.deepEqual(run("architecture demo", 0), []);
  app(
    "ui/style/other.css",
    "@media (width < 400px) {\n.demo, body { color: red }\n.demo + div, .demo2 {color: pink}\n}",
  );
  app(
    "application.json",
    JSON.stringify({
      id: "demo",
      version: "1",
      ui: { entry: "scripts/main.js", styles: ["style/missing.css"] },
    }),
  );
  const failures = run("architecture demo", 1);
  assert.deepEqual(
    failures.filter((p) => p.rule === "ui-scope").map((p) => p.line),
    [2, 3, 3],
  );
  assert.deepEqual(
    failures.filter((p) => p.rule === "ui-style").map((p) => p.code),
    [
      "style/missing.css",
      "stylesheet not loaded by the manifest",
      "stylesheet not loaded by the manifest",
    ],
  );
});
