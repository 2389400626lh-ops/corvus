import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { escapeHtml, previewPage } from "../src/lib/pagePreview.ts";

const fixedNow = new Date("2026-12-02T12:34:56Z");
const template = "<p>{{STATUS}} {{RID}} {{HOST}} {{IP}} {{TIME}}</p>";

describe("escapeHtml", () => {
  it("escapes HTML special characters", () => {
    assert.equal(escapeHtml("<a href=\"x\">'&'</a>"), "&lt;a href=&quot;x&quot;&gt;&#39;&amp;&#39;&lt;/a&gt;");
  });
});

describe("previewPage", () => {
  it("substitutes all five placeholders on the block page with status 403", () => {
    assert.equal(
      previewPage(template, "block", fixedNow),
      "<p>403 4f6c1e0b9a2d4c7e8b3a5f1d2c6e9a0b www.example.com 203.0.113.7 Wed, 02 Dec 2026 12:34:56 GMT</p>",
    );
  });

  it("substitutes all five placeholders on the error page with status 502", () => {
    assert.equal(
      previewPage(template, "error", fixedNow),
      "<p>502 4f6c1e0b9a2d4c7e8b3a5f1d2c6e9a0b www.example.com 203.0.113.7 Wed, 02 Dec 2026 12:34:56 GMT</p>",
    );
  });

  it("replaces unknown uppercase placeholders with empty string", () => {
    assert.equal(previewPage("<div>{{FOO}}</div>", "block", fixedNow), "<div></div>");
  });

  it("leaves lowercase and spaced placeholders unchanged", () => {
    assert.equal(previewPage("<div>{{host}} {{ HOST }}</div>", "block", fixedNow), "<div>{{host}} {{ HOST }}</div>");
  });

  it("preserves HTML markup in the template without escaping it", () => {
    assert.equal(
      previewPage("<main><h1>Blocked</h1><p>{{HOST}}</p></main>", "block", fixedNow),
      "<main><h1>Blocked</h1><p>www.example.com</p></main>",
    );
  });
});
