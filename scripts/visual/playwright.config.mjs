import { defineConfig } from "@playwright/test";

export default defineConfig({
  projects: [
    { name: "en", use: { locale: "en-US" } },
    { name: "ru", use: { locale: "ru-RU" } },
  ],
  use: {
    viewport: { width: 1440, height: 950 },
    timezoneId: "UTC",
    reducedMotion: "reduce",
    serviceWorkers: "block",
    screenshot: "only-on-failure",
    launchOptions: { args: ["--force-color-profile=srgb", "--disable-lcd-text", "--disable-gpu"] },
  },
  snapshotPathTemplate: "../../.github/assets/screens/{projectName}/{arg}{ext}",
  updateSnapshots: "none",
  expect: {
    toHaveScreenshot: { animations: "disabled", maxDiffPixels: 100, threshold: 0.15 },
  },
  reporter: "list",
  workers: 2,
});
