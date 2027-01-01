import { useQuery } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { useState } from "react";
import { api, unwrap, type Schemas } from "../../api/client";
import { useNodes } from "../../api/hooks";
import type { Range } from "../../components/chart";
import { QueryBoundary } from "../../components/query";
import { PageHeader, Segmented, Skeleton } from "../../components/ui";
import { t } from "../../i18n";
import { ago, bytes, dateShort, num, time } from "../../lib/format";
import { nodeLabel } from "../../lib/node-label";
import { NodeProtocolStats } from "./node-protocol-stats";
import { NodeStatus } from "./node-status";

type Point = Schemas["NodeHistoryPoint"];
type Node = Schemas["NodeInfo"];

const percent = (n?: number) => n == null ? "—" : `${n.toFixed(1)}%`;
const colors = { cpu: "var(--mikan-500)", ram: "var(--lagoon-500)" };

export function MonitoringPage() {
  const nodes = useNodes();
  const search = useSearch({ from: "/_app/monitoring" });
  const navigate = useNavigate();
  const [range, setRange] = useState<Range>("24h");
  return (
    <>
      <PageHeader title={t("nav.monitoring")} />
      <QueryBoundary query={nodes} pending={<Skeleton style={{ height: 100 }} />}>
        {(list) => {
          const node = list.find((n) => n.id === search.node) ?? list[0];
          if (!node) return <p className="card glass">{t("monitoring.none")}</p>;
          return (
            <div className="grid min-w-0 gap-5">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex min-w-0 items-center gap-3">
                  <select
                    className="input min-w-0 max-w-[340px]"
                    value={node.id}
                    aria-label={t("monitoring.node")}
                    onChange={(e) => void navigate({ to: "/monitoring", search: { node: Number(e.target.value) } })}
                  >
                    {list.map((n) => <option key={n.id} value={n.id}>{nodeLabel(n)}</option>)}
                  </select>
                  <NodeStatus n={node} />
                </div>
                <Segmented label={t("dashboard.period")} value={range} onChange={setRange} options={[
                  { value: "24h", label: t("dashboard.range24h") },
                  { value: "7d", label: t("dashboard.range7d") },
                  { value: "30d", label: t("dashboard.range30d") },
                ]} />
              </div>
              <NodeHistory key={node.id + range} node={node} range={range} />
              <RelayLatencies source={node} nodes={list} />
              <NodeProtocolStats nodeId={node.id} />
            </div>
          );
        }}
      </QueryBoundary>
    </>
  );
}

function NodeHistory({ node, range }: { node: Node; range: Range }) {
  const history = useQuery({
    queryKey: ["node-history", node.id, range],
    queryFn: ({ signal }) => unwrap(api.GET("/api/v1/nodes/{id}/history", { params: { path: { id: node.id }, query: { range } }, signal })),
    refetchInterval: 30_000,
  });
  const live = node.enabled && node.status === "ok" && node.mem_total > 0;
  return (
    <QueryBoundary query={history} pending={<Skeleton style={{ height: 320 }} />}>
      {(data) => (
        <>
          <Availability data={data} range={range} />
          <section className="card glass min-w-0">
            <div className="card-head flex-wrap gap-3">
              <div>
                <h2 className="card-title">{t("monitoring.title")}</h2>
                <div className="card-sub">{t("monitoring.interval")} · {t(`monitoring.step${range}`)}</div>
              </div>
              {live && (
                <div className="num flex flex-wrap gap-x-4 gap-y-1 text-[13px]">
                  <span className="text-[var(--ink-500)]">{t("monitoring.current")}{node.checked_at && ` · ${dateShort(node.checked_at)} ${time(node.checked_at)}`}</span>
                  <span>CPU <b>{percent(node.cpu_percent)}</b></span>
                  <span>RAM <b>{bytes(node.mem_used)}</b> / {bytes(node.mem_total)}</span>
                </div>
              )}
            </div>
            {data.points.some((p) => p.measurements > 0) ? (
              <LoadGraph points={data.points} range={range} />
            ) : <p className="py-10 text-center text-sm">{t("monitoring.empty")}</p>}
            <p className="mt-4 text-xs text-[var(--ink-500)]">{t("monitoring.note")}</p>
          </section>
        </>
      )}
    </QueryBoundary>
  );
}

