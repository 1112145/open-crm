import { test, expect } from "@playwright/test";
import { randomUUID } from "node:crypto";
let errors;
test.beforeEach(async ({ page }) => {
  errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("response", (r) => {
    if (r.status() >= 500) errors.push(r.url());
  });
  await page.goto("/");
  await page.getByLabel("Workspace ID").fill(process.env.WORKSPACE || "main");
  await page.getByLabel("Email", { exact: true }).fill(process.env.ADMIN_EMAIL);
  await page
    .getByLabel("Password", { exact: true })
    .fill(process.env.ADMIN_PASSWORD);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("heading", { name: "Deals" })).toBeVisible();
});
test.afterEach(() => expect(errors).toEqual([]));
test("import, resolve a duplicate, log a call, schedule work and reconcile wins and losses", async ({
  page: p,
}) => {
  const id = randomUUID().slice(0, 8),
    person = "Riley " + id,
    company = "Studio " + id;
  const button = (name) => p.getByRole("button", { name, exact: true }),
    label = (name) => p.getByLabel(name, { exact: true }),
    visit = (name) => p.locator("nav a").filter({ hasText: name }).click();
  const modal = p.getByRole("dialog").last();
  const close = async () => {
    await modal.getByRole("button", { name: "Close", exact: true }).click();
    await expect(p.locator("dialog")).toHaveCount(0);
  };
  await visit("Companies");
  await button("Add company").click();
  await label("Company name").fill(company);
  await label("External ID").fill(id);
  await button("Create company").click();
  await expect(button(company)).toBeVisible();
  await visit("Import history");
  const text =
    "external,name,email,companyExternal\n" +
    id +
    "a," +
    person +
    "," +
    id +
    "@example.test," +
    id +
    "\n" +
    id +
    "b," +
    person +
    " B," +
    id +
    "@example.test," +
    id +
    "\ninvalid,Invalid,broken,\n";
  await label("CSV file").setInputFiles({
    name: "leads.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(text),
  });
  await button("Preview 3 rows").click();
  await expect(
    p.getByText("2 new · 0 updates · 0 unchanged · 1 errors"),
  ).toBeVisible();
  await button("Import valid rows").click();
  await expect(button("Import valid rows")).toHaveCount(0);
  await expect(p.locator(".sheet").nth(1)).toContainText("3 processed", {
    timeout: 15000,
  });
  await visit("Duplicates");
  await p
    .locator(".sheet")
    .filter({ hasText: id + "@example.test" })
    .getByText("Review")
    .click();
  p.once("dialog", (d) => d.accept());
  await button("Merge records").click();
  await button("Linked records").click();
  await expect(modal.getByRole("button", { name: company })).toBeVisible();
  await button("Activity").click();
  await button("Log call").click();
  await label("Subject").fill("Pilot call " + id);
  await label("Notes").fill("Customer asked for a proposal.");
  await button("Create activity").click();
  await expect(p.getByText("Pilot call " + id)).toBeVisible();
  await button("Add task").click();
  await label("Task name").fill("Follow up " + id);
  await button("Create task").click();
  await expect(p.getByText("Follow up " + id)).toBeVisible();
  await button("Deal").click();
  await label("Deal name").fill("Win " + id);
  await label("Amount (USD)").fill("80");
  await button("Create deal").click();
  await expect(p.locator("dialog")).toHaveCount(1);
  await close();
  await visit("Deals");
  await label("Move Win " + id).selectOption("won");
  await expect(
    p
      .locator(".lane")
      .filter({ has: p.locator(".lanehead strong", { hasText: "Closed won" }) })
      .getByRole("button", { name: "Win " + id, exact: true })
      .first(),
  ).toBeVisible();
  await button("Add deal").first().click();
  await label("Deal name").fill("Loss " + id);
  await label("Amount (USD)").fill("20");
  await label("Stage").selectOption("lost");
  await label("Loss reason").fill("Timing");
  await button("Create deal").click();
  await expect(button("Loss " + id)).toBeVisible();
  await visit("Dashboard");
  await p.locator(".metric").filter({ hasText: "Won revenue" }).click();
  await expect(button("Win " + id)).toBeVisible();
  await expect(button("Loss " + id)).toHaveCount(0);
  await visit("Dashboard");
  await p.locator(".metric").filter({ hasText: "Win rate" }).click();
  await expect(button("Loss " + id)).toBeVisible();
  await visit("Audit log");
  await expect(p.getByText("Merged records").first()).toBeVisible();
});
test("narrow screen search, keyboard open and escape, settings and navigation", async ({
  page: p,
}) => {
  await p.setViewportSize({ width: 390, height: 844 });
  await p.keyboard.press("Control+k");
  await p
    .getByPlaceholder("Name, company, email or phone")
    .fill("Forma Studio");
  await p.keyboard.press("Enter");
  await expect(
    p.getByRole("dialog", { name: "Companies / Details" }),
  ).toContainText("Forma Studio");
  await p.keyboard.press("Escape");
  await expect(p.getByRole("dialog")).toHaveCount(0);
  await p.getByRole("button", { name: "Menu" }).click();
  await p.getByRole("link", { name: "Settings" }).click();
  for (const tab of [
    "Team",
    "Pipelines",
    "Properties",
    "Workspace",
    "Account",
  ]) {
    await p.getByRole("button", { name: tab, exact: true }).click();
    await expect(p.locator(".tabs .selected")).toHaveText(tab);
  }
  await expect(p.locator("body")).toHaveJSProperty("scrollWidth", 390);
});
