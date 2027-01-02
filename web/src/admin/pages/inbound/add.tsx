import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState, type FormEvent } from "react";
import { api, errorText, unwrap, type Preset, type Schemas } from "../../../api/client";
import { onFormError } from "../../../lib/fields";
import { qk, usePresets } from "../../../api/hooks";
import { Drawer, DrawerFooter } from "../../../components/overlay";
import { SymbolIcon } from "../../../components/symbol";
import { useToast } from "../../../components/toast";
import { Button, Field, Pill } from "../../../components/ui";
import { t } from "../../../i18n";
import { Editor, LimitBadges, LimitNotes, ValidateResult, preloadEditor, presetSummary, presetTitle, useValidate } from "./shared";
import { initialTuning, tuningNetwork, TuningFields, type Tuning } from "./tuning";

function presetCompatibility(p?: Preset, snell?: { version: number; userkey?: string }) {
  if (!snell) return p;
  const userkey = snell.version === 6 && !!snell.userkey;
  return p?.snell_variants?.find((v) => v.version === snell.version && v.userkey === userkey) ?? p;
}

export function AddDrawer({ open, onOpenChange, nodeId, nodeName }: { open: boolean; onOpenChange: (v: boolean) => void; nodeId: number; nodeName?: string }) {
  const presets = usePresets(nodeId, open);
  const qc = useQueryClient();
  const toast = useToast();
  const validate = useValidate();
  const [preset, setPreset] = useState<string>("vless_reality_xhttp");
  const [tuning, setTuning] = useState<Tuning>();
  const options = tuning ?? initialTuning(preset);
  const [port, setPort] = useState("");
  const [config, setConfig] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  useEffect(() => {
    if (open) {
      setPort("");
      setTuning(undefined);
      setErrors({});
      setConfig(t("inbounds.customSkeleton"));
      validate.reset();
    }
    // A validation belongs to the template and node that were checked.
  }, [open, nodeId]);
  const editConfig = (v: string) => {
    setConfig(v);
    setErrors(({ config: _, node_id: _node, ...rest }) => rest);
    validate.reset();
  };
  const create = useMutation({
    mutationFn: (body: Schemas["CreateInboundInputBody"]) => unwrap(api.POST("/api/v1/inbounds", { body })),
    onSuccess: (r) => {
      void qc.invalidateQueries({ queryKey: qk.inbounds });
      toast.ok(t("inbounds.addedOn", { name: r.sub_name, port: r.port }));
      onOpenChange(false);
    },
    onError: (e) => {
      validate.reset();
      onFormError(e, toast, setErrors);
    },
  });
  const custom = preset === "custom";
  useEffect(() => {
    if (custom && open) preloadEditor();
  }, [custom, open]);
  const chosen = presets.data?.find((p) => p.id === preset);
  const current = presetCompatibility(chosen, options?.snell);
  const blocked = current?.node_core_status === "too_old";
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (!current || blocked) return;
    if (custom && !port.trim()) {
      setErrors({ port: t("inbounds.portRequired") });
      return;
    }
    create.mutate({ preset: preset as Schemas["CreateInboundInputBody"]["preset"], node_id: nodeId, port: port.trim() || undefined, config: custom ? config : undefined, tuning });
  };
  return (
    <Drawer
      open={open}
      onOpenChange={onOpenChange}
      title={t("inbounds.newTitle")}
      meta={nodeName ? t("inbounds.newOn", { name: nodeName }) : custom ? t("inbounds.customMeta") : t("inbounds.newMeta")}
      footer={
        <DrawerFooter form="add-inbound" onCancel={() => onOpenChange(false)} loading={create.isPending} disabled={!current || blocked}>
          {t("common.add")}
        </DrawerFooter>
      }
    >
      <form id="add-inbound" onSubmit={submit} className="pt-5" noValidate>
        {presets.isError ? <div className="banner bad mb-3" role="alert">{errorText(presets.error)}</div> : null}
        {current?.node_mihomo && <p className="mb-3 text-xs text-[var(--ink-600)]">{t("inbounds.nodeCoreCurrent", { version: current.node_mihomo })}</p>}
        {current && !current.node_mihomo && !(custom && validate.isSuccess) ? (
          <div className="banner warn mb-3" role="status">
            {t(current.node_core_status === "offline" ? "inbounds.nodeCoreOffline" : "inbounds.nodeCoreUnknown")}
          </div>
        ) : null}
        <Field label={t("inbounds.protocol")}>
          <div className="protocol-options" role="radiogroup" aria-label={t("inbounds.protocol")}>
            {(presets.data ?? []).map((p) => {
              const core = preset === p.id ? current : p;
              return (
                <button key={p.id} type="button" role="radio" aria-checked={preset === p.id} className="opt" onClick={() => {
                  if (preset === p.id) return;
                  setPreset(p.id);
                  setTuning(undefined);
                  setErrors({});
                  validate.reset();
                }}>
                  <span className="protocol-option-title">
                    <span>{presetTitle(p)}</span>
                    {preset === p.id && <SymbolIcon name="check" size={20} />}
                  </span>
                  <span className="text-xs text-[var(--ink-500)]">{presetSummary(p)}</span>
                  <LimitBadges clashOnly={p.apps === "mihomo"} shared={!!p.shared} />
                  {core?.node_core_status === "too_old" && core.minimum_node_mihomo ? (
                    <Pill tone="warn">{t("inbounds.nodeCoreRequired", { version: core.minimum_node_mihomo })}</Pill>
                  ) : null}
                </button>
              );
            })}
          </div>
        </Field>
        <Field
          label={t("inbounds.portLabel")}
          htmlFor="in-port"
          hint={custom ? t("inbounds.portHintCustom") : t("inbounds.portHint", { port: chosen?.default_port ?? "—", network: tuningNetwork(options) ?? chosen?.network ?? "" })}
          error={errors.port}
        >
          <input id="in-port" className="input max-w-[200px]" inputMode="numeric" placeholder={chosen?.default_port} value={port} onChange={(e) => setPort(e.target.value)} aria-invalid={!!errors.port} />
        </Field>
        {!custom && errors.config && <p className="banner bad" role="alert">{errors.config}</p>}
        {options && <TuningFields nodeId={nodeId} value={options} errors={errors} onChange={(v) => {
          if (v.naive) setPreset(v.naive.protocol === "quic" ? "naive_quic" : "naive");
          if (v.snell) setPreset(v.snell.version === 6 ? "snell_v6" : "snell");
          setTuning(v);
          setErrors({});
        }} />}
        {current?.minimum_client_mihomo && <p className="mb-3 text-[13px]">{t("inbounds.clientCoreRequired", { version: current.minimum_client_mihomo })}</p>}
        {blocked ? (
          <div className="banner bad mb-3" role="alert">
            {t("errors.api.node_core_old", { value: `${current.node_mihomo} → ${current.minimum_node_mihomo}+` })}
          </div>
        ) : errors.node_id ? <div className="banner bad mb-3" role="alert">{errors.node_id}</div> : null}
        {chosen && !custom ? <LimitNotes clashOnly={chosen.apps === "mihomo"} shared={!!chosen.shared} domainCert={!!chosen.domain_cert} /> : null}
        {custom ? (
          <Field label={t("inbounds.configLabel")} hint={t("inbounds.configHint")} error={errors.config}>
            <Editor value={config} onChange={editConfig} invalid={!!errors.config} />
            <div className="mt-2 flex flex-wrap items-center gap-3">
              <Button size="sm" loading={validate.isPending} onClick={() => validate.mutate({ config, node_id: nodeId, port: port.trim() || undefined })}>
                {t("inbounds.validate")}
              </Button>
              <ValidateResult v={validate} />
            </div>
          </Field>
        ) : null}
      </form>
    </Drawer>
  );
}
