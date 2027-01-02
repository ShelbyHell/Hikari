import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import * as Menu from "@radix-ui/react-dropdown-menu";
import { Link, Outlet, useNavigate, useRouterState } from "@tanstack/react-router";
import * as Dialog from "@radix-ui/react-dialog";
import { useEffect, useRef, useState } from "react";
import { SymbolIcon } from "../components/symbol";
import { InstallApp, InstallHelp } from "./install";
import { NotificationCenter } from "./notifications";
import { Appearance } from "./appearance";
import "./shell.css";
import { api, unwrap } from "../api/client";
import { meQuery, useNode, useOverview, useUpdates, useUsers } from "../api/hooks";
import { Logo } from "../components/atmosphere";
import { LangSwitch } from "../components/lang";
import { Avatar, Bar } from "../components/ui";
import { t, useLocale } from "../i18n";
import { num, uptime } from "../lib/format";

const NAV = [
  { to: "/", key: "overview", icon: "dashboard" },
  { to: "/users", key: "users", icon: "group" },
  { to: "/tariffs", key: "tariffs", icon: "badge" },
  { to: "/inbounds", key: "inbounds", icon: "settings_ethernet" },
  { to: "/nodes", key: "nodes", icon: "hub" },
  { to: "/monitoring", key: "monitoring", icon: "monitoring" },
  { to: "/payments", key: "payments", icon: "wallet" },
  { to: "/addons", key: "addons", icon: "extension" },
  { to: "/settings", key: "settings", icon: "settings" },
] as const;

// The sidebar folded to its icons on a wide screen, as the admin left it; per browser.
const FOLD_KEY = "mikan.sidebar";

function readFolded(): boolean {
  try {
    return localStorage.getItem(FOLD_KEY) === "folded";
  } catch {
    return false;
  }
}

export function Shell() {
  useLocale(); // the sidebar and the bar read their texts at render time
  const overview = useOverview({ poll: false });
  const [folded, setFolded] = useState(readFolded);
  const fold = () =>
    setFolded((f) => {
      try {
        if (f) localStorage.removeItem(FOLD_KEY);
        else localStorage.setItem(FOLD_KEY, "folded");
      } catch {
        // private mode: folded for this visit only
      }
      return !f;
    });
  const foldLabel = folded ? t("shell.unfold") : t("shell.fold");
  return (
    <>
      <div className="app" data-folded={folded || undefined}>
        <aside className="sidebar" aria-label={t("shell.sidebar")}>
          <div className="brand">
            <Logo />
            <span className="brand-name">Hikari</span>
            <button type="button" className="icon-btn fold-btn" onClick={fold} aria-label={foldLabel} title={foldLabel}>
              <SymbolIcon name={folded ? "menu" : "chevron_left"} size={21} />
            </button>
          </div>
          <nav className="nav" aria-label={t("shell.sections")}>
            {NAV.map((n) => (
              <Link key={n.to} to={n.to} className="nav-item" activeProps={{ className: "active", "aria-current": "page" }} activeOptions={{ exact: n.to === "/" }} aria-label={t(`nav.${n.key}`)} title={t(`nav.${n.key}`)}>
                <SymbolIcon name={n.icon} />
                <span className="nav-label">{t(`nav.${n.key}`)}</span>
                {n.to === "/users" && overview.data ? <span className="nav-count num">{num(overview.data.users_total)}</span> : null}
              </Link>
            ))}
          </nav>
          <div className="side-foot">
            <UpdateChip />
            <NodeCard />
          </div>
        </aside>
        <main className="main">
          <div className="utilities">
            <QuickSearch />
            <LangSwitch />
            <Appearance />
            <NotificationCenter />
            <AdminRow />
          </div>
          <Outlet />
        </main>
      </div>
      <MobileNav />
    </>
  );
}

// The phone's bottom bar has room for four sections; the rest sit under "More".
const MOBILE_MAIN = 4;

// A section is current on its own page and on the pages below it (/addons/telegram).
const isIn = (path: string, to: string) => path.endsWith(to) || path.includes(`${to}/`);

