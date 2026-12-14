import assert from "node:assert/strict";
import test from "node:test";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import {
  KeyboardInput,
  keysymFor,
  textChange,
} from "../../../../ui/scripts/keyboard/input.js";

test("typing, deleting and autocorrect become the right edits", () => {
  assert.deepEqual(textChange("___", "___a"), { removed: 0, added: ["a"] });
  assert.deepEqual(textChange("___ab", "___a"), { removed: 1, added: [] });
  assert.deepEqual(
    textChange("___teh", "___the "),
    { removed: 2, added: ["h", "e", " "] },
    "autocorrect rewrites the word",
  );
  assert.deepEqual(
    textChange("___", "___👍"),
    { removed: 0, added: ["👍"] },
    "emoji are one character",
  );
});

test("characters map to X keysyms", () => {
  assert.equal(keysymFor("a"), 0x61);
  assert.equal(keysymFor("A"), 0x41);
  assert.equal(keysymFor("é"), 0xe9, "Latin-1 keysyms equal their code point");
  assert.equal(
    keysymFor("ب"),
    0x01000628,
    "other scripts use the Unicode keysym range",
  );
  assert.equal(keysymFor("👍"), 0x0101f44d);
  assert.equal(keysymFor("\n"), 0xff0d, "a new line is Return");
  assert.equal(keysymFor("\u0007"), 0, "control characters are not typed");
});

test("the mobile keyboard translates edits, composition and paste separately", (t) => {
  const { host } = mountDOM(t);
  const keys = [],
    pasted = [];
  const client = { sendKey: (...args) => keys.push(args) };
  const keyboard = new KeyboardInput(
    host,
    () => client,
    (text) => pasted.push(text),
  );
  keyboard.toggle();
  const field = host.querySelector("textarea");
  assert.equal(document.activeElement, field);
  assert.equal(client.focusOnClick, false);
  field.value += "a";
  field.dispatchEvent(new Event("input"));
  field.value = field.value.slice(0, -1);
  field.dispatchEvent(new Event("input"));
  for (const isComposing of [true, false])
    field.dispatchEvent(
      new KeyboardEvent("keydown", {
        key: "Enter",
        code: "Enter",
        isComposing,
      }),
    );
  field.dispatchEvent(
    Object.assign(new Event("paste"), {
      clipboardData: { getData: () => "a paste" },
    }),
  );
  assert.deepEqual(keys, [
    [97, null],
    [0xff08, "Backspace"],
    [0xff0d, "Enter"],
  ]);
  assert.deepEqual(pasted, ["a paste"]);
  keyboard.toggle();
  assert.ok(client.focusOnClick);
  keyboard.dispose();
  assert.equal(host.childElementCount, 0);
});
