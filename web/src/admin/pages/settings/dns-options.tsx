import { useId, useState } from "react";
import type { Schemas } from "../../../api/client";
import { SwitchRow } from "../../../components/switch";
import { Field } from "../../../components/ui";
import { t } from "../../../i18n";

type Options = Schemas["ExitDNSOptions"];
type DNS = Schemas["DNS"];

// Keep the unfinished last line while editing. A comma can be part of a fake IP rule.
function DnsList({ label, hint, placeholder, value, onChange }: { label: string; hint?: string; placeholder: string; value?: string[]; onChange: (list?: string[]) => void }) {
  const id = useId();
  const [text, setText] = useState<string>();
  return (
    <Field label={label} htmlFor={id} hint={hint}>
      <textarea
        id={id}
        className="input mono min-h-[56px]"
        spellCheck={false}
        placeholder={placeholder}
        value={text ?? value?.join("\n") ?? ""}
        onBlur={() => setText(undefined)}
        onChange={(e) => {
          setText(e.target.value);
          const next = e.target.value.split("\n").map((line) => line.trim()).filter(Boolean);
          onChange(next.length ? next : undefined);
        }}
      />
    </Field>
  );
}

function DnsNumber({ label, value, placeholder, max, onChange }: { label: string; value?: number; placeholder: string; max: number; onChange: (n?: number) => void }) {
  const id = useId();
  const invalid = value !== undefined && (!Number.isInteger(value) || value < 1 || value > max);
  return (
    <Field label={label} htmlFor={id} error={invalid ? t("settings.dns.numberRange", { max }) : undefined}>
      <input
        id={id}
        className="input"
        type="number"
        min={1}
        max={max}
        aria-invalid={invalid}
        placeholder={placeholder}
        value={value ?? ""}
        onInvalid={(e) => {
          if (!invalid) return;
          // Keep the translated inline message visible instead of covering it with a browser popup.
          e.preventDefault();
          const input = e.currentTarget;
          if (input.form?.querySelector(":invalid") !== input) return;
          const section = input.closest("details");
          if (section) section.open = true;
          input.focus({ preventScroll: true });
          input.scrollIntoView({ block: "center" });
        }}
        onChange={(e) => onChange(e.target.value === "" ? undefined : e.target.valueAsNumber)}
      />
    </Field>
  );
}

export function ResolverOptions({ dns, set, exit }: { dns: Options; set: (patch: Options) => void; exit?: boolean }) {
  const id = useId();
  return (
    <>
      <p className="mb-3 text-xs text-[var(--ink-500)]">{exit ? t("settings.dns.exitHint") : t("settings.dns.clientHint")}</p>
      <DnsList label={t("settings.dns.bootstrap")} hint={t("settings.dns.bootstrapHint")} placeholder="1.1.1.1" value={dns.default_nameserver} onChange={(default_nameserver) => set({ default_nameserver })} />
      {exit && <DnsList label={t("settings.dns.exitProxy")} placeholder="tls://dns.google" value={dns.proxy_server_nameserver} onChange={(proxy_server_nameserver) => set({ proxy_server_nameserver })} />}
      <DnsList label={t("settings.dns.direct")} placeholder="1.1.1.1" value={dns.direct_nameserver} onChange={(direct_nameserver) => set({ direct_nameserver })} />
      <DnsList label={t("settings.dns.fallback")} hint={t("settings.dns.fallbackHint")} placeholder="https://9.9.9.9/dns-query" value={dns.fallback} onChange={(fallback) => set({ fallback })} />
      {(dns.fallback?.length || dns.fallback_domain || dns.fallback_ipcidr || dns.fallback_lazy_query) && (
        <>
          <DnsList label={t("settings.dns.fallbackDomain")} placeholder="+.example.org" value={dns.fallback_domain} onChange={(fallback_domain) => set({ fallback_domain })} />
          <DnsList label={t("settings.dns.fallbackIP")} placeholder="192.0.2.0/24" value={dns.fallback_ipcidr} onChange={(fallback_ipcidr) => set({ fallback_ipcidr })} />
          <SwitchRow label={t("settings.dns.lazy")} checked={!!dns.fallback_lazy_query} onChange={(v) => set({ fallback_lazy_query: v || undefined })} />
        </>
      )}
      <SwitchRow label={t("settings.dns.h3")} checked={!!dns.prefer_h3} onChange={(v) => set({ prefer_h3: v || undefined })} />
      <SwitchRow label={t("settings.dns.hosts")} checked={dns.use_hosts ?? true} onChange={(v) => set({ use_hosts: v ? undefined : false })} />
      <SwitchRow label={t("settings.dns.systemHosts")} checked={dns.use_system_hosts ?? true} onChange={(v) => set({ use_system_hosts: v ? undefined : false })} />
      <div className="grid gap-x-3 sm:grid-cols-2">
        <Field label={t("settings.dns.cache")} htmlFor={id}>
          <select id={id} className="input" value={dns.cache_algorithm ?? "lru"} onChange={(e) => set({ cache_algorithm: e.target.value === "arc" ? "arc" : undefined })}>
            <option value="lru">LRU</option>
            <option value="arc">ARC</option>
          </select>
        </Field>
        <DnsNumber label={t("settings.dns.cacheSize")} placeholder="4096" max={65536} value={dns.cache_max_size} onChange={(cache_max_size) => set({ cache_max_size })} />
        <DnsNumber label={t("settings.dns.ipv6Timeout")} placeholder="100" max={60000} value={dns.ipv6_timeout} onChange={(ipv6_timeout) => set({ ipv6_timeout })} />
      </div>
    </>
  );
}

