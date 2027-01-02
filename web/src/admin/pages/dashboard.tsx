import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useMemo, useState } from "react";
import { errorText, type Overview, type User } from "../../api/client";
import { meQuery, onePeriod, useInbounds, useNode, useNodes, useNodeShares, useOverview, userActions, useServerTraffic, useUserMutation, useUsers } from "../../api/hooks";
import { buckets, TrafficChart, type Range } from "../../components/chart";
import { QueryBoundary, StaleNotice } from "../../components/query";
import { SymbolIcon } from "../../components/symbol";
import { useToast } from "../../components/toast";
import { Avatar, Bar, Button, ErrorState, PageHeader, Pill, Segmented, Skeleton, StatePill } from "../../components/ui";
import { getLocale, t } from "../../i18n";
import { bits, bytes, dateShort, expiryText, maskedAs, num, uptime } from "../../lib/format";
import { nodeLabel } from "../../lib/node-label";
import { useDashboardLayout } from "./dashboard-layout";
import "./dashboard.css";

export function Dashboard() {
  const admin = useQuery(meQuery).data?.admin;
  return admin ? <OverviewPage key={admin.id} adminId={admin.id} /> : null;
}

function OverviewPage({ adminId }: { adminId: number }) {
  const node = useNode();
  const nodes = useNodes();
  const { visible, customize, reset } = useDashboardLayout(adminId, (nodes.data?.length ?? 0) >= 2);
  const widgets = {
    summary: <Kpis />,
    traffic: <TrafficCard />,
    resources: <ServerCard />,
    attention: <AttentionCard />,
    top: <TopCard />,
    protocols: <ProtocolsCard />,
    nodes: <NodeTrafficCard />,
  };
  const status = node.isError ? t("errors.network") : node.data ? (node.data.ok ? t("dashboard.statusOk") : t("dashboard.statusDown")) : t("dashboard.statusChecking");
  const today = new Intl.DateTimeFormat(getLocale(), { weekday: "long", day: "numeric", month: "long" }).format(new Date());
  return (
    <>
      <PageHeader
        title={t("dashboard.title")}
        sub={
          <span className="overview-date">
            <span>{today.charAt(0).toUpperCase()}{today.slice(1)}</span>
            <span data-online={node.isError ? false : node.data?.ok}>{status}</span>
          </span>
        }
        actions={
          <div className="dashboard-actions">
            {customize}
            <Link to="/users" search={{ state: "all", q: "", create: true }} className="btn btn-primary new-client" aria-label={t("dashboard.newUser")}>
              <SymbolIcon name="add" />
              <span>{t("dashboard.newUser")}</span>
            </Link>
          </div>
        }
      />
      <div className="dashboard-widgets">
        {visible.map(id => <div key={id} data-widget={id}>{widgets[id]}</div>)}
        {!visible.length && (nodes.isPending ? <Skeleton style={{ height: 140 }} /> : (
          <div className="card glass state-box w-full">
            <h2>{t("dashboardLayout.empty")}</h2>
            <Button className="mt-3" onClick={reset}>{t("dashboardLayout.reset")}</Button>
          </div>
        ))}
      </div>
    </>
  );
}

function Kpi({ i, label, value, foot }: { i: number; label: string; value: React.ReactNode; foot: React.ReactNode }) {
  const icon = (["wifi", "group", "swap_vert", "schedule"] as const)[i]!;
  return (
    <section className="card kpi reveal" style={{ "--i": i } as React.CSSProperties}>
      <div className="kpi-label">{label}<span className="kpi-icon"><SymbolIcon name={icon} filled /></span></div>
      <div className="kpi-value num">{value}</div>
      <div className="kpi-foot">{foot}</div>
    </section>
  );
}

/** A card that has nothing to show because its data did not load: a way to try again, never an empty "all good". */
function CardError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  return <ErrorState text={errorText(error)} onRetry={onRetry} />;
}

