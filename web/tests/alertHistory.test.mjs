import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { filterAlertHistory } from "../src/lib/alertHistory.ts";

const history = [
  {
    id: 1,
    title: "Attack from example.com",
    message: "Blocked 203.0.113.7 after repeated detections",
    rule: "attack_source",
    results: [{ channel: "Slack" }],
  },
  {
    id: 2,
    title: "Certificate expiring",
    message: "Certificate for api.example.net expires soon",
    rule: "cert_expiry",
    results: [{ channel: "Email" }],
  },
];

const ruleName = (rule) => ({
  attack_source: "Repeated attack source",
  cert_expiry: "Certificate expiring",
}[rule] ?? rule);

describe("filterAlertHistory", () => {
  it("returns all rows when the query is empty or whitespace", () => {
    assert.deepEqual(filterAlertHistory(history, "", ruleName), history);
    assert.deepEqual(filterAlertHistory(history, "  ", ruleName), history);
  });

  it("matches title, message, displayed rule name and channel case-insensitively", async (t) => {
    const cases = [
      ["title", "EXAMPLE.COM", [1]],
      ["message", "203.0.113.7", [1]],
      ["displayed rule", "REPEATED ATTACK", [1]],
      ["channel", "sLaCk", [1]],
    ];

    for (const [field, query, expectedIds] of cases) {
      await t.test(field, () => {
        assert.deepEqual(filterAlertHistory(history, query, ruleName).map(({ id }) => id), expectedIds);
      });
    }
  });

  it("returns no rows when nothing matches", () => {
    assert.deepEqual(filterAlertHistory(history, "no-such-alert", ruleName), []);
  });
});
