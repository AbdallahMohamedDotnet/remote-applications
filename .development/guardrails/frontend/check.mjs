import { posix as path } from "node:path";
import { SourceTextModule } from "node:vm";

export function checkUI(file, source, files, ui, add) {
  let module;
  try {
    module = new SourceTextModule(source);
  } catch (error) {
    if (!(error instanceof SyntaxError)) throw error;
    add(file, "ui-syntax", error.message);
    return;
  }
  for (const spec of module.dependencySpecifiers) {
    let target;
    try {
      const url = new URL(spec, "https://app.invalid/" + file);
      target = path.normalize(decodeURIComponent(url.pathname.slice(1)));
    } catch {
      /* malformed URL */
    }
    if (
      !/^\.\.?\//.test(spec) ||
      !target?.startsWith(ui) ||
      !files.has(target)
    ) {
      const line = source
        .split("\n")
        .findIndex(
          (row) =>
            row.includes('"' + spec + '"') || row.includes("'" + spec + "'"),
        );
      add(file, "ui-import", spec, Math.max(1, line + 1));
    }
  }
}
