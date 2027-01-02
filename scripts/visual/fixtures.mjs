// Times in the API and the browser share one UTC clock, including the chart's last bucket.
export const now = new Date("2026-11-18T18:30:00Z");
const hour = 3600000;
const iso = hours => new Date(now.getTime() + hours * hour).toISOString();
const GiB = 2 ** 30;
const volume = [19, 25, 21, 24, 33, 37, 30, 42, 48, 40, 35, 38, 41, 54, 62, 55, 59, 48, 36, 42, 40, 49, 55, 53];
const points = volume.map((down, i) => ({
  t: iso(i - 23), down: down * GiB, up: Math.round((down / 4 + 4 * Math.sin(i) + 3) * GiB),
}));
const nodes = ["Frankfurt", "Amsterdam", "Singapore"].map((name, i) => ({
  id: i + 1, name, local: i === 0, enabled: true, status: "ok", bytes: [521, 416, 345][i] * GiB,
  host: `node${i}.example.invalid`, address: `node${i}.example.invalid:8443`, version: "0.5.1.5",
  cpu_percent: 32 - i, mem_used: 5 * GiB, mem_total: 8 * GiB, listeners: 4, listeners_ok: 4,
  inbounds: 4, conns: 72, traffic_24h: 34 * GiB, ipv6: true,
}));
const inbounds = ["VLESS Reality", "Hysteria 2", "Trojan", "Shadowsocks"].map((title, i) => ({
  id: i + 1, name: "gateway-" + (i + 1), node_id: 1, title, sub_name: title, apps: [], auto: {},
  preset: ["vless_reality_xhttp", "hysteria2", "trojan", "shadowsocks"][i],
  type: ["vless", "hysteria2", "trojan", "shadowsocks"][i],
  network: i === 1 ? "udp" : "tcp", port: ["443", "8443", "4344", "5421"][i], enabled: true, status: "ok",
}));
const presets = inbounds.map(({ preset, title, network, port }) => ({
  id: preset, title, network, default_port: port, summary: network.toUpperCase(),
  node_mihomo: "1.19.36", node_core_status: "ok",
}));

const names = ["Alex Morgan", "Mila Kim", "Ivan Petrov", "Sara Costa", "Lena Mayer", "Jun Liu", "Olga Smirnova", "Leo Martin"];
const users = Array.from({ length: 96 }, (_, i) => {
  const name = i < names.length ? names[i] : "Studio " + (i + 1);
  const state = ["active", "expiring", "limited", "active", "expired", "active", "disabled", "expiring"][i % 8];
  const days = state === "expired" ? -3 : state === "expiring" ? 1 + i % 5 : 12 + i % 18;
  return {
    id: i + 1, name, state, contact: "@" + name.toLowerCase().replace(" ", "_"), tags: [],
    tariff_id: 1 + i % 2, source: "admin", expires_at: iso(days * 24), device_limit: 5, bound_devices: 1 + i % 4,
    online: i % 3 === 0 && state === "active", online_ips: [], traffic_limit: 128 * GiB,
    used_up: 2 * GiB, used_down: [32, 84, 126, 60, 12, 24, 4, 61][i % 8] * GiB,
  };
});
const counts = { all: users.length };
for (const { state } of users) counts[state] = (counts[state] ?? 0) + 1;

export function responseFor(key, query, lang) {
  if (key === "users") {
    const state = query.get("state") ?? "all";
    const search = query.get("q")?.toLowerCase() ?? "";
    const list = users.filter(user => {
      if (state === "attention") return user.state === "limited" || user.state === "expiring";
      return (state === "all" || user.state === state) && user.name.toLowerCase().includes(search);
    });
    return {
      users_total: users.length, total: list.length, hidden_total: 0, counts,
      items: list.slice(0, Number(query.get("limit") ?? list.length)),
    };
  }
  const fixtures = {
    "auth/me": { admin: { id: 1, username: "Demo", totp_enabled: true }, csrf_token: "demo" },
    "stats/overview": {
      online: users.filter(u => u.online).length, users_total: users.length, users_active: counts.active + counts.expiring,
      traffic_today: 798 * GiB, traffic_yesterday: 716 * GiB, expiring_7d: counts.expiring,
      top_month: users.slice(0, 5).map(({ id, name }, i) => ({ id, name, bytes: [282, 194, 151, 103, 71][i] * GiB })),
    },
    "stats/traffic": { points },
    "stats/nodes": { total: nodes.reduce((total, node) => total + node.bytes, 0), items: nodes },
    node: {
      ok: true, core: "mihomo v1.19.36", started_at: iso(-360),
      system: { cpu_percent: 32, mem_used: 5 * GiB, mem_total: 8 * GiB, net_rx_bps: 182400000, net_tx_bps: 43200000 },
    },
    nodes, inbounds, presets, folders: [], pools: [],
    updates: { available: false },
    settings: { device_binding: true },
    "payments/settings": { enabled: false },
    tariffs: (lang === "ru" ? ["Стандарт", "Плюс"] : ["Standard", "Plus"]).map((name, i) => ({
      id: i + 1, name, traffic_limit: 128 * GiB, duration_days: 30, device_limit: 5,
      reset_strategy: "period", device_mode: "bound", terms: [{ days: 30 }], pools: [],
    })),
  };
  return Object.hasOwn(fixtures, key) ? fixtures[key] : undefined;
}
