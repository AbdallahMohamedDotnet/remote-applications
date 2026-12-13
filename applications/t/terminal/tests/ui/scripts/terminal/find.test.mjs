import test from "node:test";
import assert from "node:assert/strict";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { createTerminalFind } from "../../../../ui/scripts/terminal/find.js";

test("Ctrl+F starts incremental search, steps both ways and restores focus on Escape", (t) => {
  const { host } = mountDOM(t);
  host.innerHTML =
    '<div class="find" hidden><input class="find-input"><span class="find-status"></span><button class="find-previous"></button><button class="find-next"></button><button class="find-close"></button></div>';
  const find = createTerminalFind(host, () => true);
  let shortcut,
    results,
    focused = false,
    disposed = false;
  const moves = [];
  find.bind(
    {
      attachCustomKeyEventHandler: (fn) => (shortcut = fn),
      clearSelection() {},
      focus: () => (focused = true),
    },
    {
      onDidChangeResults(fn) {
        results = fn;
        return {
          dispose() {
            disposed = true;
          },
        };
      },
      findNext: (term, options) =>
        moves.push(options.incremental ? "type " + term : "next " + term),
      findPrevious: (term) => moves.push("previous " + term),
      clearDecorations() {},
    },
  );
  const key = (key, options = {}) =>
    new KeyboardEvent("keydown", { key, cancelable: true, ...options });
  assert.ok(shortcut(key("f")));
  assert.equal(shortcut(key("f", { ctrlKey: true })), false);
  const input = host.querySelector("input");
  assert.equal(document.activeElement, input);
  input.value = "hello";
  input.dispatchEvent(new Event("input"));
  const status = host.querySelector(".find-status");
  results({ resultIndex: -1, resultCount: 0 });
  assert.equal(status.textContent, "No results");
  assert.ok(host.querySelector(".find-next").disabled);
  results({ resultIndex: 1, resultCount: 3 });
  assert.equal(status.textContent, "2 of 3");
  input.dispatchEvent(key("Enter"));
  input.dispatchEvent(key("Enter", { shiftKey: true }));
  host.querySelector(".find-next").click();
  host.querySelector(".find-previous").click();
  assert.deepEqual(moves, [
    "type hello",
    "next hello",
    "previous hello",
    "next hello",
    "previous hello",
  ]);
  input.value = "";
  input.dispatchEvent(new Event("input"));
  assert.equal(status.textContent, "");
  input.dispatchEvent(key("Escape"));
  assert.ok(host.querySelector(".find").hidden);
  assert.ok(focused);
  find.dispose();
  assert.ok(disposed);
});
