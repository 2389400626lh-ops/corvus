import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseListItems, sourceHost } from "../src/lib/ipLists.ts";

describe("parseListItems", () => {
  it("splits LF and CRLF lines, trims whitespace, and drops empty lines", () => {
    assert.deepEqual(parseListItems("1.2.3.4\n5.6.7.8"), ["1.2.3.4", "5.6.7.8"]);
    assert.deepEqual(parseListItems("1.2.3.4\r\n5.6.7.8\r\n"), ["1.2.3.4", "5.6.7.8"]);
    assert.deepEqual(parseListItems("  1.2.3.4  \n\n   \n\t5.6.7.8\t\n"), ["1.2.3.4", "5.6.7.8"]);
  });

  it("removes duplicates while preserving first-seen order", () => {
    assert.deepEqual(parseListItems("b\na\nb\nc\na"), ["b", "a", "c"]);
  });

  it("returns an empty array for empty or whitespace-only input", () => {
    assert.deepEqual(parseListItems(""), []);
    assert.deepEqual(parseListItems("   \r\n  \n "), []);
  });
});

describe("sourceHost", () => {
  it("returns host with non-default port and drops default port", () => {
    assert.equal(sourceHost("https://check.torproject.org/torbulkexitlist"), "check.torproject.org");
    assert.equal(sourceHost("https://example.com:8443/list.txt"), "example.com:8443");
    assert.equal(sourceHost("https://example.com:443/x"), "example.com");
  });

  it("returns unparseable input unchanged", () => {
    assert.equal(sourceHost("not a url"), "not a url");
  });
});
