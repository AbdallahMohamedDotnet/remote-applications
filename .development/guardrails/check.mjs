import { execFileSync } from "node:child_process";
import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { checkUI } from "./frontend/check.mjs";
import { checkScriptBoundary } from "./script-boundaries.mjs";
import { checkScript } from "./infrastructure/check.mjs";
import { pathToFileURL } from "node:url";

const root = ".development/guardrails";
const baselineFile = root + "/architecture-baseline.json";
const idPattern = /^[a-z0-9][a-z0-9-]*$/;
const read = (file) => readFileSync(file, "utf8");

// The guide itself supplies the fix and the quote for review comments.
function guides() {
  const rules = new Map();
  for (const area of ["application", "backend", "frontend", "infrastructure"]) {
    const file = root + "/" + area + "/README.md";
    let section;
    for (const line of read(file).split("\n")) {
      if (line.startsWith("## ")) section = line.slice(3);
      const match = /^- `([a-z-]+)` (.+)$/.exec(line);
      if (!match) continue;
      const [, rule, quote] = match;
      if (!section || rules.has(rule)) throw Error("Invalid guideline " + rule);
      rules.set(rule, {
        quote,
        section,
        path: file,
        anchor: section.toLowerCase(),
        guide: area + " guardrails",
      });
    }
  }
  return rules;
}

function checkApplication(dir, name, go, add) {
  const files = new Set();
  function walk(folder) {
    for (const entry of readdirSync(folder, { withFileTypes: true })) {
      const file = folder + "/" + entry.name;
      if (!entry.isDirectory() && !entry.isFile()) {
        add(file, "regular-files", entry.name);
        continue;
      }
      if (
        folder === dir &&
        !(
          entry.isDirectory()
            ? ["backend", "ui", "infra", "skills", "tests", "docs"]
            : ["README.md", "application.json"]
        ).includes(entry.name)
      )
        add(file, "layout", entry.name);
      if (entry.isDirectory()) walk(file);
      else files.add(file);
    }
  }
  walk(dir);
  const manifest = dir + "/application.json";
  const readme = dir + "/README.md";
  if (!files.has(readme) || !read(readme).trim())
    add(readme, "readme", "README.md");
  let app;
  if (files.has(manifest)) {
    try {
      app = JSON.parse(read(manifest));
    } catch (error) {
      add(manifest, "manifest", error.message);
    }
  }
  if (typeof app?.version !== "string" || !app.version.trim())
    add(manifest, "manifest", "version");
  if (app?.id !== name) add(manifest, "location", "id");
  const ui = dir + "/ui/";
  const entry = app?.ui?.entry;
  if (
    app?.ui &&
    (typeof entry !== "string" ||
      !/^scripts\/.+\.m?js$/.test(entry) ||
      !files.has(ui + entry))
  )
    add(manifest, "ui-entry", String(entry));
  const commands = new Set();
  let host = false,
    container = false;
  for (const file of files) {
    const rel = file.slice(dir.length + 1);
    if (rel.startsWith("infra/") || rel.startsWith("backend/"))
      checkScriptBoundary(file, rel, add);
    if (file.endsWith(".go")) {
      go.push(file);
      if (rel.startsWith("backend/container/")) {
        container = true;
        const cmd = /^backend\/container\/cmd\/([^/]+)\//.exec(rel);
        if (cmd) commands.add(cmd[1]);
      } else if (rel.startsWith("backend/")) host = true;
    }
    if (rel.startsWith("infra/") && file.endsWith(".sh"))
      checkScript(file, read(file), add);
    if (
      /^ui\/.*\.m?js$/.test(rel) &&
      !/\/(tests|vendor)\/|\.test\.m?js$/.test(rel)
    )
      checkUI(file, read(file), files, ui, add);
  }
  if ((host || app?.backend) && !files.has(dir + "/backend/main.go"))
    add(manifest, "entry", "missing backend/main.go");
  if (container && !commands.size)
    add(manifest, "entry", "missing container command");
  for (const cmd of commands) {
    const main = dir + "/backend/container/cmd/" + cmd + "/main.go";
    if (!files.has(main)) add(main, "entry", "missing command main.go");
  }
}
function scan(id) {
  const problems = [];
  const go = [];
  function add(file, rule, code, line = 1) {
    problems.push({ file, rule, code, line });
  }
  let found = false;
  for (const letter of readdirSync("applications", { withFileTypes: true })) {
    if (id && letter.name !== id[0]) continue;
    const group = "applications/" + letter.name;
    if (!letter.isDirectory() || !/^[a-z0-9]$/.test(letter.name)) {
      add(group, "location", letter.name);
      continue;
    }
    for (const entry of readdirSync(group, { withFileTypes: true })) {
      if (id && entry.name !== id) continue;
      const dir = group + "/" + entry.name;
      if (
        !entry.isDirectory() ||
        !idPattern.test(entry.name) ||
        entry.name[0] !== letter.name
      ) {
        add(dir, "location", entry.name);
        continue;
      }
      found = true;
      checkApplication(dir, entry.name, go, add);
    }
  }
  if (id && !found) throw Error("Application not found: " + id);
  if (go.length) {
    const output = execFileSync("go", ["run", ".", process.cwd()], {
      cwd: root + "/backend/architecture",
      input: JSON.stringify(go),
      encoding: "utf8",
      maxBuffer: 16 * 1024 * 1024,
    });
    problems.push(...JSON.parse(output));
  }
  return problems;
}