function Kpis() {
  const o = useOverview();
  const d = o.data;
  if (!d) {
    if (o.isError) {
      return (
        <section className="card glass">
          <CardError error={o.error} onRetry={() => void o.refetch()} />
        </section>
      );
    }
    return (
      <div className="overview-kpis" role="status" aria-busy aria-label={t("common.loading")}>
        {[0, 1, 2, 3].map((i) => (
          <section key={i} className="card kpi">
            <Skeleton style={{ width: "50%" }} />
            <Skeleton style={{ width: "40%", height: 28, marginTop: 8 }} />
          </section>
        ))}
      </div>
    );
  }
  const delta = d.traffic_yesterday > 0 ? Math.round(((d.traffic_today - d.traffic_yesterday) / d.traffic_yesterday) * 100) : null;
  const [value, unit] = bytes(d.traffic_today).split(" ");
  return (
    <>
      {o.isError ? <StaleNotice onRetry={() => void o.refetch()} retrying={o.isFetching} /> : null}
      <KpiGrid d={d} delta={delta} value={value} unit={unit} />
    </>
  );
}

function KpiGrid({ d, delta, value, unit }: { d: Overview; delta: number | null; value?: string; unit?: string }) {
  return (
    <div className="overview-kpis">
      <Kpi i={0} label={t("dashboard.online")} value={num(d.online)} foot={<span>{t("dashboard.onlineFoot")}</span>} />
      <Kpi i={1} label={t("dashboard.active")} value={num(d.users_active)} foot={<span>{t("dashboard.activeFoot", { total: num(d.users_total) })}</span>} />
      <Kpi
        i={2}
        label={t("dashboard.trafficToday")}
        value={
          <>
            {value}
            <small>{unit}</small>
          </>
        }
        foot={
          delta === null ? (
            <span>{t("dashboard.noTrafficYesterday")}</span>
          ) : (
            <span className={delta >= 0 ? "text-[var(--leaf-700)]" : ""}>{delta >= 0 ? t("dashboard.moreThanYesterday", { pct: delta }) : t("dashboard.lessThanYesterday", { pct: -delta })}</span>
          )
        }
      />
      <Kpi
        i={3}
        label={t("dashboard.expiring7d")}
        value={num(d.expiring_7d)}
        foot={
          d.expiring_7d > 0 ? (
            // The count is of all users, hidden ones too: the list it opens shows them as well.
            <Link to="/users" search={{ state: "expiring", q: "", hidden: "show" }} className="link-btn">
              {t("dashboard.showList")} <SymbolIcon name="arrow_forward" size={16} />
            </Link>
          ) : (
            <span>{t("dashboard.noneExpiring")}</span>
          )
        }
      />
    </div>
  );
}

function TrafficCard() {
  const [range, setRange] = useState<Range>("24h");
  const traffic = useServerTraffic(range);
  const points = useMemo(() => buckets(traffic.data?.points ?? [], range), [traffic.data, range]);
  const totalDown = points.reduce((a, p) => a + p.down, 0);
  const totalUp = points.reduce((a, p) => a + p.up, 0);
  return (
    <section className="card glass reveal overview-traffic" style={{ "--i": 4 } as React.CSSProperties} aria-labelledby="traffic-title">
      <div className="card-head">
        <h2 className="card-title" id="traffic-title">{t("dashboard.traffic")}</h2>
        <Segmented
          label={t("dashboard.period")}
          value={range}
          onChange={setRange}
          options={[
            { value: "24h", label: t("dashboard.range24h") },
            { value: "7d", label: t("dashboard.range7d") },
            { value: "30d", label: t("dashboard.range30d") },
          ]}
        />
      </div>
      <QueryBoundary query={traffic} pending={<Skeleton style={{ height: 220, borderRadius: 16 }} />}>
        {() => traffic.isPlaceholderData ? <Skeleton style={{ height: 234 }} /> : (
          <>
            <div className="traffic-totals">
              <span>{t("chart.down")} <b className="num">{bytes(totalDown)}</b></span>
              <span>{t("chart.up")} <b className="num">{bytes(totalUp)}</b></span>
            </div>
            <TrafficChart key={range} points={points} range={range} />
          </>
        )}
      </QueryBoundary>
    </section>
  );
}

function Meter({ value, label }: { value?: number; label: string }) {
  const percent = Math.max(0, Math.min(100, Math.round(value ?? 0)));
  return (
    <div className="overview-meter">
      <svg viewBox="0 0 120 120" aria-hidden="true">
        <g transform="rotate(135 60 60)" fill="none" stroke="currentColor" strokeWidth={11} strokeLinecap="round">
          <circle cx="60" cy="60" r="51" pathLength="100" strokeDasharray="75 100" opacity=".15" />
          {percent > 0 && <circle cx="60" cy="60" r="51" pathLength="100" strokeDasharray={`${percent * .75} 100`} />}
        </g>
      </svg>
      <strong className="num">{value === undefined ? "—" : <>{percent}<small>%</small></>}</strong>
      <span>{label}</span>
    </div>
  );
}

