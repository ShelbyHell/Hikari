import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CopyPlus } from "lucide-react";
import { useState } from "react";
import { api, errorText, unwrap, type Inbound } from "../../../api/client";
import { qk } from "../../../api/hooks";
import { Drawer, DrawerFooter } from "../../../components/overlay";
import { SwitchRow } from "../../../components/switch";
import { useToast } from "../../../components/toast";
import { Button, Field } from "../../../components/ui";
import { t } from "../../../i18n";
import { fieldErrors } from "../../../lib/fields";
import { nodeLabel } from "../../../lib/node-label";

type Destination = { id: number; name: string; local: boolean };

export function CloneInbound({ source, nodes, onCreated }: { source: Inbound; nodes: Destination[]; onCreated: (id: number) => void }) {
  const qc = useQueryClient();
  const toast = useToast();
  const [nodeId, setNodeId] = useState<number | null>(null);
  const [port, setPort] = useState("");
  const [enabled, setEnabled] = useState(false);
  const targets = nodes.filter((n) => n.id !== source.node_id);
  const target = targets.find((n) => n.id === nodeId);
  const clone = useMutation({
    mutationFn: (node_id: number) =>
      unwrap(api.POST("/api/v1/inbounds/{id}/clone", { params: { path: { id: source.id } }, body: { node_id, port: port.trim() || undefined, enabled } })),
    onSuccess: (row) => {
      void qc.invalidateQueries({ queryKey: qk.inbounds });
      toast.ok(t(row.enabled ? "inbounds.cloned" : "inbounds.clonedOff", { name: row.name, port: row.port }));
      setNodeId(null);
      onCreated(row.node_id);
    },
  });
  const errors = fieldErrors(clone.error);
  const close = () => {
    if (!clone.isPending) setNodeId(null);
  };
  const open = () => {
    clone.reset();
    setPort("");
    setNodeId(targets[0]?.id ?? null);
    setEnabled(source.enabled && !source.listen && !source.sni443 && !source.client.server && !source.client.port && !source.client.sni && !source.pool_id && source.outbound === "direct");
  };
  return (
    <>
      <Button size="sm" className="protocol-clone" onClick={open} aria-label={t("inbounds.cloneTitle", { name: source.sub_name })} title={t("inbounds.clone")}>
        <CopyPlus size={16} aria-hidden /> <span>{t("inbounds.clone")}</span>
      </Button>
      <Drawer
        open={nodeId !== null}
        onOpenChange={(v) => !v && close()}
        title={t("inbounds.clone")}
        meta={<span className="break-words">{source.sub_name} · {source.port}/{source.network}</span>}
        footer={
          <DrawerFooter form="clone-inbound" onCancel={close} loading={clone.isPending} disabled={!target}>
            {t("inbounds.clone")}
          </DrawerFooter>
        }
      >
        <form id="clone-inbound" className="pt-5" onSubmit={(e) => {
          e.preventDefault();
          if (target && !clone.isPending) clone.mutate(target.id);
        }}>
          <p className="mb-4 text-[13px] text-[var(--ink-600)]">{t("inbounds.cloneKeys")}</p>
          <Field label={t("inbounds.cloneNode")} htmlFor="clone-node" error={errors.node_id}>
            <select id="clone-node" className="input" value={nodeId ?? ""} disabled={clone.isPending} onChange={(e) => { setNodeId(Number(e.target.value)); clone.reset(); }}>
              {!target ? <option value="" disabled>{t("inbounds.cloneNode")}</option> : null}
              {targets.map((n) => <option key={n.id} value={n.id}>{nodeLabel(n)}</option>)}
            </select>
          </Field>
          <Field label={t("inbounds.portLabel")} htmlFor="clone-port" error={errors.port} hint={t(source.port.includes("-") ? "inbounds.cloneRange" : "inbounds.clonePort", { port: source.port, network: source.network })}>
            <input id="clone-port" className="input max-w-[200px]" disabled={clone.isPending} placeholder={source.port} value={port} onChange={(e) => { setPort(e.target.value); clone.reset(); }} aria-invalid={!!errors.port} />
          </Field>
          <p className="mb-4 text-[13px] text-[var(--ink-500)]">{t("inbounds.cloneReset")}</p>
          <SwitchRow label={t("inbounds.cloneEnable")} checked={enabled} onChange={setEnabled} disabled={clone.isPending} />
          {clone.error && !errors.node_id && !errors.port ? <p role="alert" className="mt-3 text-sm text-[var(--berry-600)]">{errorText(clone.error)}</p> : null}
        </form>
      </Drawer>
    </>
  );
}