export function FakeIpOptions({ dns, realIP, ipv6, set }: { dns: DNS; realIP?: boolean; ipv6?: boolean; set: (patch: DNS) => void }) {
  const mode = dns.enhanced_mode ?? (realIP ? "redir-host" : "fake-ip");
  const rules = dns.fake_ip_filter_mode === "rule";
  return (
    <>
      <Field label={t("settings.dns.mode")} htmlFor="s-dns-mode" hint={t("settings.dns.modeHint")}>
        <select id="s-dns-mode" className="input max-w-[320px]" value={mode} onChange={(e) => set({ enhanced_mode: e.target.value as DNS["enhanced_mode"] })}>
          <option value="fake-ip">fake-ip</option>
          <option value="redir-host">redir-host</option>
          <option value="normal">normal</option>
        </select>
      </Field>
      {mode === "fake-ip" && (
        <>
          <Field label={t("settings.dns.range")} htmlFor="s-dns-range">
            <input id="s-dns-range" className="input mono" value={dns.fake_ip_range ?? ""} onChange={(e) => set({ fake_ip_range: e.target.value.trim() || undefined })} placeholder="198.18.0.1/16" spellCheck={false} />
          </Field>
          <Field label={t("settings.dns.range6")} htmlFor="s-dns-range6" hint={ipv6 ? undefined : t("settings.dns.range6Hint")}>
            <input id="s-dns-range6" className="input mono" value={dns.fake_ip_range6 ?? ""} onChange={(e) => set({ fake_ip_range6: e.target.value.trim() || undefined })} placeholder="fd00:198:18::1/64" spellCheck={false} />
          </Field>
          <DnsNumber label={t("settings.dns.ttl")} placeholder="1" max={86400} value={dns.fake_ip_ttl} onChange={(fake_ip_ttl) => set({ fake_ip_ttl })} />
          <Field label={t("settings.dns.filterMode")} htmlFor="s-dns-filter-mode" hint={t("settings.dns.filterModeHint")}>
            <select id="s-dns-filter-mode" className="input max-w-[320px]" value={dns.fake_ip_filter_mode ?? "blacklist"} onChange={(e) => set({ fake_ip_filter_mode: e.target.value as DNS["fake_ip_filter_mode"] })}>
              <option value="blacklist">blacklist</option>
              <option value="whitelist">whitelist</option>
              <option value="rule">rule</option>
            </select>
          </Field>
          <DnsList
            label={rules ? t("settings.dns.filterRules") : t("settings.dns.filterDomains")}
            hint={rules ? t("settings.dns.filterRulesHint") : t("settings.dns.filterDomainsHint")}
            placeholder={rules ? "DOMAIN-SUFFIX,lan,real-ip\nMATCH,fake-ip" : "+.lan\n+.local"}
            value={dns.fake_ip_filter}
            onChange={(fake_ip_filter) => set({ fake_ip_filter })}
          />
          <SwitchRow label={t("settings.dns.store")} checked={!!dns.store_fake_ip} onChange={(v) => set({ store_fake_ip: v || undefined })} />
          <SwitchRow label={t("settings.dns.disableMapping")} sub={t("settings.dns.mappingHint")} checked={!!dns.fake_ip_disable_mapping} onChange={(v) => set({ fake_ip_disable_mapping: v || undefined })} />
        </>
      )}
    </>
  );
}
