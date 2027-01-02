import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Trash2 } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, errorText, unwrap, type Schemas } from "../../api/client";
import { Confirm, Drawer } from "../../components/overlay";
import { QueryBoundary } from "../../components/query";
import { SwitchRow } from "../../components/switch";
import { useToast } from "../../components/toast";
import { Button, Field, Segmented, Skeleton } from "../../components/ui";
import { t } from "../../i18n";
import { fieldErrors } from "../../lib/fields";
import { nodeLabel } from "../../lib/node-label";

type Status = Pick<Schemas["GostRelayOutputBody"], "configured" | "supported" | "inbounds">;

export function UpstreamDrawer({ node, onClose }: { node: Schemas["NodeInfo"] | null; onClose: () => void }) {
  return (
    <Drawer open={!!node} onOpenChange={(open) => !open && onClose()} title={t("outbounds.heading")} meta={node && nodeLabel(node)}>
      {node && <Profiles key={node.id} id={node.id} />}
    </Drawer>
  );
}

function Profiles({ id }: { id: number }) {
  const [kind, setKind] = useState<"gost" | "tailscale">("gost");
  return (
    <div className="pt-5">
      <Segmented
        block
        label={t("outbounds.title")}
        value={kind}
        onChange={setKind}
        options={[{ value: "gost", label: "GOST Relay" }, { value: "tailscale", label: "Tailscale" }]}
      />
      <p className="card-sub mb-4">{t("outbounds.hint")}</p>
      <div hidden={kind !== "gost"}><GostProfile id={id} /></div>
      <div hidden={kind !== "tailscale"}><TailscaleProfile id={id} /></div>
    </div>
  );
}

function Usage({ profile }: { profile: Status }) {
  return (
    <>
      {profile.supported !== true && (
        <p role="status" className="banner warn mb-4">{t(profile.supported === false ? "outbounds.unsupported" : "outbounds.unknown")}</p>
      )}
      {profile.inbounds.length > 0 && (
        <p className="mb-4 text-sm break-words">{t("outbounds.used")} · {profile.inbounds.join(", ")}</p>
      )}
    </>
  );
}

function ProfileActions({ profile, saving, remove }: { profile: Status; saving: boolean; remove: () => Promise<unknown> }) {
  const [confirm, setConfirm] = useState(false);
  const toast = useToast();
  const del = useMutation({ mutationFn: remove, onError: (err) => toast.error(errorText(err)), onSuccess: () => setConfirm(false) });
  return (
    <div className="mt-5 flex flex-wrap justify-end gap-2">
      {profile.configured && (
        <Button type="button" variant="danger" className="mr-auto" disabled={saving || !!profile.inbounds.length} onClick={() => setConfirm(true)}>
          <Trash2 size={16} aria-hidden />{t("common.delete")}
        </Button>
      )}
      <Button type="submit" variant="primary" loading={saving} disabled={del.isPending}>{t("common.save")}</Button>
      <Confirm open={confirm} onOpenChange={setConfirm} title={t("outbounds.remove")} text={t("outbounds.confirm")} confirm={t("common.delete")} danger loading={del.isPending} onConfirm={() => del.mutate()} />
    </div>
  );
}

function focusError(form: HTMLFormElement | null) {
  const field = form?.querySelector(".field .err")?.closest(".field");
  field?.querySelector<HTMLElement>("input, textarea")?.focus({ preventScroll: true });
  field?.scrollIntoView({ block: "nearest" });
}

function useProfileForm(error: unknown) {
  const ref = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (error) focusError(ref.current);
  }, [error]);
  return ref;
}

const gostPath = "/api/v1/nodes/{id}/gost-relay";
const gostKey = (id: number) => ["node-gost-relay", id];

function GostProfile({ id }: { id: number }) {
  const query = useQuery({
    queryKey: gostKey(id),
    queryFn: ({ signal }) => unwrap(api.GET(gostPath, { params: { path: { id } }, signal })),
  });
  return (
    <QueryBoundary query={query} pending={<Skeleton style={{ height: 280 }} />}>
      {(profile) => <GostForm id={id} profile={profile} key={String(profile.configured)} />}
    </QueryBoundary>
  );
}

function parseHeaders(value: string) {
  const entries: [string, string][] = [];
  const seen = new Set<string>();
  for (const line of value.split("\n")) {
    if (!line.trim()) continue;
    const i = line.indexOf(":");
    const key = line.slice(0, i).trim();
    if (i <= 0 || !key || seen.has(key.toLowerCase())) return null;
    entries.push([key, line.slice(i + 1).trim()]);
    seen.add(key.toLowerCase());
  }
  return Object.fromEntries(entries);
}