function ServerCard() {
  const node = useNode();
  const n = node.data;
  const system = n?.ok ? n.system : undefined;
  const memPct = system?.mem_total ? (system.mem_used / system.mem_total) * 100 : undefined;
  return (
    <section className="card glass reveal resources" style={{ "--i": 5 } as React.CSSProperties} aria-labelledby="srv-title">
      <div className="card-head">
        <h2 className="card-title" id="srv-title">{t("material.resources")}</h2>
        <Link to="/monitoring" aria-label={t("nav.monitoring")} className="icon-btn"><SymbolIcon name="arrow_outward" size={21} /></Link>
      </div>
      <div className="resource-caption">{n?.ok ? n.core : t("dashboard.nodeState")}{n?.ok && n.started_at ? " · " + t("dashboard.uptime", { uptime: uptime(n.started_at) }) : ""}</div>
      {n && !n.ok ? (
        <div className="banner err mb-4" role="alert">
          <span>
            {t("dashboard.nodeUnreachable")} <span className="mono whitespace-nowrap">hikari logs node</span>
          </span>
        </div>
      ) : null}
      {node.isError ? (
        n ? (
          <StaleNotice onRetry={() => void node.refetch()} retrying={node.isFetching} />
        ) : (
          <CardError error={node.error} onRetry={() => void node.refetch()} />
        )
      ) : null}
      <div className="resource-meters">
        <Meter label="CPU" value={system?.cpu_percent} />
        <Meter label={t("dashboard.memory")} value={memPct} />
      </div>
      <div className="resource-net">
        <span>{t("material.network")}</span>
        <span className="num"><SymbolIcon name="arrow_downward" size={19} /><span className="sr-only">{t("chart.down")}</span>{system ? bits(system.net_rx_bps) : "—"}</span>
        <span className="num"><SymbolIcon name="arrow_upward" size={19} /><span className="sr-only">{t("chart.up")}</span>{system ? bits(system.net_tx_bps) : "—"}</span>
      </div>
    </section>
  );
}

const INBOUNDS_SHOWN = 4;

function ProtocolsCard() {
  const inbounds = useInbounds();
  const [allInbounds, setAllInbounds] = useState(false);
  const list = inbounds.data ?? [];
  return (
    <section className="card glass reveal" style={{ "--i": 7 } as React.CSSProperties} aria-labelledby="protocols-title">
      <div className="card-head">
        <h2 className="card-title" id="protocols-title">{t("material.protocols")}</h2>
        <Link to="/inbounds" className="icon-btn" aria-label={t("nav.inbounds")}><SymbolIcon name="arrow_outward" size={21} /></Link>
      </div>
      {inbounds.isPending && <Skeleton style={{ height: 80 }} />}
      {inbounds.isError && !inbounds.data ? <CardError error={inbounds.error} onRetry={() => void inbounds.refetch()} /> : null}
      {inbounds.data && !list.length && <Link className="btn btn-glass" to="/inbounds"><SymbolIcon name="add" size={18} />{t("nav.inbounds")}</Link>}
      <div className="row-list">
        {list.map((l, i) => (
          <div key={l.id} className={`grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 py-3${i >= INBOUNDS_SHOWN && !allInbounds ? " hidden" : ""}`}>
            <div className="min-w-0">
              <div className="truncate text-[13px] font-medium">{l.sub_name || l.name}</div>
              <div className="truncate text-xs text-[var(--ink-500)]">
                {l.port}/{l.network}
                {l.dest ? ` · ${t("inbounds.maskedAs", { dest: maskedAs(l) })}` : ""}
              </div>
            </div>
            {!l.enabled ? (
              <Pill tone="off">{t("inbounds.off")}</Pill>
            ) : l.status === "error" ? (
              <Pill tone="bad">{t("inbounds.error")}</Pill>
            ) : l.status === "ok" ? (
              <Pill tone="ok">{t("inbounds.ok")}</Pill>
            ) : (
              <Pill tone="off">…</Pill>
            )}
          </div>
        ))}
      </div>
      {list.length > INBOUNDS_SHOWN ? (
        <button type="button" className="link-btn mt-1 text-[13px]" aria-expanded={allInbounds} onClick={() => setAllInbounds((v) => !v)}>
          {allInbounds ? t("dashboard.lessInbounds") : t("dashboard.moreInbounds", { n: list.length - INBOUNDS_SHOWN })}
        </button>
      ) : null}
      <div className="panel-soft mt-3 flex shrink-0 items-start gap-2 p-3 text-xs leading-4 text-[var(--ink-600)]">
        <SymbolIcon name="shield" size={16} />
        <span>{t("dashboard.safetyNote")}</span>
      </div>
    </section>
  );
}

