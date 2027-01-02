<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-en-dark.svg">
  <img alt="Hikari — VPN panel on the mihomo core (an unofficial fork of mikan)" src=".github/assets/banner-en-light.svg" width="100%">
</picture>

<br>

**A fast, beautiful VPN panel on the [mihomo](https://github.com/MetaCubeX/mihomo) core — one command to install, nothing to babysit.**

[![Docs](https://img.shields.io/badge/docs-shelbyhell.github.io%2FHikari-f07a2e?style=flat-square)](https://shelbyhell.github.io/Hikari)
[![Release](https://img.shields.io/github/v/release/ShelbyHell/Hikari?color=f07a2e&label=release&style=flat-square)](https://github.com/ShelbyHell/Hikari/releases)
[![Image](https://img.shields.io/badge/ghcr.io-shelbyhell%2Fhikari-2b8c9e?style=flat-square&logo=docker&logoColor=white)](https://github.com/ShelbyHell/Hikari/pkgs/container/hikari)
[![License](https://img.shields.io/badge/license-GPL--3.0-2f9e6b?style=flat-square)](LICENSE)
[![mihomo](https://img.shields.io/badge/core-mihomo%201.19.36-9e8eff?style=flat-square)](https://github.com/MetaCubeX/mihomo)

**English** · [Русский](README.ru.md) · [简体中文](README.zh-CN.md) · [فارسی](README.fa.md) · [Türkçe](README.tr.md) · [Español](README.es.md)

</div>

---

> [!IMPORTANT]
> **An unofficial fork.** Hikari is not affiliated with or supported by the mikan project. Support comes only from the fork's author ([ShelbyHell/Hikari](https://github.com/ShelbyHell/Hikari)). The original mikan is at [Miroshka000/mikan](https://github.com/Miroshka000/mikan).

<details>
<summary><strong>Panel screenshots on desktop and mobile</strong></summary>

The overview and client list show demo data. Select a screenshot to enlarge it.

<p align="center">
  <a href=".github/assets/screens/en/dashboard.png"><img width="76%" src=".github/assets/screens/en/dashboard.png" alt="Overview with traffic and server resources in light mode"></a>
  <a href=".github/assets/screens/en/phone-dashboard.png"><img width="21%" src=".github/assets/screens/en/phone-dashboard.png" alt="Mobile overview in dark mode"></a>
</p>
<p align="center">
  <a href=".github/assets/screens/en/users.png"><img width="76%" src=".github/assets/screens/en/users.png" alt="Client table with plans, quotas and expiry dates in dark mode"></a>
  <a href=".github/assets/screens/en/phone-users.png"><img width="22%" src=".github/assets/screens/en/phone-users.png" alt="Mobile client cards in light mode"></a>
</p>
</details>

## Install

On a fresh Ubuntu 22.04+ or Debian 12+ server (amd64 or arm64):

```bash
curl -fsSL https://github.com/ShelbyHell/Hikari/releases/latest/download/install.sh | sudo bash
```

The installer asks for the panel language and an optional domain, checks that the domain points to the server, installs Docker if needed, picks REALITY camouflage sites next to your server and prints your admin link. Run `hikari` again at any time for the management menu.

A node for an existing panel: the panel's **Nodes** page (or `hikari node add`) gives the command with its key:

```bash
curl -fsSL https://github.com/ShelbyHell/Hikari/releases/latest/download/install.sh | sudo bash -s -- --join KEY
```

Without questions, for scripts: `… | sudo bash -s -- --yes --lang en --domain vpn.example.com --email you@example.com` (all flags: `hikari install --help`).

## Admin panel

- On **Overview**, select the sliders next to **New client**. Hide widgets, drag them into place or move them with the arrow buttons, then select **Save**.
- Press `Ctrl+K` or `⌘K` and type `>` for quick actions. On a phone, tap the magnifying glass and choose **Actions only**. Open a form to create a client, plan, node or protocol, or view expiring subscriptions.
- The bell shows current node and protocol issues, expiring subscriptions and updates. Select a notification to open the relevant page. The browser saves each administrator’s layout and read status separately.
- To open the panel from your home screen, visit it over HTTPS with a trusted certificate and choose **Install Hikari** from the profile menu. On iPhone or iPad, use **Share** → **Add to Home Screen** in Safari. The app needs a connection to the server.

## Why Hikari

<table>
<tr>
<td width="50%" valign="top">

### 🛡️ Survives blocking on its own
Hikari watches whether real clients still reach each protocol. When a port gets blocked on the way, it moves the protocol to a free HTTPS port; when a REALITY camouflage site stops working, it picks a new one next to your server.

</td>
<td width="50%" valign="top">

### 📱 Every app gets what it can use
Subscriptions detect the app — Happ, v2RayTun, Koala Clash, SlothClash, Clash Verge, FlClash, ClashFest, Hiddify, Shadowrocket and more — and hand it only the protocols it actually supports. No more “it doesn't work for me”.

</td>
</tr>
<tr>
<td valign="top">

### 📊 Byte-exact accounting
mihomo is embedded as a library, so traffic is counted per user on every connection — not sampled. Plans by time and gigabytes, billing days, device limits and device binding against key sharing. Since every connection is known by its user, the torrent blocker bans the one who torrents on every node, not a shared IP.

</td>
<td valign="top">

### 🤖 Telegram bot and Mini App built in
Subscribers check their plan, devices and connection guides in a bot you set up in the panel, open the subscription page as a Telegram Mini App and get notified before it expires. They can also buy and renew — Telegram Stars, cards and SBP through YooKassa, or crypto through CryptoBot — and the panel hands out the link by itself. Broadcasts respect Telegram's limits.

</td>
</tr>
<tr>
<td valign="top">

### 🪶 Light as a feather
Go and PostgreSQL, three small containers. On a working server with clients: **~14 MB RAM** for the panel, **~50 MB** for the database, **~40 MB** for the VPN core.

</td>
<td valign="top">

### 🔒 Locked down by default
Secret admin link on a random port, HTTPS with Let's Encrypt (even for a bare IP), argon2id, TOTP 2FA, CSRF protection, strict CSP, audit log. Containers run non-root, read-only, with all capabilities dropped.

</td>
</tr>
<tr>
<td valign="top">

### 🌐 WARP and server cascades
Each node can have its own WARP — registered in one click or from your WireGuard config — and protocols can leave through another node of the panel (client → node A → node B → internet). Chosen protocols, domains and networks take those ways out, everything else goes direct.

</td>
<td valign="top">

### 🧩 API and keys for integrations
A REST API documented right in the panel, with read-only or full-access keys for bots, billing and monitoring.

</td>
</tr>
</table>

## Promo codes

Admins can create discount codes and codes for bonus days or traffic. Subscribers apply
codes in the Telegram Mini App, which also shows their redemption history. Bonus traffic
can go to the main balance or a selected pool. Discounted invoices are available only
through payment methods that support refunds: Telegram Stars and adapters that advertise
refund support. Hikari can then return a payment if its promo reservation expires before
the provider confirms it.

## Support access

When you need help, you open a temporary access yourself: Settings → Support, for 2, 6 or 24 hours, at the "view", "change" or "terminal" level. Without that button nobody, Hikari's developers included, gets into the panel: the project has no standing access to your servers, and the panel connects nowhere by itself. Every operator action goes into the audit log, access is revoked with one button, and the terminal needs your password and 2FA and is recorded. To turn the feature off for good, use the switch on the same card or run `hikari support-access off` on the server. Paid support rules: [on the website](https://shelbyhell.github.io/Hikari/support/paid/).

## Protocols

Hikari generates keys for each preset and includes only compatible connections in each app’s subscription.

| Protocol | Clash apps<br><sub>mihomo core</sub> | Xray apps<br><sub>Happ, v2RayTun</sub> | sing-box apps<br><sub>Hiddify, Karing</sub> |
|---|:---:|:---:|:---:|
| VLESS · REALITY · Vision | ✅ | ✅ | ✅ |
| VLESS · REALITY · XHTTP | ✅ | ✅ | — |
| VLESS · REALITY · gRPC | ✅ | ✅ | ✅ |
| VLESS PQ (post-quantum encryption) | ✅ | ✅ | — |
| Trojan · REALITY | ✅ | ✅ | ✅ |
| VLESS · TLS · XHTTP | ✅ | ✅ | — |
| VLESS · TLS · Vision | ✅ | ✅ | ✅ |
| VLESS · TLS · WebSocket | ✅ | ✅ | ✅ |
| Hysteria2 | ✅ | ✅ | ✅ |
| Hysteria2 · Gecko | ✅ 1.19.26+ | — | — |
| TUIC v5 | ✅ | — | ✅ |
| AnyTLS | ✅ | — | ✅ |
| TrustTunnel | ✅ | — | — |
| NaiveProxy · HTTPS / QUIC | ✅ 1.19.36+ | — | — |
| ShadowQUIC | ✅ | — | — |
| Mieru | ✅ | — | — |
| Shadowsocks-2022 ¹ | ✅ | ✅ | ✅ |
| Sudoku v1 ¹ | ✅ 1.19.17+ | — | — |
| Sudoku v2 | ✅ 1.19.36+ | — | — |
| Snell v3 ¹ | ✅ | — | — |
| Snell v4 / v5 ¹ | ✅ 1.19.26+ | — | — |
| Snell v6 ¹ | ✅ 1.19.34+ | — | — |
| VMess (custom config) | ✅ | ✅ | ✅ |

<sub>¹ These presets share a key across users, so Hikari cannot track or limit traffic per user. NaiveProxy and Sudoku v2 use individual credentials. Version numbers in the Clash column refer to the app’s mihomo core. Snell v6 with <code>userkey</code> requires 1.19.35+.</sub>

## How it works

```mermaid
flowchart LR
    A[Browser] -- HTTPS, secret link --> P[Hikari panel<br>users · plans · subscriptions]
    P -- unix socket / pinned TLS --> N1[Hikari node<br>mihomo inside]
    P -- pinned TLS --> N2[remote node]
    C[VPN apps] -- REALITY · QUIC · … --> N1
    C --> N2
    C -. subscription .-> P
```

The panel and the node are two processes from one image. Update or restart the panel — VPN keeps running. Add remote nodes with a join key from the **Nodes** page.

## Managing the server

Run `hikari` for the menu, or use the commands directly:

| Command | What it does |
|---|---|
| `hikari status` | containers, versions, health, available update |
| `hikari logs [panel\|node]` | live logs |
| `hikari url` | admin link |
| `hikari reset-password` · `reset-path` · `disable-2fa` | regain access |
| `hikari update` | update now (backup first, automatic rollback) |
| `hikari backup` · `restore FILE` | backups in `/opt/mikan/backups` |
| `hikari node …` · `hikari inbound …` | nodes and protocols |
| `hikari targets scan` · `apply` | REALITY camouflage sites next to the server |
| `hikari join KEY` | on a node: take a new key from the panel |
| `hikari restart` | restart the containers |
| `hikari doctor` | check the server: Docker, ports, firewall, clock, DNS, disk |
| `hikari support CODE` | send diagnostics to a support ticket when the panel is down |
| `hikari support-access on\|off` | allow or forbid support access on this server |
| `hikari uninstall` | stop and remove the command, keep the data |

## Updates

The panel checks for a new release once a day and shows what changed. Turn on **auto-update** in settings, or press **Update**: the host updater pulls the image from GitHub Packages, backs up, migrates the database, restarts and rolls back if the new version does not come up healthy. Every release manifest is signed.

On 0.4.4 or older, update to 0.4.5 first; the move to 0.5 and PostgreSQL then comes through the Update button too. If you skipped 0.4.5, the install command above updates an existing server.

## Building from source

```bash
docker buildx build -t hikari:dev .            # panel + node image
cd web && pnpm install && pnpm dev            # admin UI with hot reload
MIKAN_TEST_DATABASE_URL=postgres://… go test ./...   # Go 1.27, a test PostgreSQL 18 and pg_dump
cd installer && cargo test                    # the installer (Rust)
```

Development happens on the `dev` branch; pull requests into `main` are built and tested, releases are published from tags.

## ⛔ Forks and third-party builds

> [!CAUTION]
> **The official mikan lives only here:** the repository `Miroshka000/mikan`, the image `ghcr.io/miroshka000/mikan` and releases signed with the mikan key. Official addons come only from the `getmikan/marketplace` catalog; the community registry `getmikan/marketplace-community` lists third-party addons that mikan does not review and is not responsible for. Anything else is not mikan, whatever it calls itself.
>
> **The mikan project considers every fork and every build from other sources potentially unsafe.**
>
> **Official builds can be checked.** Every release is built automatically from the open code of this repository and signed, and the panel and the installer take updates only with that signature. What someone else's build is made of, only its author knows.
>
> **A fork does not get our updates.** It cannot sign releases with the mikan key, so fixes of bugs and vulnerabilities do not reach it until its author carries them over, if ever.
>
> **We do not support forks.** We do not review them and are not responsible for bugs, vulnerabilities or lost data in them. Questions about someone else's build are not handled in the chat or in issues.
>
> **The name is not part of the license.** GPL v3 covers the code, not the name mikan or its logo (GPL v3 section 7, see [NOTICE.md](NOTICE.md) and [TRADEMARK.md](TRADEMARK.md)). A fork must use another name and must not pass itself off as mikan.

## License

Hikari is a fork of mikan, free software under the [GNU GPL v3](LICENSE) with the additional terms in [NOTICE.md](NOTICE.md): keep the attribution, do not pass a modified version off as the original, no rights to the upstream name and the logo. Copyright (C) 2026 Miroshka and Mikan. It embeds [mihomo](https://github.com/MetaCubeX/mihomo) (GPL-3.0) and adapts parts of [3x-ui](https://github.com/MHSanaei/3x-ui) (GPL-3.0). Fonts: Unbounded, Onest, JetBrains Mono (SIL OFL 1.1).

<div align="center">
<sub>Hikari — an unofficial fork of mikan</sub>
</div>