function GostForm({ id, profile }: { id: number; profile: Schemas["GostRelayOutputBody"] }) {
  const qc = useQueryClient();
  const toast = useToast();
  const params = { path: { id } };
  const [v, set] = useState<Schemas["GostOptions"]>(profile.settings ?? {
    server: "", port: 443, ws: true, path: "/ws", tls: true, mux: false, udp: true,
  });
  const [password, setPassword] = useState("");
  const [headers, setHeaders] = useState("");
  const [clearPassword, clearPass] = useState(false);
  const [clearHeaders, clearHead] = useState(false);
  const parsed = parseHeaders(headers);
  const save = useMutation({
    mutationFn: (body: Schemas["PutGostRelayInputBody"]) => unwrap(api.PUT(gostPath, { params, body })),
    onSuccess: (data) => {
      qc.setQueryData(gostKey(id), data);
      setPassword("");
      setHeaders("");
      clearPass(false);
      clearHead(false);
      toast.ok(t("outbounds.saved"));
    },
    onError: (e) => { if (!Object.keys(fieldErrors(e)).length) toast.error(errorText(e)); },
  });
  const errors = fieldErrors(save.error);
  const form = useProfileForm(save.error);
  const change = (patch: Partial<typeof v>) => set((prev) => ({ ...prev, ...patch }));
  const remove = async () => {
    await unwrap(api.DELETE(gostPath, { params }));
    await qc.invalidateQueries({ queryKey: gostKey(id) });
  };
  const submit = () => {
    if (v.ws && !clearHeaders && !parsed) return focusError(form.current);
    save.mutate({
      ...v, server: v.server.trim(), username: v.username?.trim(), sni: v.tls ? v.sni?.trim() : "",
      host: v.ws ? v.host?.trim() : "", path: v.ws ? v.path?.trim() : "", mux: v.ws && v.mux,
      password: clearPassword ? "" : password || undefined,
      headers: !v.ws || clearHeaders ? {} : headers.trim() ? parsed ?? undefined : undefined,
    });
  };
  return (
    <form ref={form} onChange={() => { if (save.isError) save.reset(); }} onSubmit={(e) => { e.preventDefault(); submit(); }}>
      <Usage profile={profile} />
      <div className="grid min-[375px]:grid-cols-[minmax(0,1fr)_6rem] gap-3">
        <Field htmlFor="gost-server" label={t("outbounds.server")} error={errors.server}>
          <input className="input" id="gost-server" placeholder="relay.example.org" value={v.server} required onChange={(e) => change({ server: e.target.value })} />
        </Field>
        <Field htmlFor="gost-port" label={t("outbounds.port")} error={errors.port}>
          <input className="input num" id="gost-port" type="number" min={1} max={65535} value={v.port || ""} required onChange={(e) => change({ port: Number(e.target.value) })} />
        </Field>
      </div>
      <Field htmlFor="gost-user" label={t("outbounds.user")} error={errors.username}>
        <input className="input" id="gost-user" autoComplete="off" value={v.username ?? ""} onChange={(e) => change({ username: e.target.value })} />
      </Field>
      <Field htmlFor="gost-pass" label={t("outbounds.password")} error={errors.password}>
        <input className="input" id="gost-pass" type="password" autoComplete="new-password" value={password} disabled={clearPassword} placeholder={profile.has_password ? t("outbounds.keep") : ""} onChange={(e) => setPassword(e.target.value)} />
      </Field>
      {profile.has_password && <SwitchRow label={t("outbounds.clearPassword")} checked={clearPassword} onChange={clearPass} />}
      <SwitchRow label="WebSocket" checked={v.ws} onChange={(ws) => change({ ws })} />
      {v.ws && (
        <>
          <Field htmlFor="gost-path" label={t("outbounds.wsPath")} error={errors.path}>
            <input className="input mono" id="gost-path" value={v.path ?? ""} placeholder="/ws" onChange={(e) => change({ path: e.target.value })} />
          </Field>
          <Field htmlFor="gost-host" label="Host" error={errors.host}>
            <input className="input" id="gost-host" value={v.host ?? ""} placeholder={v.server} onChange={(e) => change({ host: e.target.value })} />
          </Field>
          <Field htmlFor="gost-headers" label={t("outbounds.headers")} hint={t("outbounds.headerHint")} error={!clearHeaders && !parsed ? t("errors.api.gost_invalid") : errors.headers}>
            <textarea className="input mono" id="gost-headers" rows={3} autoComplete="off" spellCheck={false} value={headers} disabled={clearHeaders} placeholder={profile.has_headers ? t("outbounds.keep") : "X-Region: west"} onChange={(e) => setHeaders(e.target.value)} />
          </Field>
          {profile.has_headers && <SwitchRow label={t("outbounds.clearHeaders")} checked={clearHeaders} onChange={clearHead} />}
          <SwitchRow label="MUX" checked={v.mux} onChange={(mux) => change({ mux })} />
        </>
      )}
      <SwitchRow label="TLS" checked={v.tls} onChange={(tls) => change({ tls })} />
      {v.tls ? (
        <Field htmlFor="gost-sni" label="SNI" error={errors.sni}>
          <input className="input" id="gost-sni" placeholder={v.server} value={v.sni ?? ""} onChange={(e) => change({ sni: e.target.value })} />
        </Field>
      ) : <p className="banner warn">{t("outbounds.plain")}</p>}
      <SwitchRow label="UDP" checked={v.udp} onChange={(udp) => change({ udp })} />
      <ProfileActions profile={profile} saving={save.isPending} remove={remove} />
    </form>
  );
}

