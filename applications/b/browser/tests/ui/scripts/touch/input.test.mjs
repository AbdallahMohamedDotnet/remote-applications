import test from "node:test";
import assert from "node:assert/strict";
import { mountDOM } from "../../../../../../../.development/guardrails/tests/dom.mjs";
import { TouchInput } from "../../../../ui/scripts/touch/input.js";

test("a tap releases on the capture overlay, while a swipe scrolls and coasts", async (t) => {
  const { host } = mountDOM(t);
  const canvas = document.createElement("canvas");
  host.append(canvas);
  document.elementFromPoint = () => host;
  const input = new TouchInput(host);
  const clicks = [],
    scroll = [];
  canvas.onmousedown = (e) => clicks.push(["down", e.clientX]);
  host.onmouseup = (e) => clicks.push(["up", e.clientX]);
  canvas.onwheel = (e) => scroll.push(e.deltaY);
  function touch(type, y) {
    const event = Object.assign(new Event(type, { cancelable: true }), {
      touches: y === undefined ? [] : [{ clientX: 5, clientY: y }],
    });
    assert.equal(canvas.dispatchEvent(event), false);
  }
  touch("touchstart", 50);
  touch("touchmove", 51);
  touch("touchend");
  assert.deepEqual(clicks, [
    ["down", 5],
    ["up", 5],
  ]);
  assert.equal(scroll.length, 0);
  touch("touchstart", 100);
  touch("touchmove", 20);
  touch("touchend");
  await new Promise(requestAnimationFrame);
  assert.ok(scroll.length >= 2);
  assert.ok(scroll.every((delta) => delta > 0));
  assert.equal(clicks.length, 2);
  input.dispose();
  assert.ok(
    canvas.dispatchEvent(new Event("touchcancel", { cancelable: true })),
  );
});
