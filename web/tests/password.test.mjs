import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { genPassword } from "../src/lib/password.ts";

const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%^&*-_";

describe("genPassword", () => {
  it("defaults to 20 characters", () => {
    assert.equal(genPassword().length, 20);
  });

  it("uses the requested length", () => {
    assert.equal(genPassword(16).length, 16);
  });

  it("only uses the unambiguous alphabet", () => {
    const password = genPassword(100);
    for (const char of password) assert.ok(alphabet.includes(char), `unexpected character: ${char}`);
    assert.doesNotMatch(password, /[IOl01]/);
  });

  it("returns a different password on successive calls", () => {
    assert.notEqual(genPassword(), genPassword());
  });
});
