import assert from "node:assert/strict";
import test from "node:test";
import { codeServerFileUrl, scratchFileUrl } from "../../../../ui/scripts/opening/urls.js";
import { codeServerRunning } from "../../../../ui/scripts/applications/api.js";
import { fileAction } from "../../../../ui/scripts/opening/model.js";

const origin = "https://remote.example.com";

// Expected links are the ones Code Server's ui/scripts/editor/urls.js
// fileIdeUrl builds. Code Server is a separate application, so its output is
// pinned here instead of imported.
test("Code Server file links match the ones Code Server builds", () => {
  for (const suffix of ["", "/src"]) {
    const cwd = "/var/lib/remote/projects/alpha/workspace" + suffix;
    const url = new URL(codeServerFileUrl(cwd, "/workspace/src/app #1.go", origin));
    assert.equal(url.origin, "https://code--alpha.remote.example.com");
    assert.equal(url.pathname, "/");
    assert.equal(url.searchParams.get("folder"), "/workspace" + suffix);
    assert.equal(url.searchParams.get("file"), "/workspace/src/app #1.go");
    assert.deepEqual(JSON.parse(url.searchParams.get("payload")), [
      ["openFile", "vscode-remote://code--alpha.remote.example.com/workspace/src/app%20%231.go"],
    ]);
  }
  assert.equal(codeServerFileUrl("/tmp", "/workspace/a.go", origin), null);
});

test("files are viewed, edited or downloaded as Remote decides", () => {
  assert.equal(fileAction("/workspace/photo.PNG"), "media");
  assert.equal(fileAction("/workspace/doc.pdf"), "media");
  assert.equal(fileAction("/workspace/src/app.go"), "editor");
  assert.equal(fileAction("/workspace/README"), "editor");
  assert.equal(fileAction("/workspace/build.tar"), "download");
  assert.equal(fileAction("/workspace/clip.mkv"), "download");
});

test("Scratch Tab links name the chat and the container path", () => {
  assert.equal(
    scratchFileUrl("c 1", "/workspace/src/app.go"),
    "/api/chats/c%201/ide-open?scratch=1&path=%2Fworkspace%2Fsrc%2Fapp.go",
  );
});

test("Code Server counts only while it runs in the project", async () => {
  const reply = (instances, ok = true) => async (url) => {
    assert.equal(url, "/api/projects/p1/applications");
    return { ok, json: async () => instances };
  };
  assert.equal(
    await codeServerRunning("p1", reply([{ applicationId: "code-server", status: "running" }])),
    true,
  );
  assert.equal(
    await codeServerRunning("p1", reply([{ applicationId: "code-server", status: "stopped" }])),
    false,
  );
  assert.equal(await codeServerRunning("p1", reply([], false)), false);
  assert.equal(
    await codeServerRunning("p1", async () => {
      throw new Error("offline");
    }),
    false,
  );
  assert.equal(await codeServerRunning(undefined, reply([])), false);
});
