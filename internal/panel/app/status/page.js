"use strict";

const text = {
  ru: {
    title: "Статус сервисов", servers: "Серверы", refresh: "Обновить",
    dark: "Тёмная тема", light: "Светлая тема", updated: "Обновлено", auto: "Автообновление каждые 30 секунд",
    waiting: "Проверяем доступность…", error: "Не удалось обновить статус", empty: "Серверов для показа пока нет",
    ok: "Работает", down: "Недоступен", degraded: "Частичный сбой", unknown: "Нет данных",
    healthy: "Все серверы работают", offline: "Серверы недоступны", partial: "Часть подключений недоступна",
    missing: "Ожидаем данные", online: "Без сбоев", of: "из",
  },
  en: {
    title: "Service status", servers: "Servers", refresh: "Refresh",
    dark: "Dark theme", light: "Light theme", updated: "Updated", auto: "Refreshes every 30 seconds",
    waiting: "Checking availability…", error: "Could not refresh the status", empty: "No servers to show yet",
    ok: "Operational", down: "Unavailable", degraded: "Partial outage", unknown: "No data",
    healthy: "All servers operational", offline: "Servers unavailable", partial: "Some connections are unavailable",
    missing: "Waiting for data", online: "Fully operational", of: "of",
  },
};
const icons = { ok: "M5 12l5 5 9-10", down: "M6 6l12 12M18 6 6 18", degraded: "M12 5v9m0 5v.1", unknown: "M5 12h14" };
const el = (id) => document.getElementById(id);
const root = document.documentElement;
let dark = matchMedia("(prefers-color-scheme: dark)").matches;
let lang = navigator.language.toLowerCase().startsWith("ru") ? "ru" : "en";
let nodes = null;
let updated = null;
let failed = false;
let timer;

function display() {
  const t = text[lang];
  root.lang = lang;
  root.classList.toggle("dark", dark);
  document.title = el("title").textContent = t.title;
  el("servers").textContent = t.servers;
  el("action").textContent = t.refresh;
  el("theme").setAttribute("aria-label", dark ? t.light : t.dark);
  el("language").lang = lang === "ru" ? "en" : "ru";
  el("language").textContent = el("language").lang.toUpperCase();
  el("language").setAttribute("aria-label", lang === "ru" ? "English" : "Русский");
  el("auto").textContent = t.auto;
  el("updated").textContent = updated ? t.updated + " " + updated.toLocaleTimeString(lang) : "";
  const rows = nodes ?? [];
  const total = rows.length;
  const good = rows.filter((r) => r.state === "ok").length;
  let state = "unknown";
  let headline = failed ? t.error : nodes === null ? t.waiting : total === 0 ? t.empty : t.missing;
  if (total && good === total) {
    state = "ok";
    headline = t.healthy;
  } else if (total && rows.every((r) => r.state === "down")) {
    state = "down";
    headline = t.offline;
  } else if (rows.some((r) => r.state === "degraded" || r.state === "down")) {
    state = "degraded";
    headline = t.partial;
  }
  el("summary").dataset.state = state;
  el("symbol").setAttribute("d", failed ? icons.degraded : icons[state]);
  el("headline").textContent = headline;
  el("count").textContent = total ? `${t.online} · ${good} ${t.of} ${total}` : "";
  el("rows").replaceChildren(...rows.map((r) => {
    const li = el("server-row").content.firstElementChild.cloneNode(true);
    li.querySelector("bdi").textContent = r.name;
    li.querySelector(".badge").dataset.state = r.state;
    li.querySelector(".badge path").setAttribute("d", icons[r.state]);
    li.querySelector(".badge span").textContent = t[r.state];
    return li;
  }));
}

async function refresh() {
  const button = el("refresh");
  if (button.disabled) return;
  clearTimeout(timer);
  button.disabled = true;
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 10000);
  try {
    const response = await fetch("/status/nodes.json", {
      cache: "no-store", credentials: "omit", redirect: "error", signal: controller.signal,
    });
    if (!response.ok) throw new Error();
    const data = await response.json();
    if (!Array.isArray(data) || !data.every((r) => typeof r.name === "string" && Object.hasOwn(icons, r.state))) throw new Error();
    nodes = data;
    updated = new Date();
    failed = false;
  } catch {
    nodes = updated = null;
    failed = true;
  } finally {
    clearTimeout(timeout);
    button.disabled = false;
    display();
    if (!document.hidden) timer = setTimeout(refresh, 30000);
  }
}

el("theme").onclick = () => { dark = !dark; display(); };
el("language").onclick = () => { lang = lang === "ru" ? "en" : "ru"; display(); };
el("refresh").onclick = refresh;
document.addEventListener("visibilitychange", () => {
  if (document.hidden) clearTimeout(timer);
  else refresh();
});
display();
refresh();
