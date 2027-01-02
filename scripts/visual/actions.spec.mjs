import { test, expect } from "@playwright/test";
import { openPanel } from "./panel.mjs";
import { responseFor } from "./fixtures.mjs";

const forms = [
  ["users", "#create-user"],
  ["tariffs", "#tariff-form"],
  ["nodes", "#add-node"],
  ["inbounds", "#add-inbound"],
];

test("keyboard actions open the existing forms without submitting them", async ({ page }, info) => {
  const errors = await openPanel(page, { lang: info.project.name });
  await expect(page.locator(".search-trigger")).toBeVisible();
  const input = page.locator(".quick-input input");
  const options = page.getByRole("option");
  for (const [index, [route, form]] of forms.entries()) {
    await page.keyboard.press("Control+k");
    await expect(input).toBeFocused();
    await input.fill(">");
    await expect(options).toHaveCount(5);
    for (let i = 0; i < index; ++i) await input.press("ArrowDown");
    await expect(options.nth(index)).toHaveAttribute("aria-selected", "true");
    await input.press("Enter");
    await expect(page.locator(form)).toBeVisible();
    expect(new URL(page.url()).pathname).toBe("/demo-panel/" + route);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page).not.toHaveURL(/create=true/);
  }
  expect(errors).toEqual([]);
});

test("filter actions without querying clients, then return to regular search", async ({ page }, info) => {
  const lang = info.project.name;
  const queries = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (url.pathname.endsWith("/api/v1/users") && url.searchParams.has("q")) queries.push(url.searchParams.get("q"));
  });
  const errors = await openPanel(page, { lang });
  await page.locator(".search-trigger").click();
  const input = page.locator(".quick-input input");
  await input.fill("> zzzzz");
  await expect(page.getByRole("option")).toHaveCount(0);
  await expect(input).not.toHaveAttribute("aria-activedescendant");
  await input.press("Enter");
  await input.fill(lang === "ru" ? "> тариф" : "> plan");
  await expect(page.getByRole("option")).toHaveCount(1);
  await expect(page.getByRole("option")).toHaveAttribute("href", /tariffs.*create=true/);
  await input.fill("Alex");
  await expect(page.getByRole("option", { name: "Alex Morgan" })).toBeVisible();
  expect(queries).toEqual(["Alex"]);
  await input.press("End");
  await expect(page.getByRole("option").last()).toHaveAttribute("aria-selected", "true");
  await input.press("Home");
  await expect(page.getByRole("option").first()).toHaveAttribute("aria-selected", "true");
  await input.press("Escape");
  await expect(page.locator(".search-trigger")).toBeFocused();
  expect(errors).toEqual([]);
});

test("changing sections animates once, filtering keeps the same page, reduced motion skips it", async ({ page }, info) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  const errors = await openPanel(page, { lang: info.project.name });
  await expect(page.locator(".dashboard-widgets")).toBeVisible();
  await page.evaluate(() => {
    const initialPage = document.querySelector(".route-page");
    window.entries = 0;
    document.addEventListener("animationstart", event => {
      if (event.target !== initialPage && event.animationName === "route-enter") window.entries++;
    });
  });
  await page.locator('.sidebar a[href$="/users"]').click();
  await expect(page.locator(".people-list")).toBeVisible();
  await expect.poll(() => page.evaluate(() => window.entries)).toBe(1);
  const route = await page.locator(".route-page").elementHandle();
  await page.locator('.people-filters [data-state="expiring"]').click();
  await expect(page).toHaveURL(/state=expiring/);
  expect(await route.evaluate(element => element.isConnected)).toBe(true);
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.locator(".nav-item").first().click();
  await expect(page.locator(".dashboard-widgets")).toBeVisible();
  await expect(page.locator(".route-page")).toHaveCSS("animation-name", "none");
  expect(await page.evaluate(() => window.entries)).toBe(1);
  expect(errors).toEqual([]);
});

