import { useQuery } from "@tanstack/react-query";
import { Link, type LinkOptions } from "@tanstack/react-router";
import { CheckCheck, Mail, MailOpen } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import type { Overview, Schemas } from "../api/client";
import { meQuery, useNodes, useOverview, useUpdates } from "../api/hooks";
import { Drawer } from "../components/overlay";
import { SymbolIcon } from "../components/symbol";
import { Button, Segmented } from "../components/ui";
import { t, useLocale } from "../i18n";
import { nodeLabel } from "../lib/node-label";
import "./notifications.css";

type Notice = {
  id: string;
  icon: "cloud_off" | "warning" | "schedule" | "download";
  title: string;
  detail: string;
  link: LinkOptions;
};

// Only active conditions belong here. A new outage, version or count gets its own read mark.
function notices(nodes: Schemas["NodeInfo"][], overview?: Overview, updates?: Schemas["UpdatesView"]) {
  const items: Notice[] = [];
  const system = { to: "/settings", search: { tab: "system" }, hash: "updates" } as const;
  for (const n of nodes) {
    if (!n.enabled) continue;
    if (n.status === "error") {
      items.push({
        id: `offline/${n.id}/${n.error_since ?? ""}`, icon: "cloud_off",
        title: t("inbox.offline"), detail: nodeLabel(n), link: { to: "/monitoring", search: { node: n.id } },
      });
    } else if (n.status === "ok" && n.listeners_ok < n.listeners) {
      items.push({
        id: `listeners/${n.id}/${n.listeners_ok}/${n.listeners}`, icon: "warning",
        title: t("inbox.listeners"), detail: nodeLabel(n) + " · " + t("nodes.listeners", { ok: n.listeners_ok, total: n.listeners }),
        link: { to: "/inbounds", search: { node: n.id } },
      });
    }
    if (n.update?.state === "failed") {
      items.push({
        id: `update/${n.id}/${n.update.at}`, icon: "warning",
        title: t("inbox.nodeUpdate"), detail: nodeLabel(n), link: { to: "/nodes" },
      });
    }
  }
  if (updates?.host?.state === "failed") {
    items.push({
      id: "host/" + updates.host.at, icon: "warning",
      title: t("inbox.panelUpdate"), detail: updates.host.version, link: system,
    });
  }
  if (overview && overview.expiring_7d > 0) {
    items.push({
      id: "expiring/" + overview.expiring_7d, icon: "schedule",
      title: t("inbox.expiring"), detail: t("inbox.clients", { n: overview.expiring_7d }),
      link: { to: "/users", search: { state: "expiring", q: "", hidden: "show" } },
    });
  }
  if (updates?.available) {
    items.push({
      id: "release/" + updates.latest, icon: "download",
      title: t("inbox.available"), detail: updates.latest, link: system,
    });
  }
  return items;
}

function readMarks(key: string): string[] {
  try {
    const marks = JSON.parse(localStorage.getItem(key) ?? "[]");
    if (Array.isArray(marks)) return marks.filter(mark => typeof mark === "string");
  } catch {
    // Storage may be blocked or the old value damaged.
  }
  return [];
}

export function NotificationCenter() {
  const admin = useQuery(meQuery).data?.admin;
  return admin ? <Inbox key={admin.id} storageKey={`mikan.inbox.v1.${admin.id}`} /> : null;
}

