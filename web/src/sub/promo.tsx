import { useEffect, useState } from "react";
import { Check, ChevronDown, Gift, RefreshCw } from "lucide-react";
import { Button } from "../components/ui";
import { bytes, days, GiB, money } from "../lib/format";
import { t } from "../i18n";
import { SectionTitle } from "./section";
import { hashAnchor, initData, okData, postJSON, subRoot, tokenOf } from "./net";

// The bot's "Promo codes" opens the page at #promocodes: the section is scrolled to once.
let scrolled = false;

type Item = { code: string; days: number; bytes: number; discount: number; currency: string; at: number };

export function PromoSection({ token, activeCode, onApplied, onBonusApplied, title }: { token: string; activeCode: string; onApplied: (code: string) => void; onBonusApplied: () => void; title?: string }) {
  const [code, setCode] = useState("");
  const [items, setItems] = useState<Item[]>([]);
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");

  const load = () => postJSON<{ items: Item[] }>(`${subRoot}/tg/promo-history`, { init_data: initData })
    .then((p) => setItems(okData(p).items ?? []))
    .catch(() => undefined);

  // The history is the account's, not the subscription's: the token does not change it.
  useEffect(() => { void load(); }, []);
  useEffect(() => {
    if (scrolled || hashAnchor !== "promocodes") return;
    scrolled = true;
    document.getElementById("promocodes")?.scrollIntoView({ block: "start" });
  }, []);

  const errorMessage = (code: string) => ({
    promo_try_later: t("sub.promoTryLater"),
  } as Record<string, string>)[code] ?? t("sub.promoUnavailable");

  const apply = async () => {
    if (busy || !code.trim()) return;
    setBusy(true); setMsg(""); setErr("");
    try {
      const r = await postJSON<{ type: string; code: string; days: number; bytes: number }>(`${subRoot}/tg/promo`, { init_data: initData, token: tokenOf(token), code: code.trim() });
      const body = r.data;
      if (!r.ok) { setErr(errorMessage(body.code || "")); return; }
      if (body.type === "days") { setMsg(t("sub.promoDaysApplied", { n: body.days ?? 0 })); onApplied(""); onBonusApplied(); }
      else if (body.type === "traffic") { setMsg(t("sub.promoTrafficApplied", { n: ((body.bytes ?? 0) / GiB).toFixed(0) })); onApplied(""); onBonusApplied(); }
      // A discount is checked against the price at the checkout: the page keeps the code.
      else if (body.type === "percent" || body.type === "fixed") { onApplied(body.code || code.trim().toUpperCase()); setMsg(t("sub.promoDiscountApplied")); }
      else { setErr(t("sub.promoUnavailable")); return; }
      setCode(""); await load();
    } catch {
      setErr(t("sub.promoUnavailable"));
    } finally { setBusy(false); }
  };

  return (
    <section id="promocodes" className="glass sub-card" aria-labelledby="promo-title">
      <SectionTitle icon={Gift} id="promo-title">{title || t("sub.promoTitle")}</SectionTitle>
      <p className="sub-detail" id="promo-hint">{t("sub.promoHint")}</p>
      {activeCode && (
        <div className="sub-promo-active">
          <span>{t("sub.promoSelected", { code: activeCode })}</span>
          <button className="link-btn" onClick={() => { onApplied(""); setMsg(""); }} type="button">
            {t("sub.promoClear")}
          </button>
        </div>
      )}
      <form className="sub-promo-form" onSubmit={(e) => { e.preventDefault(); void apply(); }}>
        <input
          className="input"
          aria-labelledby="promo-title"
          aria-describedby="promo-hint"
          aria-invalid={!!err}
          value={code}
          onChange={(e) => { setCode(e.target.value.toUpperCase()); setErr(""); }}
          placeholder="WELCOME30"
          autoComplete="off"
          spellCheck={false}
        />
        <Button type="submit" variant="primary" disabled={!code.trim()} loading={busy}>{t("sub.promoApply")}</Button>
      </form>
      {msg && <p className="sub-promo-active" role="status"><Check size={16} aria-hidden />{msg}</p>}
      {err && <p className="mt-3 text-[13px] text-[var(--berry-600)]" role="alert">{err}</p>}
      <details className="sub-history">
        <summary>{t("sub.promoHistory")}<ChevronDown size={18} aria-hidden /></summary>
        <div className="flex items-start justify-between gap-3">
          {items.length === 0 ? <p className="sub-detail">{t("sub.promoNoHistory")}</p> : (
            <ul className="flex flex-col gap-2 text-[13px]">
              {items.map((item, i) => (
                <li key={`${item.code}-${item.at}-${i}`}>
                  <b>{item.code}</b>
                  {item.days ? ` · +${days(item.days)}` : ""}
                  {item.bytes ? ` · +${bytes(item.bytes)}` : ""}
                  {item.discount ? ` · −${money(item.discount, item.currency)}` : ""}
                  <div className="sub-detail">{new Date(item.at * 1000).toLocaleString()}</div>
                </li>
              ))}
            </ul>
          )}
          <button type="button" className="icon-btn" onClick={() => void load()} aria-label={t("common.retry")}>
            <RefreshCw size={16} aria-hidden />
          </button>
        </div>
      </details>
    </section>
  );
}
