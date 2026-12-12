import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { scrollBehavior } from "../src/lib/motion.ts";

// A window whose matchMedia answers only the reduced motion query, and records what was asked.
function fakeWindow(reduce) {
  const asked = [];
  return {
    asked,
    matchMedia: (q) => { asked.push(q); return { matches: reduce && q === "(prefers-reduced-motion: reduce)" }; },
  };
}

const hadWindow = "window" in globalThis;
const originalWindow = globalThis.window;

afterEach(() => {
  if (hadWindow) globalThis.window = originalWindow;
  else delete globalThis.window;
});

describe("scrollBehavior", () => {
  it("jumps when the system asks for reduced motion", () => {
    const win = (globalThis.window = fakeWindow(true));
    const behavior = scrollBehavior();
    assert.equal(behavior, "auto");
    assert.deepEqual(win.asked, ["(prefers-reduced-motion: reduce)"]);
  });

  it("scrolls smoothly with no preference", () => {
    globalThis.window = fakeWindow(false);
    const behavior = scrollBehavior();
    assert.equal(behavior, "smooth");
  });

  it("does not throw without matchMedia or without a window", () => {
    globalThis.window = {};
    assert.equal(scrollBehavior(), "smooth");
    delete globalThis.window;
    assert.equal(scrollBehavior(), "smooth");
  });
});