function Inbox({ storageKey }: { storageKey: string }) {
  const [open, setOpen] = useState(false);
  const [filter, setFilter] = useState<"all" | "unread">("all");
  const [read, setRead] = useState(() => readMarks(storageKey));
  const nodes = useNodes();
  const overview = useOverview({ poll: false });
  const updates = useUpdates();
  const queries = [nodes, overview, updates];
  const pending = queries.some(q => q.isPending);
  const partial = queries.some(q => q.isError);
  const locale = useLocale();
  const items = useMemo(
    () => notices(nodes.data ?? [], overview.data, updates.data),
    [nodes.data, overview.data, updates.data, locale],
  );
  const unread = items.filter(item => !read.includes(item.id));
  const shown = filter === "all" ? items : unread;
  const label = unread.length ? t("inbox.badge", { n: unread.length }) : t("inbox.title");

  // A failed refresh is not a recovery. Keep the old marks until all sources are available.
  useEffect(() => {
    if (pending || partial) return;
    const active = new Set(items.map(item => item.id));
    const current = read.filter(id => active.has(id));
    if (current.length !== read.length) setRead(current);
  }, [items, pending, partial, read]);

  useEffect(() => {
    try {
      if (read.length) localStorage.setItem(storageKey, JSON.stringify(read));
      else localStorage.removeItem(storageKey);
    } catch {
      // Marks still work in memory.
    }
  }, [read, storageKey]);

  useEffect(() => {
    const sync = (event: StorageEvent) => {
      if (event.key === storageKey || event.key === null) setRead(readMarks(storageKey));
    };
    window.addEventListener("storage", sync);
    return () => window.removeEventListener("storage", sync);
  }, [storageKey]);

  function toggle(id: string) {
    setRead(previous => previous.includes(id) ? previous.filter(mark => mark !== id) : [...previous, id]);
  }

  return (
    <Drawer
      open={open}
      onOpenChange={next => {
        setOpen(next);
        if (next) {
          setFilter("all");
          if (overview.isStale) void overview.refetch({ cancelRefetch: false });
        }
      }}
      trigger={
        <button type="button" className="icon-btn inbox-bell" aria-label={label} title={label}>
          <SymbolIcon name="notifications" filled={!!unread.length} />
          {unread.length > 0 && <span aria-hidden className="inbox-badge num">{unread.length > 99 ? "99+" : unread.length}</span>}
        </button>
      }
      title={t("inbox.title")}
      titleAction={
        <button type="button" className="icon-btn" aria-label={t("material.refresh")} title={t("material.refresh")}
          disabled={queries.some(q => q.isFetching)} onClick={() => queries.forEach(q => void q.refetch())}>
          <SymbolIcon name="refresh" size={20} />
        </button>
      }
      meta={t("inbox.about")}
      footer={
        <Button className="inbox-read-all" variant="primary" disabled={!unread.length}
          onClick={() => setRead([...read, ...unread.map(item => item.id)])}>
          <CheckCheck size={18} /> {t("inbox.readAll")}
        </Button>
      }
    >
      <div className="inbox">
        <Segmented<"all" | "unread"> block label={t("inbox.title")} value={filter} onChange={setFilter}
          options={[{ value: "all", label: t("inbox.all") }, { value: "unread", label: t("inbox.unread") }]} />
        {partial && <p role="status">{t("inbox.partial")}</p>}
        {!shown.length && !partial && (
          <div className="inbox-empty" role="status">
            <SymbolIcon name={pending ? "sync" : "cloud_done"} size={36} />
            {pending ? t("common.loading") : t(items.length ? "inbox.caughtUp" : "inbox.empty")}
          </div>
        )}
        <ul>
          {shown.map(item => {
            const seen = read.includes(item.id);
            const mark = t(seen ? "inbox.unreadAgain" : "inbox.read");
            return (
              <li key={item.id} data-unread={!seen || undefined}>
                <Link {...item.link} onClick={() => { if (!seen) toggle(item.id); setOpen(false); }}>
                  <span className="inbox-icon" data-urgent={item.icon === "cloud_off" || item.icon === "warning"}>
                    <SymbolIcon name={item.icon} size={21} />
                  </span>
                  <span><strong>{item.title}</strong><span>{item.detail}</span></span>
                </Link>
                <button className="icon-btn" type="button" aria-label={`${mark} · ${item.title} · ${item.detail}`} title={mark} onClick={() => toggle(item.id)}>
                  {seen ? <Mail size={18} /> : <MailOpen size={18} />}
                </button>
              </li>
            );
          })}
        </ul>
      </div>
    </Drawer>
  );
}