const tailscalePath = "/api/v1/nodes/{id}/tailscale";
const tailscaleKey = (id: number) => ["node-tailscale", id];

function TailscaleProfile({ id }: { id: number }) {
  const query = useQuery({
    queryKey: tailscaleKey(id),
    queryFn: ({ signal }) => unwrap(api.GET(tailscalePath, { params: { path: { id } }, signal })),
  });
  return (
    <QueryBoundary query={query} pending={<Skeleton style={{ height: 280 }} />}>
      {(profile) => <TailscaleForm id={id} profile={profile} key={String(profile.configured)} />}
    </QueryBoundary>
  );
}

function TailscaleForm({ id, profile }: { id: number; profile: Schemas["TailscaleOutputBody"] }) {
  const qc = useQueryClient();
  const toast = useToast();
  const params = { path: { id } };
  const [v, set] = useState<Schemas["TailscaleOptions"]>(profile.settings ?? {
    hostname: "hikari-" + id, exit_node: "", ephemeral: false, accept_routes: false, exit_node_allow_lan_access: false, udp: true,
  });
  const [key, setKey] = useState("");
  const [tags, setTags] = useState(v.advertise_tags?.join(", ") ?? "");
  const save = useMutation({
    mutationFn: (body: Schemas["PutTailscaleInputBody"]) => unwrap(api.PUT(tailscalePath, { params, body })),
    onSuccess: (data) => {
      qc.setQueryData(tailscaleKey(id), data);
      setKey("");
      toast.ok(t("outbounds.saved"));
    },
    onError: (e) => { if (!Object.keys(fieldErrors(e)).length) toast.error(errorText(e)); },
  });
  const errors = fieldErrors(save.error);
  const form = useProfileForm(save.error);
  const change = (patch: Partial<typeof v>) => set((prev) => ({ ...prev, ...patch }));
  const remove = async () => {
    await unwrap(api.DELETE(tailscalePath, { params }));
    await qc.invalidateQueries({ queryKey: tailscaleKey(id) });
  };
  const submit = () => save.mutate({
    ...v, hostname: v.hostname.trim(), exit_node: v.exit_node.trim(), control_url: v.control_url?.trim(),
    auth_key: key.trim() || undefined, advertise_tags: tags.split(/[,\s]+/).filter(Boolean),
  });
  return (
    <form ref={form} onChange={() => { if (save.isError) save.reset(); }} onSubmit={(e) => { e.preventDefault(); submit(); }}>
      <Usage profile={profile} />
      <Field htmlFor="ts-host" label={t("outbounds.tsHostname")} error={errors.hostname}>
        <input className="input" id="ts-host" value={v.hostname} maxLength={63} required onChange={(e) => change({ hostname: e.target.value })} />
      </Field>
      <Field htmlFor="ts-exit" label={t("outbounds.tsExit")} hint={t("outbounds.tsExitHint")} error={errors.exit_node}>
        <input className="input" id="ts-exit" value={v.exit_node} placeholder="100.64.0.1" required onChange={(e) => change({ exit_node: e.target.value })} />
      </Field>
      <Field htmlFor="ts-control" label={t("outbounds.tsControl")} hint={t("outbounds.tsControlHint")} error={errors.control_url}>
        <input className="input" id="ts-control" type="url" value={v.control_url ?? ""} placeholder="https://headscale.example.org" onChange={(e) => change({ control_url: e.target.value })} />
      </Field>
      <Field htmlFor="ts-key" label={t("outbounds.tsKey")} hint={t("outbounds.tsKeyHint")} error={errors.auth_key}>
        <input className="input" id="ts-key" type="password" autoComplete="new-password" required={!profile.has_auth_key} value={key} placeholder={profile.has_auth_key ? t("outbounds.keep") : ""} onChange={(e) => setKey(e.target.value)} />
      </Field>
      <Field htmlFor="ts-tags" label={t("outbounds.tsTags")} error={errors.advertise_tags}>
        <input className="input" id="ts-tags" value={tags} placeholder="tag:server, tag:hikari" onChange={(e) => setTags(e.target.value)} />
      </Field>
      <SwitchRow label={t("outbounds.tsEphemeral")} sub={t("outbounds.tsEphemeralHint")} checked={v.ephemeral} onChange={(ephemeral) => change({ ephemeral })} />
      <SwitchRow label={t("outbounds.tsRoutes")} checked={v.accept_routes} onChange={(accept_routes) => change({ accept_routes })} />
      <SwitchRow label={t("outbounds.tsLan")} checked={v.exit_node_allow_lan_access} onChange={(exit_node_allow_lan_access) => change({ exit_node_allow_lan_access })} />
      <SwitchRow label="UDP" checked={v.udp} onChange={(udp) => change({ udp })} />
      <ProfileActions profile={profile} saving={save.isPending} remove={remove} />
    </form>
  );
}