function MobileNav() {
  const path = useRouterState({ select: (s) => s.location.pathname });
  const navigate = useNavigate();
  const more = NAV.slice(MOBILE_MAIN);
  const inMore = more.some((n) => isIn(path, n.to));
  return (
    <nav className="mnav" aria-label={t("shell.sections")}>
      {NAV.slice(0, MOBILE_MAIN).map((n) => (
        <Link key={n.to} to={n.to} activeProps={{ className: "active", "aria-current": "page" }} activeOptions={{ exact: n.to === "/" }}>
          <SymbolIcon name={n.icon} />
          <span>{t(`navShort.${n.key}`)}</span>
        </Link>
      ))}
      <Menu.Root>
        <Menu.Trigger asChild>
          <button type="button" className={inMore ? "active" : undefined} aria-label={t("shell.more")}>
            <SymbolIcon name="more_horiz" />
            <span>{t("shell.more")}</span>
          </button>
        </Menu.Trigger>
        <Menu.Portal>
          <Menu.Content className="menu glass-strong" side="top" align="end" sideOffset={12}>
            {more.map((n) => (
              <Menu.Item key={n.to} className="menu-item" onSelect={() => void navigate({ to: n.to })} aria-current={isIn(path, n.to) ? "page" : undefined}>
                <SymbolIcon name={n.icon} /> {t(`nav.${n.key}`)}
              </Menu.Item>
            ))}
          </Menu.Content>
        </Menu.Portal>
      </Menu.Root>
    </nav>
  );
}

/** A new release: the way to the settings' Updates card. */
function UpdateChip() {
  const u = useUpdates();
  if (!u.data?.available) return null;
  return (
    <Link to="/settings" search={{ tab: "system" }} hash="updates" className="update-chip" title={t("shell.updateHint")}>
      <SymbolIcon name="download" size={20} />
      <span className="update-label truncate">{t("shell.update", { v: u.data.latest })}</span>
    </Link>
  );
}

function NodeCard() {
  const node = useNode();
  const n = node.data;
  if (!n && !node.isError) {
    return (
      <div className="node-card" aria-busy>
        <span className="sk" style={{ width: "60%" }} />
        <span className="sk mt-3" style={{ width: "90%" }} />
      </div>
    );
  }
  const memPct = n?.system.mem_total ? (n.system.mem_used / n.system.mem_total) * 100 : 0;
  return (
    <div className="node-card">
      <div className="node-top">
        <span className="node-name">{t("shell.server")}</span>
        <span className="node-indicator" data-online={n?.ok}>{n?.ok ? t("shell.running") : t("shell.offline")}</span>
      </div>
      <div className="node-sub">{n?.ok ? `${n.core}${n.started_at ? ` · ${uptime(n.started_at)}` : ""}` : t("shell.nodeDown")}</div>
      {n?.ok ? (
        <div className="node-bars">
          <span>CPU</span>
          <Bar pct={n.system.cpu_percent} label="CPU" />
          <span className="num">{Math.round(n.system.cpu_percent)}%</span>
          <span>RAM</span>
          <Bar pct={memPct} label="RAM" />
          <span className="num">{Math.round(memPct)}%</span>
        </div>
      ) : null}
    </div>
  );
}

