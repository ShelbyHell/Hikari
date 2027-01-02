import { useQuery } from "@tanstack/react-query";
import { RefreshCw } from "lucide-react";
import { useId } from "react";
import { api, unwrap, type Schemas } from "../../api/client";
import { QueryBoundary } from "../../components/query";
import { SymbolIcon } from "../../components/symbol";
import { Button, Pill, Skeleton } from "../../components/ui";
import { getLocale, t } from "../../i18n";
import { time } from "../../lib/format";

const names: Record<string, string> = {
  vless: "VLESS", vmess: "VMess", trojan: "Trojan", hysteria2: "Hysteria2", tuic: "TUIC",
  anytls: "AnyTLS", trusttunnel: "TrustTunnel", naive: "NaiveProxy", shadowquic: "ShadowQUIC",
  mieru: "Mieru", shadowsocks: "Shadowsocks", snell: "Snell", sudoku: "Sudoku", "sudoku-v2": "Sudoku v2",
};

export function NodeProtocolStats({ nodeId }: { nodeId: number }) {
  const title = useId();
  const query = useQuery({
    queryKey: ["node-protocol-stats", nodeId],
    queryFn: ({ signal }) => unwrap(api.GET("/api/v1/nodes/{id}/protocol-stats", { params: { path: { id: nodeId } }, signal })),
    refetchInterval: 30_000,
    enabled: nodeId > 0,
  });
  return (
    <section className="card watch-protocols @container" aria-labelledby={title}>
      <div className="card-head flex-wrap gap-2">
        <h2 id={title} className="card-title"><span className="fleet-mark"><SymbolIcon name="settings_ethernet" /></span><span>{t("nodeProtocols.title")}</span></h2>
        <div className="flex items-center gap-2">
          {query.data?.at && <time className="num text-xs text-[var(--ink-500)]" dateTime={query.data.at}>{time(query.data.at)}</time>}
          <Button size="sm" disabled={nodeId <= 0} loading={query.isFetching} onClick={() => void query.refetch()}>
            <RefreshCw size={14} aria-hidden /> {t("nodeProtocols.refresh")}
          </Button>
        </div>
      </div>
      <QueryBoundary query={query} pending={<Skeleton style={{ height: 144 }} />}>
        {(data) => <ProtocolList data={data} />}
      </QueryBoundary>
    </section>
  );
}

function ProtocolList({ data }: { data: Schemas["NodeProtocolStatsOutputBody"] }) {
  if (data.status === "node_too_old" || data.status === "node_unavailable") {
    return <p role="status" className="banner warn">{t(data.status === "node_too_old" ? "nodeProtocols.old" : "nodeProtocols.offline")}</p>;
  }
  if (!data.items.length) return <p className="card-sub">{t("nodeProtocols.empty")}</p>;
  const shared = data.items.some((p) => p.shared);
  return (
    <>
      <p className="text-[13px] text-[var(--ink-600)]">
        {t(data.status === "recent_only" ? "nodeProtocols.legacy" : "nodeProtocols.hint", { minutes: data.window_seconds / 60 })}
      </p>
      <ul className="fleet-list my-3">
        <Counts name={t("nodeProtocols.total")} counts={data.total} total />
        {data.items.map((p) => <Counts key={p.protocol} name={names[p.protocol] ?? p.protocol} counts={p} shared={p.shared} />)}
      </ul>
      <div className="space-y-1 text-xs text-[var(--ink-500)]">
        {data.total.users !== undefined && <p>{t("nodeProtocols.unique")}</p>}
        {shared && <p>{t("nodeProtocols.shared")}</p>}
        {data.unmapped && <p role="status">{t("nodeProtocols.unmapped")}</p>}
      </div>
    </>
  );
}

function Counts({ name, counts, shared, total }: { name: string; counts: Schemas["ProtocolCounts"]; shared?: boolean; total?: boolean }) {
  return (
    <li className="grid items-center gap-2 @min-[30rem]:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
      <div className="flex flex-wrap items-center gap-2 font-medium">
        {name}
        {shared && <Pill tone="warn">{t("inbounds.sharedKey")}</Pill>}
      </div>
      <dl className="grid grid-cols-3 gap-2">
        {(["users", "devices", "tcp"] as const).map((metric) => (
          <div key={metric} className="min-w-0 break-words @min-[30rem]:text-right">
            <dt className={total ? "text-xs text-[var(--ink-500)]" : "text-xs text-[var(--ink-500)] @min-[30rem]:sr-only"}>{t(`nodeProtocols.${metric}`)}</dt>
            <dd className={total ? "num text-lg font-semibold text-[var(--mikan-700)]" : "num font-medium"}>
              {counts[metric]?.toLocaleString(getLocale()) ?? "—"}
            </dd>
          </div>
        ))}
      </dl>
    </li>
  );
}
