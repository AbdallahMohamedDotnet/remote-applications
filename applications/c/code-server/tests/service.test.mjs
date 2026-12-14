import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import test from "node:test";

test("the service supplies a home to editor extensions without a login shell", () => {
  const { service } = JSON.parse(readFileSync(new URL("../application.json", import.meta.url)));
  const [command, ...args] = service.command;
  assert.deepEqual(args.splice(-2), ["/usr/bin/code-server", "/workspace"]);
  const home = execFileSync(command, [...args, "/usr/bin/printenv", "HOME"], {
    env: {},
    encoding: "utf8",
  });
  assert.equal(home.trim(), "/root");
});