/**
 * What each node carried and its share of the whole. With one node there is nothing to
 * compare, and the card is not there.
 */
function NodeTrafficCard() {
  const [range, setRange] = useState<Range>("24h");
  const shares = useNodeShares(range);
  const total = shares.data?.total ?? 0;
  return (
    <section className="card glass reveal" style={{ "--i": 8 } as React.CSSProperties} aria-labelledby="node-traffic-title">
      <div className="card-head">
        <div>
          <h2 className="card-title" id="node-traffic-title">
            {t("dashboard.nodeTraffic")}
          </h2>
          <div className="card-sub">{shares.data ? t("dashboard.nodeTrafficSub", { total: bytes(total) }) : "…"}</div>
          {/* The per-node accounting is younger than the period: a shorter one shows the same. */}
          {shares.data?.since ? <div className="card-sub">{t("dashboard.nodeTrafficSince", { date: dateShort(shares.data.since) })}</div> : null}
        </div>
        <Segmented
          label={t("dashboard.period")}
          value={range}
          onChange={setRange}
          options={[
            { value: "24h", label: t("dashboard.range24h") },
            { value: "7d", label: t("dashboard.range7d") },
            { value: "30d", label: t("dashboard.range30d") },
          ]}
        />
      </div>
      <QueryBoundary
        query={shares}
        pending={
          <div className="space-y-3" role="status" aria-busy aria-label={t("common.loading")}>
            <Skeleton style={{ height: 36 }} />
            <Skeleton style={{ height: 36 }} />
          </div>
        }
      >
        {(data) =>
          total === 0 ? (
            <p className="py-6 text-center text-[13px] text-[var(--ink-500)]">{t("dashboard.nodeTrafficEmpty")}</p>
          ) : (
            <ul className="row-list" aria-busy={shares.isPlaceholderData}>
              {data.items.map((n) => {
                const pct = (n.bytes / total) * 100;
                return (
                  <li key={n.id} className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-2 py-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,2fr)_auto]">
                    <span className="truncate text-[13px] font-medium">{nodeLabel(n)}</span>
                    <span className="num text-right text-[13px] sm:order-3 sm:min-w-[132px]">
                      <b className="font-semibold">{bytes(n.bytes)}</b> <span className="text-[var(--ink-500)]">{percent(pct)}</span>
                    </span>
                    <Bar pct={pct} label={nodeLabel(n)} className="col-span-2 sm:order-2 sm:col-span-1 [&>i]:!bg-[var(--mikan-400)]" />
                  </li>
                );
              })}
            </ul>
          )
        }
      </QueryBoundary>
    </section>
  );
}

/** A share of the whole: tenths below 10 % (a node with 0.4 % is not "0 %"), whole numbers above. */
function percent(p: number): string {
  return `${p < 10 ? (Math.round(p * 10) / 10).toLocaleString(getLocale()) : Math.round(p)}%`;
}

const ATTENTION_ROWS = 5;

