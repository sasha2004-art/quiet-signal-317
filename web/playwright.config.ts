import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  timeout: 60_000,
  expect: { timeout: 10_000 },
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: "http://127.0.0.1:8080",
    trace: "retain-on-failure",
    video: "retain-on-failure",
  },
  webServer: {
    command:
      "cd .. && make build && CATALOG_SOURCE=static AUTH_ENABLED=false DB_PATH=:memory: exec ./bin/room",
    url: "http://127.0.0.1:8080/api/healthz",
    reuseExistingServer: !process.env.CI,
    timeout: 180_000,
    // E2E работают на встроенном snapshot, без сети, OAuth и случайного порядка.
    env: { CATALOG_SOURCE: "static", AUTH_ENABLED: "false", DB_PATH: ":memory:" },
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});
