import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { redirectTarget } from "../src/lib/redirects.ts";

const host = (forward_scheme, preserve_path, forward_domain = "example.com") => ({
  forward_scheme,
  forward_domain,
  preserve_path,
});

describe("redirectTarget", () => {
  it("uses $scheme for automatic redirects and appends the preserved path marker", () => {
    assert.equal(redirectTarget(host("auto", true)), "$scheme://example.com/…");
  });

  it("omits the path marker when automatic redirects do not preserve the path", () => {
    assert.equal(redirectTarget(host("auto", false)), "$scheme://example.com");
  });

  it("formats http redirects with and without the path marker", () => {
    assert.equal(redirectTarget(host("http", true)), "http://example.com/…");
    assert.equal(redirectTarget(host("http", false)), "http://example.com");
  });

  it("formats https redirects with and without the path marker", () => {
    assert.equal(redirectTarget(host("https", true)), "https://example.com/…");
    assert.equal(redirectTarget(host("https", false)), "https://example.com");
  });

  it("keeps an existing port and path in the target", () => {
    assert.equal(
      redirectTarget(host("https", false, "example.com:8443/app")),
      "https://example.com:8443/app",
    );
  });
});