function AdminRow() {
  const profileButton = useRef<HTMLButtonElement>(null);
  const [installHelp, setInstallHelp] = useState(false);
  const me = useQuery(meQuery);
  const release = useUpdates().data;
  const qc = useQueryClient();
  const navigate = useNavigate();
  const logout = useMutation({
    mutationFn: () => unwrap(api.POST("/api/v1/auth/logout")),
    onSettled: () => {
      qc.clear();
      void navigate({ to: "/login", search: {} });
    },
  });
  const name = me.data?.admin.username ?? "…";
  return (
    <>
      <Menu.Root>
        <Menu.Trigger asChild>
          <button ref={profileButton} className="profile-btn" aria-label={t("material.profile")} title={name}>
            <Avatar name={name} seed={4} />
            <span className="truncate">{name}</span>
            <SymbolIcon name="expand_more" size={18} />
          </button>
        </Menu.Trigger>
        <Menu.Portal>
          <Menu.Content className="menu glass-strong" align="end" sideOffset={10} collisionPadding={12}>
            <Menu.Label className="profile-label">
              <strong className="truncate">{name}</strong>
              <span>{me.data?.admin.totp_enabled ? t("shell.twoFactorOn") : t("shell.owner")}</span>
            </Menu.Label>
            <InstallApp onHelp={() => setInstallHelp(true)} />
            {release?.available && (
              <Menu.Item className="menu-item" onSelect={() => void navigate({ to: "/settings", search: { tab: "system" }, hash: "updates" })}>
                <SymbolIcon name="download" size={20} /> {t("shell.update", { v: release.latest })}
              </Menu.Item>
            )}
            <Menu.Item className="menu-item" onSelect={() => void navigate({ to: "/settings", search: { tab: "security" } })}>
              <SymbolIcon name="manage_accounts" size={20} /> {t("nav.settings")}
            </Menu.Item>
            <Menu.Item className="menu-item danger" onSelect={() => logout.mutate()} disabled={logout.isPending}>
              <SymbolIcon name="logout" size={20} /> {t("shell.logout")}
            </Menu.Item>
          </Menu.Content>
        </Menu.Portal>
      </Menu.Root>
      <InstallHelp returnFocus={profileButton} open={installHelp} onOpenChange={setInstallHelp} />
    </>
  );
}

