import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { autoCredName } from "../src/lib/dnsCreds.ts";

const providers = [
  { id: "cloudflare", name: "Cloudflare" },
  { id: "duckdns", name: "DuckDNS" },
];
const credential = (name) => ({ name });

describe("autoCredName", () => {
  it("increments the suffix until the name is free", () => {
    const saved = [credential("Cloudflare"), credential("Cloudflare 2")];
    assert.equal(autoCredName(saved, providers, "cloudflare"), "Cloudflare 3");
  });

  it("uses the provider display name when it has no saved credential", () => {
    assert.equal(autoCredName([], providers, "duckdns"), "DuckDNS");
  });

  it("falls back to the provider id when the provider is not listed", () => {
    assert.equal(autoCredName([], providers, "unknown-dns"), "unknown-dns");
  });
});
