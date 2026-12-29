import { test, expect } from "@playwright/test";
import vi from "../src/locales/vi.json" with { type: "json" };

test("switch language without changing customer data, filters or saved codes", async ({
  page,
}) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  const top = page.locator(".topbar .language-picker select");
  const button = (name) => page.getByRole("button", { name, exact: true });
  await page.goto("/");
  await page.getByLabel("Workspace ID").fill(process.env.WORKSPACE || "main");
  await page.getByLabel("Language", { exact: true }).selectOption("vi");
  await expect(page.locator("html")).toHaveAttribute("lang", "vi");
  await expect(page.getByRole("heading")).toHaveText(vi["Welcome back"]);
  await page.getByLabel("Email", { exact: true }).fill(process.env.ADMIN_EMAIL);
  const password = page.getByLabel(vi.Password, { exact: true });
  await password.fill("incorrect-password");
  await button(vi["Sign in"]).click();
  await expect(page.locator(".error")).toHaveText(
    vi["Check your workspace, email and password."],
  );
  await password.fill(process.env.ADMIN_PASSWORD);
  await button(vi["Sign in"]).click();
  await expect(
    page.getByRole("heading", { name: vi.Deals, exact: true }),
  ).toBeVisible();
  await expect(page.locator(".lanehead strong").first()).toHaveText(
    vi.Discovery,
  );
  await expect(
    page.getByRole("button", { name: "Annual platform plan", exact: true }),
  ).toBeVisible();
  await page.reload();
  await expect(top).toHaveValue("vi");
  await expect(page).toHaveTitle(vi.Deals + " · Open CRM");
  await page.locator('nav a[href="#task"]').click();
  await page.getByLabel(vi["Task queue"]).selectOption("Today");
  await top.selectOption("en");
  await expect(page.getByLabel("Task queue")).toHaveValue("Today");
  await expect(page).toHaveTitle("Tasks · Open CRM");
  await page.locator('nav a[href="#settings"]').click();
  await page
    .locator(".settings")
    .getByLabel("Language", { exact: true })
    .selectOption("vi");
  await expect(top).toHaveValue("vi");
  await page.setViewportSize({ width: 390, height: 844 });
  const tabs = page.locator(".tabs button");
  await expect(tabs).toHaveCount(5);
  expect(
    await tabs.evaluateAll((nodes) =>
      nodes.every((node) => node.scrollWidth <= node.clientWidth + 1),
    ),
  ).toBe(true);
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.locator('nav a[href="#contact"]').click();
  const add = vi["Add {kind}"].replace("{kind}", vi.contact);
  await button(add).first().click();
  await page.getByLabel(vi["Full name"]).fill("Discovery");
  await page
    .getByLabel(vi["Lifecycle stage"])
    .selectOption({ label: vi.Customer });
  const create = button(vi["Create {kind}"].replace("{kind}", vi.contact));
  await create.click();
  await expect(page.getByRole("alert")).toHaveText(
    vi["Add an email address or phone number."],
  );
  await page.getByLabel(vi.Phone, { exact: true }).fill("555" + Date.now());
  const payload = page.waitForRequest((r) => r.url().endsWith("/api/save"));
  await create.click();
  const request = await payload;
  expect(request.headers()["accept-language"]).toEqual("vi");
  expect(request.postDataJSON().body).toMatchObject({
    name: "Discovery",
    lifecycle: "Customer",
  });
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(button("Discovery").first()).toBeVisible();
  await top.selectOption("en");
  await expect(button("Discovery").first()).toBeVisible();
  expect(errors).toEqual([]);
});
