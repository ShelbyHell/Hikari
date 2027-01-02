import { test, expect } from "@playwright/test";
import { openPanel } from "./panel.mjs";

for (const mobile of [false, true]) {
  test.describe(mobile ? "phone" : "desktop", () => {
    if (mobile) test.use({ viewport: { width: 390, height: 854 }, isMobile: true, hasTouch: true });

    for (const view of ["dashboard", "users"]) {
      const dashboard = view === "dashboard";
      // Show each page in both themes without doubling the README gallery.
      const dark = mobile ? dashboard : !dashboard;
      test(`${view} / ${dark ? "dark" : "light"}`, async ({ page }, info) => {
        const lang = info.project.name;
        if (dashboard && !mobile) await page.setViewportSize({ width: 1440, height: 890 });
        const errors = await openPanel(page, { lang, dark, path: dashboard ? "" : "users" });
        // Even with reduced motion, Chromium briefly composites the entrance transform.
        await page.addStyleTag({ content: ".reveal { animation: none !important }" });
        await expect(page.locator("html")).toHaveAttribute("lang", lang);
        await expect(page.locator("html")).toHaveAttribute("data-tone", dark ? "dark" : "light");
        await expect(page.locator(mobile ? ".mnav" : ".sidebar")).toBeInViewport({ ratio: 0.99 });
        await expect(page.locator(mobile ? ".sidebar" : ".mnav")).toBeHidden();
        await expect(page.locator(".inbox-badge")).toHaveText("1");
        await expect(page.getByRole("heading", { level: 1 })).toBeInViewport({ ratio: 1 });

        if (dashboard) {
          await expect(page.locator(".kpi-value")).toHaveCount(4);
          await expect(page.locator(".overview-traffic [role=slider]")).toHaveAttribute("aria-valuemax", "24");
          await expect(page.locator(".resource-caption")).toContainText("mihomo");
          await expect(page.getByText("VLESS Reality", { exact: true })).toBeVisible();
        } else {
          const first = page.locator(mobile ? ".people-item" : ".utable tbody tr").first();
          await expect(first).toContainText("Alex Morgan");
          await expect(first).toContainText(lang === "ru" ? "Стандарт" : "Standard");
          await expect(first).toBeInViewport({ ratio: 0.99 });
        }

        const fonts = await page.evaluate(async () => {
          await document.fonts.ready;
          return [...document.fonts].filter(font => font.status === "loaded").map(font => font.family);
        });
        expect(fonts).toEqual(expect.arrayContaining(["Onest Variable", "Material Symbols Rounded"]));
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(page.viewportSize().width);
        if (dashboard) {
          const rows = await page.locator(".kpi").evaluateAll(cards => cards.map(card => card.offsetTop));
          expect(new Set(rows).size).toBe(mobile ? 2 : 1);
        }
        await expect(page).toHaveScreenshot(`${mobile ? "phone-" : ""}${view}.png`);
        expect(errors).toEqual([]);
      });
    }
  });
}