// Each line covers only adjacent measured intervals. A single isolated
// observation has a short horizontal stroke, including on the very first day.
function line(points: Point[], key: keyof typeof colors) {
  const width = 1000 / points.length;
  let d = "";
  points.forEach((p, i) => {
    const value = p[key];
    if (value == null) return;
    const y = 100 - value;
    const x = (i + 0.5) * width;
    d += points[i - 1]?.[key] == null ? `M${x - width / 2},${y}H${x}` : `L${x},${y}`;
    if (points[i + 1]?.[key] == null) d += `H${x + width / 2}`;
  });
  return d;
}

function LoadGraph({ points, range }: { points: Point[]; range: Range }) {
  const [selected, select] = useState<number>();
  const count = points.length;
  const index = selected ?? count - 1;
  const point = points[index]!;
  const stamp = `${dateShort(point.t)} · ${time(point.t)}`;
  return (
    <>
      <div className="num flex flex-wrap items-center gap-x-5 gap-y-2 text-[13px]">
        <span>{stamp}</span>
        {(["cpu", "ram"] as const).map((key) => (
          <span key={key} className="inline-flex items-center gap-2">
            <i className="size-2 rounded-full" style={{ background: colors[key] }} />
            {key.toUpperCase()} <b>{percent(point[key])}</b>
          </span>
        ))}
        <span className="text-[var(--ink-500)]">{point.measurements ? t("monitoring.samples", { n: point.measurements }) : t("monitoring.missing")}</span>
      </div>
      <div className="relative mt-6 mb-3 ml-10 h-44 focus-within:outline-2 text-xs text-[var(--ink-500)]">
        {[0, 25, 50, 75, 100].map((value) => (
          <div key={value} className="absolute w-full border-t border-current/15" style={{ bottom: value + "%" }}>
            <span className="num absolute right-full mr-2 -translate-y-1/2">{value}%</span>
          </div>
        ))}
        <svg aria-hidden viewBox="0 0 1000 100" preserveAspectRatio="none" className="absolute size-full overflow-visible">
          {(["cpu", "ram"] as const).map((key) => (
            <path key={key} d={line(points, key)} fill="none" stroke={colors[key]} strokeWidth={2.5} strokeLinecap="round" vectorEffect="non-scaling-stroke" />
          ))}
        </svg>
        <div className="absolute h-full border-l border-dashed border-current" style={{ left: (index + 0.5) / count * 100 + "%" }} />
        <IntervalPicker index={index} count={count} select={select} label={t("monitoring.interval")} detail={`${stamp}, CPU ${percent(point.cpu)}, RAM ${percent(point.ram)}`} />
      </div>
      <div className="ml-10"><TimeAxis points={points} range={range} /></div>
    </>
  );
}

function TimeAxis({ points, range }: { points: Point[]; range: Range }) {
  const count = points.length;
  return (
    <div className="num flex justify-between text-xs text-[var(--ink-500)]">
      {[0, 1, 2, 3].map((tick) => {
        const p = points[Math.round(tick * (count - 1) / 3)]!;
        return <span key={tick}>{range === "24h" ? time(p.t) : dateShort(p.t)}</span>;
      })}
    </div>
  );
}

const states = { all: "var(--leaf-500)", partial: "var(--honey-500)", down: "var(--berry-600)", missing: "var(--ink-200)" };