test("only enabled nodes raise alerts and a recovered incident can recur", async ({ page }, info) => {
  const lang = info.project.name;
  let down = true;
  await page.route("**/api/v1/nodes", route => {
    const nodes = responseFor("nodes", null, lang).map(node => ({
      ...node, enabled: node.id !== 3, status: down && node.id !== 1 ? "error" : "ok",
    }));
    return route.fulfill({ json: nodes });
  });
  const errors = await openPanel(page, { lang, path: "users" });
  const badge = page.locator(".inbox-badge");
  await expect(badge).toHaveText("2");
  await page.locator(".inbox-bell").click();
  await expect(page.locator(".inbox li a").first()).toHaveAttribute("href", /monitoring\?node=2/);
  await page.locator(".inbox-read-all").click();
  await expect(badge).toHaveCount(0);
  const refresh = page.locator(".dr-title button");
  down = false;
  await refresh.click();
  await expect(page.locator(".inbox li")).toHaveCount(1);
  down = true;
  await refresh.click();
  await expect(badge).toHaveText("1");
  await expect(page.locator(".inbox li[data-unread]")).toContainText("Amsterdam");
  expect(errors).toEqual([]);
});

test("a protocol alert selects the affected node and keeps it when creating a protocol", async ({ page }, info) => {
  const lang = info.project.name;
  await page.route("**/api/v1/nodes", route => {
    const nodes = responseFor("nodes", null, lang).map(node => ({
      ...node, listeners: 3, listeners_ok: node.id === 2 ? 2 : 3,
    }));
    return route.fulfill({ json: nodes });
  });
  const errors = await openPanel(page, { lang, path: "users" });
  await expect(page.locator(".inbox-badge")).toHaveText("2");
  await page.locator(".inbox-bell").click();
  await page.locator(".inbox li a").filter({ hasText: "Amsterdam" }).click();
  const selected = page.locator('.protocol-node-picker [aria-pressed="true"]');
  await expect(selected).toHaveText("Amsterdam");
  await page.locator(".fleet-create").click();
  await expect(page.locator("#add-inbound")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(selected).toHaveText("Amsterdam");
  expect(errors).toEqual([]);
});

test.describe("phone", () => {
  test.use({ viewport: { width: 320, height: 640 }, isMobile: true, hasTouch: true });

  test("toggle actions and open the plan form on the same page", async ({ page }, info) => {
    const errors = await openPanel(page, { lang: info.project.name, path: "tariffs" });
    await page.locator(".search-trigger").tap();
    await page.locator(".quick-footer button").tap();
    await expect(page.getByRole("option")).toHaveCount(5);
    await page.getByRole("option").nth(1).tap();
    await expect(page.locator("#tariff-form")).toBeVisible();
    expect(errors).toEqual([]);
  });

  test("read, reopen, filter and follow a subscription alert", async ({ page }, info) => {
    const errors = await openPanel(page, { lang: info.project.name, dark: true });
    const bell = page.locator(".inbox-bell");
    const badge = bell.locator(".inbox-badge");
    const row = page.locator(".inbox li");
    await expect(badge).toHaveText("1");
    await bell.tap();
    await row.locator("button").tap();
    await expect(badge).toHaveCount(0);
    await page.locator(".inbox .seg button").last().tap();
    await expect(page.locator(".inbox-empty")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(bell).toBeFocused();
    await page.reload();
    await bell.tap();
    await expect(row).toHaveCount(1);
    await expect(badge).toHaveCount(0);
    await row.locator("button").tap();
    await expect(badge).toHaveText("1");
    await row.locator("a").tap();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.locator('.people-filters [data-state="expiring"]')).toHaveAttribute("aria-pressed", "true");
    expect(new URL(page.url()).searchParams.get("hidden")).toBe("show");
    await expect(badge).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test("installation stays inside the panel prefix and returns focus from help", async ({ page }, info) => {
    const errors = await openPanel(page, { lang: info.project.name, path: "users" });
    const profile = page.locator(".profile-btn");
    await profile.tap();
    await page.getByRole("menuitem").filter({ hasText: "Hikari" }).tap();
    await expect(page.getByRole("dialog")).toContainText("Safari");
    await page.keyboard.press("Escape");
    await expect(profile).toBeFocused();
    const data = await page.evaluate(async () => {
      const url = document.querySelector('link[rel="manifest"]').href;
      const manifest = await (await fetch(url)).json();
      return [manifest.display, new URL(manifest.start_url, url).pathname, new URL(manifest.scope, url).pathname];
    });
    expect(data).toEqual(["standalone", "/demo-panel/", "/demo-panel/"]);
    expect(errors).toEqual([]);
  });
});
