import { useMutation, useQueryClient } from "@tanstack/react-query";
import { LoaderCircle, RefreshCw } from "lucide-react";
import { api, errorText, unwrap, type Schemas } from "../../api/client";
import { qk } from "../../api/hooks";
import { AcmeAttempts, AcmeProblem, caName } from "../../components/acme";
import { CertDrawer, certUntil } from "../../components/cert-drawer";
import { useToast } from "../../components/toast";
import { Button } from "../../components/ui";
import { t, tMaybe } from "../../i18n";
import { nodeLabel } from "../../lib/node-label";

type Node = Schemas["NodeInfo"];

export function NodeCertDrawer({ node, onClose }: { node: Node | null; onClose: () => void }) {
  const qc = useQueryClient();
  return (
    <CertDrawer
      open={!!node}
      onClose={onClose}
      title={t("cert.nodeTitle")}
      meta={node ? nodeLabel(node) : undefined}
      lead={t("cert.nodeLead")}
      current={node?.certificate ?? null}
      save={(cert, key) => unwrap(api.PUT("/api/v1/nodes/{id}/certificate", { params: { path: { id: node!.id } }, body: { cert, key } })).then(() => qc.invalidateQueries({ queryKey: qk.nodes }))}
      clear={() => unwrap(api.DELETE("/api/v1/nodes/{id}/certificate", { params: { path: { id: node!.id } } })).then(() => qc.invalidateQueries({ queryKey: qk.nodes }))}
      clearLabel={t("cert.nodeClear")}
      clearText={t("cert.nodeClearText")}
    />
  );
}

/**
 * The certificate of the node's protocols on TLS: its own, the public one the panel got for
 * it, the panel's, or a pinned self-signed one, with why a public one is not there yet and
 * a button to get it now.
 */
export function NodeCertRow({ n }: { n: Node }) {
  const qc = useQueryClient();
  const toast = useToast();
  const renew = useMutation({
    mutationFn: () => unwrap(api.POST("/api/v1/nodes/{id}/certificate/renew", { params: { path: { id: n.id } } })),
    onSuccess: (v) => {
      if (!v.acme?.error) toast.ok(v.acme?.ordering ? t("certs.stillRunning") : t("certs.got"));
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: qk.nodes }),
    onError: (e) => toast.error(errorText(e)),
  });
  const own = n.certificate;
  const tls = n.tls;
  if (!tls && !own) return null;
  const order = tls?.acme;
  const until = certUntil(tls?.not_after ?? undefined);
  let text: string;
  if (own?.error) text = tMaybe(`errors.acme.${own.error}`) ?? own.error;
  else if (tls?.kind === "custom" || (!tls && own)) text = t("nodes.certOwn", { until: certUntil(own?.not_after ?? tls?.not_after ?? undefined) });
  else if (tls?.kind === "acme") text = t("certs.kindAcme", { ca: caName(tls.ca), until });
  else if (tls?.kind === "panel") text = t("certs.kindPanel", { until });
  else text = t("certs.kindSelf");
  const ordering = renew.isPending || !!order?.ordering;
  // A button where the panel orders for the node: none on the panel's own node or with an own one.
  const canOrder = !!order && tls?.kind !== "custom";
  const needed = tls?.kind !== "acme" || !!order?.error;
  return (
    <div className="col-span-2">
      <dt className="text-xs text-[var(--ink-500)]">{t("nodes.cert")}</dt>
      <dd>
        <span className={own?.error ? "text-[var(--berry-600)]" : undefined}>{text}</span>
        {tls?.kind === "acme" && tls.pinned ? <span className="text-xs text-[var(--ink-500)]"> · {t("certs.applying")}</span> : null}
        {ordering ? (
          <span className="mt-1 flex items-center gap-1.5 text-xs text-[var(--ink-500)]" role="status">
            <LoaderCircle size={14} className="spin" aria-hidden /> {t("certs.nodeOrdering")}
          </span>
        ) : order?.error ? (
          <AcmeProblem code={order.error} detail={order.error_detail} holder={order.holder} retryAt={order.retry_at} host={order.identifier} node className="mt-1" />
        ) : null}
        <AcmeAttempts attempts={order?.attempts} className="mt-1" />
        {tls?.pinned && tls.kind !== "acme" ? <p className="mt-1 text-xs text-[var(--ink-500)]">{t("certs.pinnedNoteNode")}</p> : null}
        {canOrder && needed && !(order?.error === "node_outdated" && n.behind) ? (
          <div className="mt-2">
            <Button size="sm" loading={renew.isPending} disabled={ordering} onClick={() => renew.mutate()}>
              <RefreshCw size={16} aria-hidden /> {order?.error ? t("certs.retry") : t("certs.getNow")}
            </Button>
          </div>
        ) : null}
      </dd>
    </div>
  );
}