function AttentionCard() {
  // Out of traffic, then expiring, then expired: one request, five rows, every half minute.
  const attention = useUsers({ state: "attention", q: "" }, { limit: ATTENTION_ROWS, refetchInterval: 30_000 });
  const toast = useToast();
  const extend = useUserMutation(userActions.extend);
  const list: User[] = attention.data?.items ?? [];
  // A list that did not load is not "all good": the users it would have shown are missing.
  const failed = attention.data === undefined && attention.isError ? attention : undefined;
  const loading = !failed && attention.data === undefined;
  const retry = () => void attention.refetch();
  return (
    <section className="card glass reveal flex flex-col" style={{ "--i": 6 } as React.CSSProperties} aria-labelledby="att-title">
      <div className="card-head">
        <div>
          <h2 className="card-title" id="att-title">
            {t("dashboard.attention")}
          </h2>
          <div className="card-sub">{loading || failed ? "…" : list.length ? t("dashboard.attentionSub") : t("dashboard.allGood")}</div>
        </div>
      </div>
      {failed ? (
        <CardError error={failed.error} onRetry={retry} />
      ) : loading ? (
        <div className="space-y-3" role="status" aria-busy aria-label={t("common.loading")}>
          <Skeleton style={{ height: 36 }} />
          <Skeleton style={{ height: 36 }} />
        </div>
      ) : list.length === 0 ? (
        <p className="flex flex-1 items-center justify-center py-6 text-center text-[13px] text-[var(--ink-500)]">{t("dashboard.attentionEmpty")}</p>
      ) : (
        <div className="row-list">
          {list.map((u) => {
            const exp = expiryText(u.expires_at);
            return (
              <div key={u.id} className="grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-3 py-3">
                <Avatar name={u.name} seed={u.id} />
                <div className="min-w-0">
                  <div className="attention-name">
                    <b className="truncate font-semibold">{u.name}</b>
                    <StatePill state={u.state} />
                  </div>
                  <div className="text-xs text-[var(--ink-500)]">
                    {u.state === "limited" ? t("dashboard.used", { bytes: bytes(u.used_up + u.used_down) }) : u.expires_at ? t("dashboard.until", { date: dateShort(u.expires_at), left: exp.text }) : ""}
                  </div>
                </div>
                {u.state === "limited" ? (
                  <Link to="/users" search={{ state: "all", q: "", user: u.id }} className="btn btn-glass btn-sm">
                    {t("common.open")}
                  </Link>
                ) : (
                  <Button
                    size="sm"
                    loading={extend.isPending && extend.variables?.id === u.id}
                    onClick={() =>
                      extend.mutate(
                        { id: u.id, ...onePeriod(u) },
                        { onSuccess: (r) => toast.ok(t("dashboard.extended", { name: u.name, date: dateShort(r.expires_at!) })), onError: () => toast.error(t("dashboard.extendFailed")) },
                      )
                    }
                  >
                    {u.billing_day != null ? t("dashboard.plusMonth") : t("dashboard.plus30")}
                  </Button>
                )}
              </div>
            );
          })}
        </div>
      )}
    </section>
  );
}

function TopCard() {
  const o = useOverview();
  const top = o.data?.top_month ?? [];
  const max = top[0]?.bytes || 1;
  return (
    <section className="card glass reveal flex flex-col" style={{ "--i": 7 } as React.CSSProperties} aria-labelledby="top-title">
      <div className="card-head">
        <div>
          <h2 className="card-title" id="top-title">
            {t("dashboard.top")}
          </h2>
          <div className="card-sub">{t("dashboard.topSub")}</div>
        </div>
      </div>
      {o.data === undefined && o.isError ? (
        <CardError error={o.error} onRetry={() => void o.refetch()} />
      ) : o.isPending ? (
        <Skeleton style={{ height: 120 }} />
      ) : top.length === 0 ? (
        <p className="flex flex-1 items-center justify-center py-6 text-center text-[13px] text-[var(--ink-500)]">{t("dashboard.topEmpty")}</p>
      ) : (
        top.map((u, i) => (
          <Link key={u.id} to="/users" search={{ state: "all", q: "", user: u.id }} className="grid grid-cols-[24px_minmax(0,1fr)_auto] items-center gap-3 rounded-xl py-2 hover:bg-[var(--hover)]">
            <span className="font-display text-xs text-[var(--ink-400)]">{i + 1}</span>
            <div className="min-w-0">
              <div className="mb-1.5 truncate text-[13px] font-medium">{u.name}</div>
              <Bar pct={(u.bytes / max) * 100} className="[&>i]:!bg-[var(--mikan-400)]" />
            </div>
            <span className="num min-w-[72px] text-right text-[13px] font-medium">{bytes(u.bytes)}</span>
          </Link>
        ))
      )}
    </section>
  );
}
