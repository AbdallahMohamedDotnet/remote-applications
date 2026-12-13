import { simple } from "acorn-walk";

export function role(path) {
  const name = path
    .split("/")
    .pop()
    .replace(/\.m?js$/, "");
  if (/^(api|.*Api)$/.test(name) || path.includes("/api/")) return "api";
  if (/^(view|.*View)$/.test(name) || path.includes("/presentation/"))
    return "view";
  if (/^(state|validation|.*State)$/.test(name) || path.includes("/state/"))
    return "state";
  if (
    /^(controller|.*Controller)$/.test(name) ||
    path.includes("/controllers/")
  )
    return "controller";
  return "feature";
}

function checkEntry(tree, report) {
  let count = 0;
  for (const item of tree.body) {
    const node = item.declaration ?? item;
    if (item.type === "ImportDeclaration") continue;
    if (
      item.type === "VariableDeclaration" &&
      item.kind === "const" &&
      item.declarations.every(({ init }) => init?.type === "Literal")
    )
      continue;
    if (
      node.type === "FunctionDeclaration" &&
      node.id?.name === "activate" &&
      ["ExportDefaultDeclaration", "ExportNamedDeclaration"].includes(item.type)
    ) {
      count++;
      continue;
    }
    report(item, "ui-wiring", node.id?.name ?? node.type);
  }
  if (count !== 1)
    report(tree, "ui-entry", "expected one exported activate function");
}

function name(node) {
  if (!node) return;
  if (node.type === "Identifier") return node.name;
  if (node.type === "MemberExpression")
    return node.computed ? node.property.value : node.property.name;
}

function fixed(node) {
  return (
    node?.type === "Literal" ||
    (node?.type === "TemplateLiteral" && node.expressions.length === 0) ||
    (node?.type === "BinaryExpression" &&
      node.operator === "+" &&
      fixed(node.left) &&
      fixed(node.right))
  );
}

export function checkResponsibilities(tree, owner, report) {
  if (owner === "entry") checkEntry(tree, report);
  const restricted = { entry: "ui-wiring", view: "ui-view", state: "ui-state" }[
    owner
  ];
  function checkRequest(node) {
    const callee = node.callee;
    const method = name(callee);
    if (
      (method === "createElement" && node.arguments[0]?.value === "style") ||
      (method === "setAttribute" &&
        node.arguments[0]?.value === "style" &&
        fixed(node.arguments[1]))
    )
      report(node, "ui-style", "inline style");
    if (
      ["fetch", "WebSocket", "EventSource", "XMLHttpRequest"].includes(
        method,
      ) ||
      (["call", "describe", "url"].includes(method) &&
        name(callee.object) === "backend")
    ) {
      if (owner !== "api") report(node, restricted ?? "ui-api", method);
    }
  }
  simple(tree, {
    CallExpression: checkRequest,
    NewExpression: checkRequest,
    AssignmentExpression(node) {
      if (
        node.left.type === "MemberExpression" &&
        (name(node.left) === "style" || name(node.left.object) === "style") &&
        fixed(node.right)
      )
        report(node, "ui-style", "inline style");
    },
    Identifier(node) {
      if (
        owner === "state" &&
        [
          "document",
          "window",
          "navigator",
          "localStorage",
          "sessionStorage",
        ].includes(node.name)
      )
        report(node, "ui-state", node.name);
      if (owner === "entry" && node.name === "document")
        report(node, "ui-wiring", "document");
    },
    MemberExpression(node) {
      const key = name(node);
      if (
        (owner === "entry" || owner === "state") &&
        name(node.object) !== "document" &&
        [
          "innerHTML",
          "textContent",
          "appendChild",
          "replaceChildren",
          "querySelector",
          "createElement",
        ].includes(key)
      )
        report(node, restricted, key);
    },
  });
}