function QuickSearch() {
  const [open, setOpen] = useState(false);
  useEffect(() => {
    const shortcut = (e: KeyboardEvent) => {
      if ((!e.metaKey && !e.ctrlKey) || (e.code !== "KeyK" && e.key.toLowerCase() !== "k")) return;
      if (document.querySelector('[role="dialog"], [role="alertdialog"]')) return;
      e.preventDefault();
      setOpen(true);
    };
    window.addEventListener("keydown", shortcut);
    return () => window.removeEventListener("keydown", shortcut);
  }, []);
  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger className="search-trigger" aria-keyshortcuts="Control+k Meta+k" aria-label={t("material.searchHint")} title={t("material.searchHint")}>
        <SymbolIcon name="search" size={23} />
        <span className="truncate">{t("material.search")}</span>
        <kbd>{/Mac|iPhone|iPad/.test(navigator.platform) ? "⌘ K" : "Ctrl K"}</kbd>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content className="dialog quick-search glass-strong" aria-describedby={undefined}>
          <Dialog.Title className="sr-only">{t("material.search")}</Dialog.Title>
          <Results close={() => setOpen(false)} />
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

// All creation actions open the same forms used by their pages. Nothing is submitted here.
const ACTIONS = [
  { key: "dashboard.newUser", icon: "person_add", link: { to: "/users", search: { state: "all", q: "", create: true } } },
  { key: "tariffs.new", icon: "badge", link: { to: "/tariffs", search: { tab: "tariffs", create: true } } },
  { key: "nodes.add", icon: "hub", link: { to: "/nodes", search: { create: true } } },
  { key: "inbounds.add", icon: "settings_ethernet", link: { to: "/inbounds", search: { create: true } } },
  { key: "material.expiringUsers", icon: "schedule", link: { to: "/users", search: { state: "expiring", q: "", hidden: "show" } } },
] as const;

function Results({ close }: { close: () => void }) {
  const [query, setQuery] = useState("");
  const [debounced, setDebounced] = useState("");
  const [selection, setSelection] = useState("");
  const input = useRef<HTMLInputElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const actionsOnly = query.trimStart().startsWith(">");
  const q = query.trim().slice(actionsOnly ? 1 : 0).trimStart();
  const userQuery = actionsOnly ? "" : q;
  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(userQuery), 220);
    return () => window.clearTimeout(timer);
  }, [userQuery]);
  const searchUsers = !!userQuery && userQuery === debounced;
  const users = useUsers({ state: "all", hidden: "hide", q: debounced }, { limit: 5, enabled: searchUsers });
  const matches = !searchUsers || users.isPlaceholderData ? [] : users.data?.items ?? [];
  const includes = (text: string) => text.toLowerCase().includes(q.toLowerCase());
  const actions = ACTIONS.filter(a => includes(t(a.key))).map(a => ({ ...a, id: a.key, label: t(a.key) }));
  const pages = actionsOnly ? [] : NAV.filter(n => includes(t(`nav.${n.key}`)) || includes(n.to)).map(n => ({
    id: n.key, label: t(`nav.${n.key}`), icon: n.icon, link: { to: n.to },
  }));
  const clients = matches.map(user => ({
    id: "client-" + user.id, label: user.name, icon: "person", link: { to: "/users", search: { state: "all", q: "", user: user.id } },
  } as const));
  const fallback = { id: "search", label: t("material.searchUser") + " «" + q + "»", icon: "search", link: { to: "/users", search: { state: "all", q } } } as const;
  const groups = [
    { title: t("material.quickActions"), items: actions },
    { title: t("shell.sections"), items: pages },
    { title: t("nav.users"), items: userQuery ? [...clients, fallback] : [] },
  ];
  // Preserve a keyboard selection when a debounced client match arrives above it.
  const ids = groups.flatMap(group => group.items.map(item => item.id));
  const active = ids.includes(selection) ? selection : ids[0];

  function change(value: string) {
    setQuery(value);
    setSelection("");
    list.current?.scrollTo(0, 0);
  }

  return (
    <>
      <div className="quick-input">
        <SymbolIcon name={actionsOnly ? "bolt" : "search"} />
        <input
          ref={input} aria-label={t("material.search")} placeholder={t("material.searchInput")}
          role="combobox" aria-expanded aria-controls="quick-results" aria-autocomplete="list"
          aria-activedescendant={active && "quick-" + active} value={query}
          onChange={e => change(e.target.value)}
          onKeyDown={e => {
            if (e.nativeEvent.isComposing || !active) return;
            if (e.key === "Enter") {
              e.preventDefault();
              document.getElementById("quick-" + active)?.click();
              return;
            }
            if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(e.key) || e.shiftKey || e.metaKey || e.ctrlKey) return;
            e.preventDefault();
            const step = e.key === "ArrowDown" ? 1 : -1;
            const next = e.key === "Home" ? 0 : e.key === "End" ? ids.length - 1 : (ids.indexOf(active) + step + ids.length) % ids.length;
            const id = ids[next]!;
            setSelection(id);
            document.getElementById("quick-" + id)?.scrollIntoView({ block: "nearest" });
          }}
        />
        <Dialog.Close className="icon-btn" aria-label={t("common.close")}><SymbolIcon name="close" size={20} /></Dialog.Close>
      </div>
      <div id="quick-results" className="quick-results" role="listbox" ref={list} aria-label={t("material.goTo")}>
        {groups.map(group => group.items.length > 0 && (
          <div role="group" aria-label={group.title} key={group.title}>
            <div className="quick-label" aria-hidden>{group.title}</div>
            {group.items.map(item => (
              <Link key={item.id} {...item.link} role="option" tabIndex={-1}
                id={"quick-" + item.id} aria-selected={active === item.id}
                onPointerMove={e => { if (e.pointerType === "mouse") setSelection(item.id); }} onClick={close}>
                <SymbolIcon name={item.icon} size={22} />
                <span className={group.items === actions ? undefined : "truncate"}>{item.label}</span>
                <SymbolIcon name={item.id === active ? "keyboard_return" : "arrow_outward"} size={18} />
              </Link>
            ))}
          </div>
        ))}
      </div>
      {!active && <p className="quick-empty" role="status">{t("material.actionsEmpty")}</p>}
      <div className="quick-footer">
        <button type="button" aria-pressed={actionsOnly} onClick={() => {
          change(actionsOnly ? q : "> " + q);
          input.current?.focus();
        }}>
          <kbd>&gt;</kbd> {t("material.actionsOnly")}
          {actionsOnly && <SymbolIcon name="check" size={18} />}
        </button>
      </div>
    </>
  );
}
