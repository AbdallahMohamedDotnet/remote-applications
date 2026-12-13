import { readFileSync } from "node:fs";
import { posix as path } from "node:path";
import { parse } from "acorn";
import { simple } from "acorn-walk";
import { checkResponsibilities, role } from "./roles.mjs";
import { checkStyles } from "./styles.mjs";

const read = (file) => readFileSync(file, "utf8");
const isTest = (rel) => /(^|\/)tests?\/|\.(test|spec)\.m?js$/i.test(rel);
const script = /\.m?js$/;

export function checkUI(dir, id, declaration, files, add) {
  const ui = dir + "/ui/";
  const manifest = dir + "/application.json";
  const paths = new Set(
    [...files]
      .filter((file) => file.startsWith(ui))
      .map((file) => file.slice(ui.length)),
  );
  if (!paths.size && declaration == null) return;
  const entry = declaration?.entry ?? "scripts/main.js";
  if (entry !== "scripts/main.js" || !paths.has(entry))
    add(manifest, "ui-entry", String(entry));

  const graph = new Map();
  const licenses = new Set(
    [...paths]
      .filter(
        (rel) =>
          /^vendor\/(.*\/)?licen[cs]e(\.(txt|md))?$/i.test(rel) &&
          read(ui + rel).trim(),
      )
      .map((rel) => path.dirname(rel)),
  );
  for (const rel of paths) {
    const file = ui + rel;
    if (rel.startsWith("vendor/")) {
      let parent = path.dirname(rel);
      while (parent !== "vendor" && !licenses.has(parent))
        parent = path.dirname(parent);
      if (!licenses.has(parent))
        add(file, "ui-vendor", "missing vendor license");
      continue;
    }
    if (/(^|\/)vendor\//.test(rel)) {
      add(file, "ui-vendor", rel);
      continue;
    }
    if (rel.startsWith("tests/")) continue;
    if (rel.endsWith(".css")) {
      if (!rel.startsWith("style/")) add(file, "ui-style", rel);
      checkStyles(file, read(file), id, add);
      continue;
    }
    if (!script.test(rel)) {
      if (
        !/^(assets\/|views\/.+\.html$|config\.json$)/.test(rel) ||
        /\.[cm]?[jt]sx?$/i.test(rel)
      )
        add(file, "ui-layout", rel);
      continue;
    }
    if (
      !rel.startsWith("scripts/") ||
      /\/(utils?|helpers?|common)(\/|\.m?js$)/i.test(rel)
    )
      add(file, "ui-layout", rel);
    if (isTest(rel)) {
      if (!rel.endsWith(".test.mjs")) add(file, "ui-test", rel);
      continue;
    }
    const report = (node, rule, code) =>
      add(file, rule, code, node.loc.start.line);
    let tree;
    try {
      tree = parse(read(file), {
        sourceType: "module",
        ecmaVersion: "latest",
        locations: true,
      });
    } catch (error) {
      if (!(error instanceof SyntaxError)) throw error;
      add(file, "ui-syntax", error.message, error.loc.line);
      continue;
    }
    const owner = rel === entry ? "entry" : role(rel);
    checkResponsibilities(tree, owner, report);
    const edges = [];
    graph.set(rel, edges);
    function dependency({ source }) {
      if (!source) return;
      const spec = source.value;
      let target;
      if (
        typeof spec === "string" &&
        /^\.\.?\//.test(spec) &&
        !/[\\?#]/.test(spec)
      ) {
        try {
          target = path.normalize(
            path.join(path.dirname(rel), decodeURIComponent(spec)),
          );
        } catch {
          /* malformed URL */
        }
      }
      if (
        !paths.has(target) ||
        !(script.test(target) || target.endsWith(".json"))
      ) {
        report(source, "ui-import", spec ?? "computed import");
        return;
      }
      if (isTest(target)) report(source, "ui-test", target);
      if (owner === "view" && ["api", "controller"].includes(role(target)))
        report(source, "ui-view", target);
      if (
        owner === "state" &&
        ["api", "controller", "view"].includes(role(target))
      )
        report(source, "ui-state", target);
      edges.push({ target, line: source.loc.start.line });
    }
    simple(tree, {
      ImportDeclaration: dependency,
      ExportNamedDeclaration: dependency,
      ExportAllDeclaration: dependency,
      ImportExpression: dependency,
    });
  }
  checkCycles(graph, ui, add);
  // Remote discovers direct style/*.css children only if styles is omitted.
  const styles =
    declaration?.styles ??
    [...paths].filter((rel) => /^style\/[^/]+\.css$/.test(rel));
  if (!Array.isArray(styles)) {
    add(manifest, "ui-style", "ui.styles must be an array");
    return;
  }
  for (const style of styles) {
    if (!paths.has(style) || !/^(style|vendor)\/.+\.css$/.test(style))
      add(manifest, "ui-style", String(style));
  }
  for (const rel of paths) {
    if (
      rel.startsWith("style/") &&
      rel.endsWith(".css") &&
      !styles.includes(rel)
    )
      add(ui + rel, "ui-style", "stylesheet not loaded by the manifest");
  }
}

function checkCycles(graph, ui, add) {
  const visited = new Set();
  const active = new Set();
  function visit(file) {
    if (visited.has(file)) return;
    visited.add(file);
    active.add(file);
    for (const { target, line } of graph.get(file) ?? []) {
      if (active.has(target)) {
        const stack = [...active];
        add(
          ui + file,
          "ui-cycle",
          [...stack.slice(stack.indexOf(target)), target].join(" → "),
          line,
        );
      } else visit(target);
    }
    active.delete(file);
  }
  for (const file of graph.keys()) visit(file);
}
