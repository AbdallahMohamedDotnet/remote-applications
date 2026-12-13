import assert from "node:assert/strict";
import test from "node:test";
import { fileIdeUrl } from "../../../../ui/scripts/editor/urls.js";

test("file links preserve paths and positions on the current project subdomain", () => {
  for (const slug of ["gamerhead", "other-project"]) {
    const destination = new URL(
      fileIdeUrl(
        {
          cwd: `/var/lib/remote/projects/${slug}/workspace/src`,
          path: "/workspace/src/a #ü%.ts",
          line: 12,
          column: 3,
        },
        true,
        "code",
        "https://remote.example.test",
      ),
    );
    assert.equal(
      destination.origin,
      `https://code--${slug}.remote.example.test`,
    );
    assert.equal(destination.pathname, "/");
    assert.equal(destination.searchParams.get("folder"), "/workspace/src");
    assert.deepEqual(JSON.parse(destination.searchParams.get("payload")), [
      [
        "openFile",
        `vscode-remote://${destination.host}/workspace/src/a%20%23%C3%BC%25.ts:12:3`,
      ],
      ["gotoLineMode", "true"],
    ]);
  }
});

test("a colon in a filename does not enable line mode, and a custom port survives", () => {
  const request = {
    cwd: "/var/lib/remote/projects/gamerhead/workspace",
    path: "/workspace/a:12.md",
  };
  const url = new URL(
    fileIdeUrl(request, true, "code", "https://remote.test:8443"),
  );
  assert.deepEqual(JSON.parse(url.searchParams.get("payload")), [
    [
      "openFile",
      "vscode-remote://code--gamerhead.remote.test:8443/workspace/a%3A12.md",
    ],
  ]);
});

test("rejects invalid workspaces and files before constructing an editor link", () => {
  const open = (cwd, path) =>
    fileIdeUrl({ cwd, path }, true, "code", "https://remote.test");
  const cwd = "/var/lib/remote/projects/gamerhead/workspace";
  for (const file of ["/etc/passwd", "https://evil.test/a", undefined])
    assert.equal(open(cwd, file), null);
  assert.equal(open("//evil.test", "/workspace/a"), null);
  assert.equal(
    new URL(open(cwd, "/workspace")).searchParams.has("payload"),
    false,
  );
});
