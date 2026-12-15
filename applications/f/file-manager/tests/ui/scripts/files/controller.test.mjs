import test from "node:test";
import assert from "node:assert/strict";
import { setImmediate as tick } from "node:timers/promises";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { mountFilesDrawer } from "../../../../ui/scripts/files/controller.js";
import { createFilesApi } from "../../../../ui/scripts/files/api.js";
import { createFileBrowser } from "../../../../ui/scripts/files/service.js";
import { createFileBrowserState } from "../../../../ui/scripts/files/state.js";
import {
  createFileBrowserView,
  createFilesLayout,
} from "../../../../ui/scripts/files/view.js";

test("nested listings open workspace files and download folders without toggling them", async (t) => {
  const { host } = mountDOM(t);
  const files = [
    { path: "src/a b.txt", name: "a b.txt", size: 2048 },
    { path: "../unsafe", name: "unsafe" },
  ];
  const calls = [],
    opened = [],
    downloads = [];
  const api = createFilesApi(
    {
      backend: {
        async fetch(route, options) {
          calls.push([route, options]);
          if (route === "archive")
            return Response.json({ path: "downloads/src.zip" });
          return Response.json({
            entries: options.query
              ? files
              : [{ isDir: true, path: "src", name: "src" }],
          });
        },
      },
    },
    { projectId: "project", chatId: "chat/1" },
  );
  let ready,
    stopped = false,
    refresh;
  const dispose = mountFilesDrawer(
    host,
    { setStatus() {}, setActions: (actions) => (refresh = actions[0]) },
    {
      api,
      createLayout: createFilesLayout,
      createView: createFileBrowserView,
      createBrowser: (api, render) =>
        createFileBrowser(api, createFileBrowserState(render), (url) =>
          downloads.push(url),
        ),
      createFileOpener: (_, blocked) => (path) => {
        opened.push(path);
        blocked(path, "https://remote.test/open");
      },
      whenSettled: (_, fn) => {
        ready = fn;
        return () => {
          stopped = true;
        };
      },
    },
  );
  await tick();
  assert.equal(host.querySelector(".row"), null);
  ready();
  host.querySelector(".row").click();
  await tick();
  assert.equal(calls[1][1].query.path, "src");
  assert.equal(calls[1][1].projectId, "project");
  assert.match(host.textContent, /2.0 KB/);
  const row = (path) => host.querySelector('[data-path="' + path + '"] > .row');
  assert.equal(
    row("src/a b.txt").querySelector("a").getAttribute("href"),
    "/api/chats/chat%2F1/files/download?path=src%2Fa%20b.txt",
  );
  row("../unsafe").click();
  assert.deepEqual(opened, []);
  row("src/a b.txt").dispatchEvent(
    new KeyboardEvent("keydown", { key: "Enter" }),
  );
  assert.deepEqual(opened, ["src/a b.txt"]);
  assert.equal(host.querySelector(".warning a").rel, "noopener");
  row("src").querySelector("button.download").click();
  await tick();
  assert.equal(calls.at(-1)[1].method, "POST");
  assert.deepEqual(downloads, [
    "/api/chats/chat%2F1/files/download?path=downloads%2Fsrc.zip",
  ]);
  assert.equal(row("src").getAttribute("aria-expanded"), "true");
  const search = host.querySelector(".search-input");
  search.value = "abc";
  search.dispatchEvent(new Event("input"));
  host.querySelector(".search-clear").click();
  assert.equal(search.value, "");
  assert.equal(document.activeElement, search);
  refresh.onClick();
  await tick();
  assert.equal(row("src").getAttribute("aria-expanded"), "false");
  dispose();
  assert.ok(stopped);
  assert.equal(host.childElementCount, 0);
});