function Availability({ data, range }: { data: Schemas["NodeHistoryOutputBody"]; range: Range }) {
  const [selected, select] = useState<number>();
  const { points, uptime, successes, checks, missing } = data;
  const index = selected ?? points.length - 1;
  const current = points[index]!;
  const summary = (ok: number, total: number) => total
    ? t("monitoring.checks", { ok: num(ok), total: num(total) })
    : t("monitoring.missing");
  const detail = `${dateShort(current.t)} · ${time(current.t)} · ${summary(current.successes, current.checks)}`;
  return (
    <section className="card glass min-w-0">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="card-title">{t("monitoring.availability")}</h2>
        <span className="num text-[13px]">Uptime <b className="ml-2 text-xl">{uptime == null ? "—" : uptime.toFixed(3) + "%"}</b></span>
      </div>
      <div className="num mt-1 flex flex-wrap gap-x-5 text-[13px] text-[var(--ink-600)]">
        <span>{summary(successes, checks)}</span><span>{t("monitoring.missed", { n: num(missing) })}</span>
      </div>
      <div className="relative mt-4 mb-2 flex h-9 gap-px rounded focus-within:outline-2">
        {points.map((p, i) => {
          const state = !p.checks ? "missing" : !p.successes ? "down" : p.successes === p.checks ? "all" : "partial";
          return <i key={i} className="flex-1 rounded-sm" style={{ background: states[state], outline: selected === i ? "2px solid var(--ink-900)" : undefined }} />;
        })}
        <IntervalPicker index={index} count={points.length} select={select} label={t("monitoring.availability")} detail={detail} />
      </div>
      <TimeAxis points={points} range={range} />
      <div className="mt-3 flex flex-wrap justify-between gap-2 text-xs text-[var(--ink-600)]">
        <div className="flex flex-wrap gap-x-4 gap-y-1">
          {(["all", "partial", "down", "missing"] as const).map((key) => (
            <span key={key} className="inline-flex items-center gap-1.5">
              <i className="size-2 rounded-full" style={{ background: states[key] }} />{t(`monitoring.${key}`)}
            </span>
          ))}
        </div>
        <span className="num">{detail}</span>
      </div>
      <p className="mt-3 text-xs text-[var(--ink-500)]">{t("monitoring.uptimeNote")}</p>
    </section>
  );
}

function IntervalPicker({ index, count, select, label, detail }: {
  index: number;
  count: number;
  select: (i?: number) => void;
  label: string;
  detail: string;
}) {
  return (
    <input
      type="range" min={0} max={count - 1} value={index}
      aria-label={label} aria-valuetext={detail}
      className="absolute inset-0 size-full cursor-crosshair opacity-0"
      onChange={(e) => select(Number(e.target.value))}
      onPointerMove={(e) => {
        if (e.pointerType !== "mouse") return;
        const r = e.currentTarget.getBoundingClientRect();
        select(Math.max(0, Math.min(count - 1, Math.floor((e.clientX - r.left) * count / r.width))));
      }}
      onPointerLeave={(e) => { if (e.pointerType === "mouse" && document.activeElement !== e.currentTarget) select(undefined); }}
    />
  );
}

function RelayLatencies({ source, nodes }: { source: Node; nodes: Node[] }) {
  const latencies = useQuery({
    queryKey: ["node-relay-latencies", source.id],
    queryFn: ({ signal }) => unwrap(api.GET("/api/v1/nodes/{id}/relay-latencies", { params: { path: { id: source.id } }, signal })),
    refetchInterval: 30_000,
  });
  const labels = new Map(nodes.map((n) => [n.id, nodeLabel(n)]));
  return (
    <section className="card glass min-w-0">
      <h2 className="card-title">{t("monitoring.latency")}</h2>
      <p className="card-sub mb-3">{t("monitoring.latencyNote")}</p>
      <QueryBoundary query={latencies} pending={<Skeleton style={{ height: 48 }} />}>
        {({ state, items }) => {
          if (state !== "ok") return <p className="text-sm">{t(`monitoring.latencySource.${state}`)}</p>;
          if (!items.length) return <p className="text-sm">{t("monitoring.latencyEmpty")}</p>;
          return (
            <ul className="grid gap-3 text-sm">
              {items.map((r) => (
                <li key={r.node_id} className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                  <span className="min-w-0 break-words">{nodeLabel(source)} → {labels.get(r.node_id) ?? `#${r.node_id}`}</span>
                  <span className="num flex flex-wrap items-center gap-x-3">
                    {r.checked_at && <span className="text-xs text-[var(--ink-500)]">{ago(r.checked_at)}</span>}
                    <b>{r.milliseconds != null ? t("monitoring.ms", { n: r.milliseconds.toFixed(2) })
                      : r.state === "failed" ? t("monitoring.failed") : t("monitoring.missing")}</b>
                  </span>
                </li>
              ))}
            </ul>
          );
        }}
      </QueryBoundary>
    </section>
  );
}
