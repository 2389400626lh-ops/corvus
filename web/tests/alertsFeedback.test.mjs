import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";
import { koAlerts } from "../src/locales/alerts.ts";
import { enAlerts } from "../src/locales/alerts.en.ts";

const page = readFileSync(new URL("../src/pages/Alerts.tsx", import.meta.url), "utf8");

// The body of a `const name = async (...) => { ... };` handler in Alerts.tsx.
const handler = (name) => {
  const start = page.indexOf(`const ${name} = async (`);
  assert.notEqual(start, -1, `Alerts.tsx defines ${name}()`);
  return page.slice(start, page.indexOf("\n  };", start));
};

describe("alerts channel test feedback", () => {
  it("spins the card button while that channel's test runs", () => {
    const button = page.match(/<Button\b[^>]*onClick=\{\(\) => test\(c\)\}[^>]*>/);
    assert.ok(button, "channel card has a Send test button");
    assert.match(button[0], /loading=\{testing\.has\(c\.id\)\}/, "Send test button must show a spinner while the test runs");
  });

  it("disables the menu item while that channel's test runs", () => {
    const item = page.match(/\{ label: t\("testSend"\)[^}]*\}/);
    assert.ok(item, "channel menu has a Send test item");
    assert.match(item[0], /disabled: testing\.has\(c\.id\)/, "Send test menu item must be disabled while the test runs");
  });

  it("does not send a second test for a channel already being tested", () => {
    const body = handler("test");
    const guard = body.indexOf("if (testing.has(c.id)) return;");
    assert.notEqual(guard, -1, "test() must return early while that channel is being tested");
    assert.ok(guard < body.indexOf("api.post"), "the early return must come before the request");
    assert.match(body, /setTesting\(\(s\) => new Set\(s\)\.add\(c\.id\)\)/, "test() must mark the channel as being tested");
    assert.match(body, /finally \{ setTesting\(/, "test() must clear the state in a finally block");
  });

  it("keeps a channel marked while another channel's test starts and ends", () => {
    const body = handler("test");
    // testing A then B must keep A's spinner and still block a second A send,
    // so the state holds every channel under test and each test removes only its own
    assert.match(page, /const \[testing, setTesting\] = useState<ReadonlySet<number>>\(/, "testing must hold a set of channel ids");
    const clear = body.slice(body.indexOf("finally {"));
    assert.match(clear, /setTesting\(\(s\) => \{[^}]*\.delete\(c\.id\)/, "finally must remove only this channel, with a functional update");
    assert.doesNotMatch(clear, /setTesting\((null|new Set\(\))\)/, "finally must not clear the other channels");
  });
});

describe("alerts channel delete feedback", () => {
  it("shows a success toast after deleting a channel", () => {
    assert.match(handler("remove"), /success: t\("channelDeletedToast"\)/, "remove() must pass a success toast");
  });

  it("has the toast text in Korean and English", () => {
    assert.ok(koAlerts.channelDeletedToast, "Korean source has channelDeletedToast");
    assert.ok(enAlerts.channelDeletedToast, "English has channelDeletedToast");
    assert.notEqual(enAlerts.channelDeletedToast, koAlerts.channelDeletedToast);
  });
});

describe("active alerts strip", () => {
  it("does not spin every Ban IP button for one ban request", () => {
    const strip = page.slice(page.indexOf("function ActiveStrip("), page.indexOf("function Channels("));
    const buttons = strip.match(/<Button\b[^>]*onClick=\{\(\) => setBanning\(a\)\}[^>]*>/g) ?? [];
    assert.equal(buttons.length, 1, "the strip has one Ban IP button per IP alert");
    assert.doesNotMatch(buttons[0], /loading=\{ban\.busy\}/, "Ban IP buttons must not share the ban busy flag");
  });
});
