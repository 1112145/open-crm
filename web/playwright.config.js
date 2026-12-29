import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "e2e",
  workers: 1,
  timeout: 90000,
  expect: { timeout: 12000 },
  use: {
    actionTimeout: 10000,
    baseURL: process.env.BASE_URL || "http://localhost:8080",
    launchOptions: { executablePath: process.env.CHROME || undefined },
    trace: "off",
  },
});
