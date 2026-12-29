import test from "node:test";
import assert from "node:assert/strict";
globalThis.localStorage = { getItem: () => null };
const { fold, duplicateKeys, day, money, db, duplicates, taskMap, active } =
  await import("../src/store.js");
test("normalize search and identity while preserving display data", () => {
  assert.equal(fold("  Zoë GarcíA "), "zoe garcia");
  assert.deepEqual(
    duplicateKeys({
      kind: "contact",
      body: { email: "NAME@example.test", phone: "+1 234-555-0000" },
    }),
    ["name@example.test", "12345550000"],
  );
});
test("workspace day boundary and next task selection", () => {
  const task = (id, when, status = "Open") => ({
    id,
    kind: "task",
    body: { links: { deal: "Deal" }, due: when, status },
  });
  db.value = {
    me: { config: { zone: "America/Los_Angeles", currency: "USD" } },
    rows: [
      task("z", "2027-03-01"),
      task("b", "2027-01-01", "Done"),
      task("c", "2027-02-02"),
    ],
  };
  assert.equal(day("2027-01-01T03:30:00Z"), "2026-12-31");
  assert.equal(money(1001), "$10.01");
  assert.equal(taskMap.value.get("deal").id, "c");
});
test("ignore archived and dismissed pairs", () => {
  const company = (id) => ({
    kind: "company",
    id,
    body: { name: id, domain: "studio.example" },
  });
  db.value = {
    rows: [company("a"), company("b"), { ...company("c"), archived: true }],
    dismissed: [],
  };
  assert.equal(active.value.length, 2);
  assert.equal(duplicates.value.length, 1);
  db.value = { ...db.value, dismissed: ["a:b"] };
  assert.equal(duplicates.value.length, 0);
});

test("an exact company name wins over newer records that mention it", async () => {
  const { rankedSearch } = await import("../src/store.js");
  const records = [
    {
      id: "customer",
      kind: "contact",
      body: { name: "Alex", links: { org: "Client" } },
    },
    { id: "org", kind: "company", body: { name: "Forma Studio" } },
  ];
  db.value = { rows: records };
  assert.deepEqual(
    rankedSearch(records, "forma studio").map((r) => r.id),
    ["org", "customer"],
  );
});
