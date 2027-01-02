import { readFileSync } from "node:fs";
import { join } from "node:path";
import { now, responseFor } from "./fixtures.mjs";

const dist = process.env.HIKARI_DIST || join(import.meta.dirname, "../../web/dist");
const base = new URL("http://127.0.0.1:58137/demo-panel/");
const index = readFileSync(join(dist, "index.html"), "utf8");

// No listener or live backend. Route every request, including unexpected origins,
// before navigating. A new fetch needs a fixture and visibly fails the test until then.
export async function openPanel(page, { lang, dark = false, path = "" }) {
  const errors = [];
  page.on("pageerror", error => errors.push(error.message));
  page.on("console", message => {
    if (message.type() === "error") errors.push(message.text());
  });
  await page.clock.setFixedTime(now);
  await page.addInitScript(theme => {
    if (!localStorage.getItem("mikan-theme")) localStorage.setItem("mikan-theme", theme);
  }, dark ? "hikari-night" : "hikari");
  await page.context().routeWebSocket("**/*", socket => {
    errors.push("Unexpected socket " + socket.url());
    return socket.close();
  });
  await page.context().route("**/*", route => {
    const request = route.request();
    const url = new URL(request.url());
    if (url.href.startsWith(base.href) && request.method() === "GET") {
      const file = url.pathname.slice(base.pathname.length);
      if (request.resourceType() === "document") {
        const tags = `<base href="${base.pathname}"><meta name="mikan-lang" content="${lang}">`;
        return route.fulfill({ contentType: "text/html", body: index.replace("<!-- mikan:base -->", tags) });
      }
      if (/^(assets\/)?[\w.-]+\.(js|css|woff2|svg|png|json)$/.test(file)) {
        return route.fulfill({ path: join(dist, file) });
      }
      if (file.startsWith("api/v1/")) {
        const json = responseFor(file.slice("api/v1/".length), url.searchParams, lang);
        if (json !== undefined) return route.fulfill({ json });
      }
    }
    errors.push(`Unexpected request: ${request.method()} ${url}`);
    return route.abort();
  });
  await page.goto(new URL(path, base).href);
  return errors;
}