// Use file, rule and offending declaration/import as the identity. Moving a
// line must not change its status. Consume one allowance per occurrence.
export function compare(problems, baseline, id) {
  const key = (p) => JSON.stringify([p.file, p.rule, p.code]);
  const remaining = new Map();
  for (const p of baseline) {
    const k = key(p);
    remaining.set(k, (remaining.get(k) ?? 0) + 1);
  }
  const fresh = problems.filter((p) => {
    const k = key(p);
    if (!remaining.get(k)) return true;
    remaining.set(k, remaining.get(k) - 1);
    return false;
  });
  const stale = [];
  const kept = baseline.filter((p) => {
    const k = key(p);
    if (
      (id && !p.file.startsWith("applications/" + id[0] + "/" + id + "/")) ||
      !remaining.get(k)
    )
      return true;
    remaining.set(k, remaining.get(k) - 1);
    stale.push(p);
    return false;
  });
  return { fresh, stale, kept };
}

function main(args) {
  const all = args.includes("--all"),
    prune = args.includes("--prune");
  const ids = args.filter((arg) => !["--all", "--prune"].includes(arg));
  if (ids.length > 1 || ids.some((id) => !idPattern.test(id)))
    throw Error("Usage: tools/marketplace architecture [id] [--all] [--prune]");
  const id = ids[0];
  const rules = guides();
  const problems = scan(id);
  const baseline = JSON.parse(read(baselineFile));
  const { fresh, stale, kept } = compare(problems, baseline, id);
  if (prune && stale.length)
    writeFileSync(baselineFile, JSON.stringify(kept, null, 2) + "\n");
  const failures = [...fresh];
  if (!prune)
    for (const p of stale)
      failures.push({
        file: baselineFile,
        rule: "stale",
        code: p.file + " " + p.rule,
        fix: "Run tools/marketplace architecture --prune to remove this resolved exception.",
      });
  const base = process.env.ARCHITECTURE_BASE;
  // The rollout PR introduces the first baseline. All later PRs can only shrink it.
  if (
    base &&
    execFileSync("git", ["ls-tree", "--name-only", base, "--", baselineFile], {
      encoding: "utf8",
    }).trim()
  ) {
    const previous = execFileSync("git", ["show", base + ":" + baselineFile], {
      encoding: "utf8",
    });
    for (const p of compare(baseline, JSON.parse(previous)).fresh)
      failures.push({
        file: baselineFile,
        rule: "baseline",
        code: p.file + " " + p.rule,
        fix: "Remove the new exception and fix the source instead.",
      });
  }
  for (const p of failures) {
    p.title = "Architecture · " + p.rule;
    if (!p.fix) {
      p.guardrail = rules.get(p.rule);
      if (!p.guardrail) throw Error("Missing guideline for " + p.rule);
      p.why = "Found " + p.code + " in " + p.file + ".";
    }
  }
  if (process.env.ARCHITECTURE_REPORT)
    writeFileSync(
      process.env.ARCHITECTURE_REPORT,
      JSON.stringify({ problems: failures }),
    );
  if (all)
    for (const p of problems)
      if (!fresh.includes(p))
        console.log("Known", p.file + ":" + p.line, p.rule, p.code);
  for (const p of failures)
    console.error(
      p.file + ":" + (p.line ?? 1),
      p.rule,
      p.code,
      "—",
      p.fix ?? p.guardrail.quote,
    );
  console.log(
    "Architecture:",
    failures.length,
    "failure(s),",
    problems.length - fresh.length,
    "known,",
    prune ? stale.length : 0,
    "pruned.",
  );
  if (failures.length) process.exitCode = 1;
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    main(process.argv.slice(2));
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
