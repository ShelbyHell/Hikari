import { test, expect } from "@playwright/test";
import { openPanel } from "./panel.mjs";

const defaults = ["summary", "traffic", "resources", "attention", "top", "protocols", "nodes"];

async function expectWidgets(page, order) {
  const cards = page.locator(".dashboard-widgets > [data-widget]");
  await expect.poll(() => cards.evaluateAll(items => items.map(item => item.dataset.widget))).toEqual(order);
}

for (const mobile of [false, true]) {
  test.describe(mobile ? "phone" : "desktop", () => {
    if (mobile) test.use({ viewport: { width: 390, height: 854 }, isMobile: true, hasTouch: true });

    test("save, cancel and reset widget visibility and keyboard order", async ({ page }, info) => {
      const errors = await openPanel(page, { lang: info.project.name, dark: mobile });
      const customize = page.locator(".dashboard-customize");
      const editor = page.getByRole("dialog");
      const top = editor.locator('[data-widget="top"]').getByRole("checkbox");
      const up = editor.locator('[data-widget="resources"] .dashboard-up');
      const saved = ["summary", "resources", "traffic", "attention", "protocols", "nodes"];

      await expectWidgets(page, defaults);
      await customize.click();
      await top.uncheck();
      await up.press("Enter");
      await expect(up).toBeFocused();
      await editor.locator(".dashboard-save").click();
      await expectWidgets(page, saved);
      await page.reload();
      await expectWidgets(page, saved);

      await customize.click();
      await expect(top).not.toBeChecked();
      await editor.locator(".dashboard-reset").click();
      await expect(top).toBeChecked();
      await page.keyboard.press("Escape");
      await expect(customize).toBeFocused();
      await expectWidgets(page, saved);

      await customize.click();
      await expect(top).not.toBeChecked();
      await editor.locator(".dashboard-reset").click();
      await editor.locator(".dashboard-save").click();
      await expectWidgets(page, defaults);
      await page.reload();
      await expectWidgets(page, defaults);
      expect(errors).toEqual([]);
    });
  });
}

test("drag a widget across two rows", async ({ page }, info) => {
  const errors = await openPanel(page, { lang: info.project.name });
  await expectWidgets(page, defaults);
  await page.locator(".dashboard-customize").click();
  const editor = page.getByRole("dialog");
  const grip = id => editor.locator(`[data-widget="${id}"] .dashboard-grip`);
  await grip("summary").dragTo(grip("resources"), { steps: 20 });
  await expect(editor.getByRole("listitem").nth(2)).toHaveAttribute("data-widget", "summary");
  await editor.locator(".dashboard-save").click();
  await expectWidgets(page, ["traffic", "resources", "summary", ...defaults.slice(3)]);
  expect(errors).toEqual([]);
});
