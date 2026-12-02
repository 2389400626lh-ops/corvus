import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { nextTabIndex } from "../src/lib/tabs.ts";

describe("nextTabIndex", () => {
  it("moves right and wraps from the last tab to the first", () => {
    assert.equal(nextTabIndex("ArrowRight", 0, 3), 1);
    assert.equal(nextTabIndex("ArrowRight", 2, 3), 0);
  });

  it("moves left and wraps from the first tab to the last", () => {
    assert.equal(nextTabIndex("ArrowLeft", 2, 3), 1);
    assert.equal(nextTabIndex("ArrowLeft", 0, 3), 2);
  });

  it("jumps to the first and last tab with Home and End", () => {
    assert.equal(nextTabIndex("Home", 2, 3), 0);
    assert.equal(nextTabIndex("End", 0, 3), 2);
  });

  it("ignores other keys", () => {
    assert.equal(nextTabIndex("ArrowDown", 0, 3), null);
    assert.equal(nextTabIndex("Enter", 0, 3), null);
    assert.equal(nextTabIndex("a", 1, 3), null);
  });

  it("returns null when there is no valid current tab", () => {
    assert.equal(nextTabIndex("ArrowRight", 0, 0), null);
    assert.equal(nextTabIndex("ArrowRight", -1, 3), null);
    assert.equal(nextTabIndex("Home", 3, 3), null);
  });

  it("stays on the only tab", () => {
    assert.equal(nextTabIndex("ArrowRight", 0, 1), 0);
    assert.equal(nextTabIndex("ArrowLeft", 0, 1), 0);
  });
});
