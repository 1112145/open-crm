import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { nextTick } from "vue";
import vi from "../src/locales/vi.json" with { type: "json" };

const stored = new Map();
globalThis.localStorage = {
  getItem: (key) => stored.get(key),
  setItem: (key, value) => stored.set(key, value),
};
const {
  tr,
  filterLabels,
  language,
  format,
  locale,
  pipelineLabel,
  eventLabel,
  message,
} = await import("../src/i18n.js");
const { money, db, fold } = await import("../src/store.js");

test("locale follows the language unless a regional format is selected", async () => {
  assert.equal(language.value, "en");
  assert.equal(tr("Sign in"), "Sign in");
  assert.deepEqual(filterLabels("Done"), ["Done", vi.Done]);
  language.value = "vi";
  await nextTick();
  assert.equal(stored.get("language"), "vi");
  assert.equal(locale.value, "vi-VN");
  db.value = { me: { config: { currency: "VND" } } };
  assert.equal(
    money(12000),
    new Intl.NumberFormat("vi-VN", {
      style: "currency",
      currency: "VND",
    }).format(12000),
  );
  format.value = "en-GB";
  assert.equal(locale.value, "en-GB");
  assert.equal(tr("Sign in"), vi["Sign in"]);
  assert.equal(tr("Missing key"), "Missing key");
  assert.equal(tr("constructor"), "constructor");
  assert.equal(fold(vi.Deals), "giao dich");
  assert.equal(fold(vi.Dashboard), "tong quan");
});

test("translate built-in labels and errors while preserving inserted text", () => {
  language.value = "vi";
  assert.equal(
    pipelineLabel({ id: "won", name: "Closed won" }),
    vi["Closed won"],
  );
  assert.equal(
    pipelineLabel({ id: "custom", name: "Closed won" }),
    "Closed won",
  );
  assert.equal(pipelineLabel({ id: "won", name: "Deals" }), "Deals");
  assert.equal(
    tr("Move {name}", { name: "$& {name}" }),
    vi["Move {name}"].replace("{name}", () => "$& {name}"),
  );
  assert.equal(
    message("Invalid option for Deals"),
    vi["Invalid option for {field}"].replace("{field}", "Deals"),
  );
  assert.equal(
    eventLabel("Created task"),
    vi["Created {kind}"].replace("{kind}", vi.task),
  );
});

test("catalog covers literal labels, API errors and all named placeholders", () => {
  const root = new URL("../src/", import.meta.url);
  for (const name of readdirSync(root).filter((name) =>
    /\.(vue|js)$/.test(name),
  )) {
    const code = readFileSync(new URL(name, root), "utf8");
    for (const [, key] of code.matchAll(
      /\btr\(\s*["']([^"'\n]+)["']\s*[,)]/g,
    )) {
      assert.ok(Object.hasOwn(vi, key), name + " missing " + key);
    }
  }
  for (const [key, value] of Object.entries(vi)) {
    const slots = (text) => text.match(/\{\w+\}/g)?.sort() || [];
    assert.ok(value.trim(), key);
    assert.deepEqual(slots(value), slots(key), key);
  }
  for (const file of ["main", "auth", "records", "jobs", "config", "seed"]) {
    const code = readFileSync(new URL("../../" + file + ".go", root), "utf8");
    for (const [, key] of code.matchAll(
      /(?:require\(|problem\{|M\{"error":).*?"([A-Z][^"\n]*\.)"/g,
    )) {
      assert.ok(Object.hasOwn(vi, key), file + " missing " + key);
    }
  }
});
