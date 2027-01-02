import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowDown, ArrowUp, ArrowUpDown, GripVertical, RotateCcw } from "lucide-react";
import { useState } from "react";
import { api, ApiError, errorText, unwrap, type Inbound } from "../../../api/client";
import { qk, useNodes } from "../../../api/hooks";
import { Drawer } from "../../../components/overlay";
import { QueryBoundary } from "../../../components/query";
import { useToast } from "../../../components/toast";
import { Button, Pill, Skeleton } from "../../../components/ui";
import { t } from "../../../i18n";
import { nodeLabel } from "../../../lib/node-label";

export function InboundOrderButton({ inbounds }: { inbounds: Inbound[] }) {
  const qc = useQueryClient();
  const toast = useToast();
  const nodes = useNodes();
  const [open, setOpen] = useState(false);
  // null leaves the saved order intact, [] previews a reset to the current node order.
  const [draft, setDraft] = useState<number[] | null>(null);
  const [dragging, setDragging] = useState<number | null>(null);
  const order = useQuery({
    queryKey: [...qk.inbounds, "order"],
    queryFn: ({ signal }) => unwrap(api.GET("/api/v1/inbounds/order", { signal })),
    enabled: open,
    refetchOnWindowFocus: false,
  });
  const refresh = () => {
    setDraft(null);
    void qc.invalidateQueries({ queryKey: qk.inbounds });
  };
  const save = useMutation({
    mutationFn: async (ids: number[]) => {
      if (ids.length) await unwrap(api.PUT("/api/v1/inbounds/order", { body: { ids } }));
      else await unwrap(api.DELETE("/api/v1/inbounds/order"));
    },
    onSuccess: () => {
      setOpen(false);
      refresh();
      void qc.invalidateQueries({ queryKey: ["user-subscription-check"] });
      toast.ok(t("inbounds.order.saved"));
    },
    onError: (e) => {
      if (e instanceof ApiError && e.status === 422) refresh();
    },
  });
  const byId = new Map(inbounds.map((i) => [i.id, i]));
  const nodeNames = new Map(nodes.data?.map((n) => [n.id, nodeLabel(n)]));
  const ids = (draft === null ? order.data?.ids : draft.length ? draft : order.data?.default_ids) ?? [];
  const custom = draft === null ? order.data?.custom : draft.length > 0;
  const stale = ids.length !== byId.size || ids.some((id) => !byId.has(id));
  const move = (id: number, to: number) => {
    const from = ids.indexOf(id);
    if (save.isPending || from < 0 || from === to || to < 0 || to >= ids.length) return;
    save.reset();
    const next = [...ids];
    next.splice(from, 1);
    next.splice(to, 0, id);
    setDraft(next);
  };
  return (
    <>
      <Button aria-label={t("inbounds.order.title")} disabled={!inbounds.length} onClick={() => { save.reset(); setDraft(null); setOpen(true); }}>
        <ArrowUpDown size={18} aria-hidden />
        <span className="max-[760px]:hidden">{t("inbounds.order.title")}</span>
      </Button>
      <Drawer
        open={open}
        onOpenChange={(v) => !save.isPending && setOpen(v)}
        title={t("inbounds.order.heading")}
        footer={
          <>
            <Button variant="ghost" disabled={save.isPending} onClick={() => setOpen(false)}>{t("common.cancel")}</Button>
            <Button variant="primary" loading={save.isPending} disabled={!draft || stale || order.isFetching} onClick={() => draft && save.mutate(draft)}>{t("common.save")}</Button>
          </>
        }
      >
        {save.error && <p role="alert" className="banner bad mb-3">{errorText(save.error)}</p>}
        <QueryBoundary query={order} pending={<Skeleton style={{ height: 180 }} />}>
          {(data) => stale ? (
            <div className="banner warn" role="alert">
              <span className="min-w-0 flex-1">{t("errors.api.inbound_order_mismatch")}</span>
              <Button size="sm" loading={order.isFetching} onClick={refresh}>{t("common.retry")}</Button>
            </div>
          ) : (
            <>
              <p className="text-sm text-[var(--ink-700)]">{t("inbounds.order.hint")}</p>
              <div className="my-4 flex flex-wrap items-center gap-2 text-[13px] text-[var(--ink-500)]">
                <span>{custom ? t("inbounds.order.custom") : t("inbounds.order.default")}</span>
                {custom ? (
                  <Button size="sm" onClick={() => { save.reset(); setDraft(data.custom ? [] : null); }} disabled={save.isPending}>
                    <RotateCcw size={15} aria-hidden /> {t("inbounds.order.reset")}
                  </Button>
                ) : null}
              </div>
              <ol className="fleet-list protocol-order">
                {ids.map((id, idx) => {
                  const i = byId.get(id)!;
                  const node = nodeNames.get(i.node_id) ?? "#" + i.node_id;
                  const name = i.sub_name + " · " + node + " · " + i.port;
                  return (
                    <li
                      key={id}
                      draggable={!save.isPending}
                      onDragStart={(e) => {
                        e.dataTransfer.effectAllowed = "move";
                        e.dataTransfer.setData("text/plain", String(id));
                        setDragging(id);
                      }}
                      onDragOver={(e) => { if (dragging !== null) e.preventDefault(); }}
                      onDrop={(e) => {
                        e.preventDefault();
                        if (dragging !== null) move(dragging, idx);
                        setDragging(null);
                      }}
                      onDragEnd={() => setDragging(null)}
                      data-moving={dragging === id}
                      className="flex cursor-grab items-center gap-2 active:cursor-grabbing"
                    >
                      <GripVertical size={16} className="shrink-0 text-[var(--ink-500)]" aria-hidden />
                      <span className="mono text-xs">{idx + 1}</span>
                      <div className="min-w-0 flex-1">
                        <div className="break-words text-sm font-medium" title={name}>{i.sub_name}</div>
                        <div className="break-words text-xs text-[var(--ink-500)]">{node} · {i.type} · <span className="inline-block">{i.port}/{i.network}</span></div>
                        {!i.enabled ? <Pill tone="off">{t("inbounds.off")}</Pill> : null}
                      </div>
                      <button type="button" className="icon-btn" disabled={save.isPending || idx === 0} aria-label={t("nodes.moveUp", { name })} onClick={() => move(id, idx - 1)}>
                        <ArrowUp size={16} aria-hidden />
                      </button>
                      <button type="button" className="icon-btn" disabled={save.isPending || idx === ids.length - 1} aria-label={t("nodes.moveDown", { name })} onClick={() => move(id, idx + 1)}>
                        <ArrowDown size={16} aria-hidden />
                      </button>
                    </li>
                  );
                })}
              </ol>
            </>
          )}
        </QueryBoundary>
      </Drawer>
    </>
  );
}
