import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

const shell = readFileSync(new URL("../src/components/layout/Shell.tsx", import.meta.url), "utf8");

// The opening tags of the buttons that collapse and expand the sidebar.
const buttons = shell.match(/<button\b[^>]*onClick=\{\(\) => setCollapsed\(!collapsed\)\}[^>]*>/g) ?? [];
const label = 'collapsed ? t("expandSidebar") : t("collapseSidebar")';

describe("sidebar collapse and expand buttons", () => {
  it("are both found", () => {
    assert.equal(buttons.length, 2, "Shell has a top bar button and a sidebar button that toggle collapsed");
  });

  it("show a tooltip with the same text as their accessible name", () => {
    for (const button of buttons) {
      assert.ok(button.includes(`aria-label={${label}}`), "toggle button must keep its accessible name");
      assert.ok(button.includes(`title={${label}}`), "toggle button must show a tooltip");
    }
  });
});
