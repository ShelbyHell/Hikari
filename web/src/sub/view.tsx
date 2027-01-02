// The subscription page's body as the admin set it up (page.ts): its header, backdrop and
// blocks in their order. The page (main.tsx) gives it the subscriber's data; the admin's
// preview gives it a sample, so both show the same thing.
import {
  BookOpen, ChartPie, Check, ChevronLeft, ChevronRight, Clock3, Copy, FileText, Gauge, Globe2, LifeBuoy, Link2, MapPin, Megaphone,
  MonitorSmartphone, Plus, QrCode, Route, Send, ShieldCheck, ShieldOff, ShieldX,
} from "lucide-react";
import { Fragment, useEffect, useRef, useState, type ReactNode } from "react";
import { Atmosphere } from "../components/atmosphere";
import { Bar, Button, Pill, QR, Skeleton } from "../components/ui";
import { t } from "../i18n";
import { bytes, dateLong, dateShort, days, daysUntil } from "../lib/format";
import { Markdown } from "../lib/markdown";
import { safeHref } from "../lib/url";
import { APPS, detect, enc, type Platform } from "./apps";
import { Devices } from "./devices";
import { outside } from "./net";
import { backdropStyle, blockTitle, MINI_APP_ONLY, orderApps, PLATFORMS, type DocItem, type DocView, type PageBlock, type PageConfig, type PageLook } from "./page";
import { SectionTitle } from "./section";
import type { Info } from "./types";

const PLATFORM_LABEL: Record<Platform, string> = { ios: "iPhone", android: "Android", windows: "Windows", macos: "Mac", linux: "Linux" };

/** What is behind the cards: the theme, or the admin's colour, gradient or picture. */
export function PageBackdrop({ look, image }: { look: PageLook; image?: string }) {
  const style = backdropStyle(look, image);
  if (!style) return <Atmosphere calm />;
  const dim = look.background.kind === "image" ? look.background.dim : 0;
  return (
    <div className="sub-backdrop" style={style} aria-hidden>
      {dim > 0 ? <i style={{ opacity: dim / 100 }} /> : null}
    </div>
  );
}

/** One reading order across the public page, Telegram and the editor preview. */
export function PageShell({ config, brand, logo, right, children }: { config: PageConfig; brand: string; logo?: string; right?: ReactNode; children: ReactNode }) {
  const b = config.brand;
  const mark =
    b.logo === "image" && logo ? (
      <img src={logo} alt="" width={44} height={44} className="sub-logo" decoding="async" />
    ) : b.logo === "emoji" && b.emoji ? (
      <span className="sub-logo emoji" aria-hidden>{b.emoji}</span>
    ) : b.logo === "none" ? null : (
      <span className="sub-logo letter" aria-hidden>{Array.from(brand || "V")[0]}</span>
    );
  return (
    <main className="sub-shell">
      <header className="sub-brand" data-backdrop={config.look.background.kind}>
        {mark}
        <div className="min-w-0">
          <div className="sub-name">{brand}</div>
          {b.subtitle && <div className="sub-subtitle">{b.subtitle}</div>}
        </div>
        {right}
      </header>
      {children}
    </main>
  );
}

type BlocksProps = {
  config: PageConfig;
  info: Info;
  subURL: string;
  /** The page runs as the bot's Mini App: the shop and promo codes show, links leave through Telegram. */
  tgMode: boolean;
  docs: DocItem[];
  /** The Mini App's own sections, built by the page: promo codes, the shop and the packages. */
  promo?: ReactNode;
  shop?: ReactNode;
  /** The Mini App's "new link" section: it needs the Telegram sign-in, so the page builds it. */
  reissue?: ReactNode;
  /** The shop sells here: "renew" goes to it instead of support. */
  selling?: boolean;
  reload: () => Promise<void>;
  onOpenDoc: (id: number) => void;
  /** The platform tab open first; the admin's choice (or the device) when not given. */
  platform?: Platform;
};

/** The page's blocks in the admin's order, the ones turned off left out. */
export function PageBlocks(p: BlocksProps) {
  return (
    <>
      {p.config.blocks.map((b) => (b.on && (p.tgMode || !MINI_APP_ONLY.includes(b.type)) ? <Fragment key={b.id}>{block(b, p)}</Fragment> : null))}
    </>
  );
}

function block(b: PageBlock, p: BlocksProps): ReactNode {
  const { info } = p;
  switch (b.type) {
    case "announce":
      return info.announce ? <Announce block={b} text={info.announce} url={info.announce_url} /> : null;
    case "status":
      return <Status info={info} selling={!!p.selling} />;
    case "promo":
      return p.promo ?? null;
    case "shop":
      return p.shop ?? null;
    case "traffic":
      return <Traffic block={b} info={info} />;
    case "devices":
      return info.binding || info.devices?.length ? <Devices info={info} subURL={p.subURL} reload={p.reload} title={b.title} /> : null;
    case "apps":
      return <Apps key={p.platform} block={b} config={p.config} subURL={p.subURL} brand={info.brand} happ={info.happ_link} tgMode={p.tgMode} platform={p.platform} />;
    case "guide":
      return <Guide block={b} />;
    case "instructions":
      return p.docs.length ? <Instructions block={b} docs={p.docs} onOpen={p.onOpenDoc} /> : null;
    case "link":
      return <SubLink block={b} subURL={p.subURL} qr={p.config.apps.qr} />;
    case "reissue":
      return p.reissue ?? null;
    case "locations":
      return info.locations?.length ? <Locations block={b} names={info.locations} /> : null;
    case "telegram": {
      const telegram = safeHref(info.telegram);
      return telegram && !p.tgMode ? (
        <a className="btn btn-glass btn-block sub-action" href={telegram} target="_blank" rel="noreferrer noopener">
          <Send size={18} aria-hidden /> {blockTitle(b, t("sub.openTelegram"))}
        </a>
      ) : null;
    }
    case "support": {
      const support = safeHref(info.support_url, { tg: true });
      return support ? (
        <a className="btn btn-glass btn-block sub-action" href={support} target="_blank" rel="noreferrer noopener" {...outside(support)}>
          <LifeBuoy size={18} aria-hidden /> {blockTitle(b, t("sub.support"))}
        </a>
      ) : null;
    }
    case "text":
      return b.text ? <TextBlock block={b} tgMode={p.tgMode} /> : null;
    case "links":
      return b.links?.length ? <Links block={b} /> : null;
  }
  return null;
}

/** The badge changes with the state. The heading always carries the meaning in text. */
function StatusArt({ state }: { state: Info["state"] }) {
  const Icon = { active: ShieldCheck, expiring: Clock3, expired: ShieldX, limited: Gauge, disabled: ShieldOff }[state];
  return (
    <div className="sub-status-art" aria-hidden>
      <svg viewBox="0 0 164 148" fill="none">
        <ellipse cx="82" cy="74" rx="81" ry="36" transform="rotate(-32 82 74)" stroke="currentColor" strokeWidth="1.5" opacity=".46" />
        <g fill="currentColor">
          {Array.from({ length: 6 }, (_, i) => <rect key={i} x="64" y="16" width="36" height="116" rx="18" transform={`rotate(${i * 30 + 8} 82 74)`} />)}
          <circle cx="82" cy="74" r="47" />
          <path d="M24 9Q25 22 38 23Q25 24 24 37Q23 24 10 23Q23 22 24 9Z" />
          <path d="M141 100Q142 110 152 111Q142 112 141 122Q140 112 130 111Q140 110 141 100Z" />
          <circle cx="27" cy="125" r="4" />
          <circle cx="139" cy="23" r="5" />
        </g>
      </svg>
      <Icon strokeWidth={1.85} />
    </div>
  );
}

function Status({ info, selling }: { info: Info; selling: boolean }) {
  const d = info.expires_at ? daysUntil(info.expires_at) : null;
  const firstName = info.name.split(/\s+/)[0] ?? "";
  const tone = ({ active: "ok", expiring: "warn", limited: "bad", expired: "bad", disabled: "off" } as const)[info.state];
  const support = safeHref(info.support_url, { tg: true });
  return (
    <section className="glass sub-card sub-status" data-state={tone}>
      <div>
        <h1>{t(`sub.status.${info.state}`, { name: firstName })}</h1>
        <div className="sub-period">
          <span>{info.expires_at ? t("sub.until", { date: dateLong(info.expires_at) }) : t("sub.forever")}</span>
          {d !== null && d >= 0 && <Pill tone={tone}>{days(d)}</Pill>}
        </div>
      </div>
      <StatusArt state={info.state} />
      {(tone === "bad" || tone === "off") && support && !selling && (
        <a className="btn btn-primary btn-block col-span-full" href={support} target="_blank" rel="noreferrer noopener" {...outside(support)}>
          <LifeBuoy size={18} aria-hidden />{t("sub.renew")}
        </a>
      )}
    </section>
  );
}

/** The arc and its label both represent the amount remaining, including packages. */
function Remaining({ left, cap }: { left: number | null; cap: number }) {
  const ratio = left === null ? 1 : cap > 0 ? left / cap : 0;
  const [value, unit] = left !== null ? bytes(left).split(" ") : ["∞"];
  return (
    <div className="sub-quota" data-tone={ratio === 0 ? "empty" : ratio < 0.15 ? "low" : undefined}>
      <svg viewBox="0 0 144 144" fill="none" strokeWidth="10" aria-hidden>
        <circle cx="72" cy="72" r="66" stroke="var(--sub-muted)" />
        {ratio > 0 && (
          <circle cx="72" cy="72" r="66" stroke="currentColor" strokeLinecap="round" pathLength="100"
            transform="rotate(-90 72 72)" strokeDasharray={`${ratio * 100} 100`} />
        )}
      </svg>
      <div>
        <b className="num">{value}</b>
        <span>{left !== null ? t("sub.left", { unit: unit ?? "" }) : t("sub.unlimited")}</span>
      </div>
    </div>
  );
}

function Traffic({ block: b, info }: { block: PageBlock; info: Info }) {
  const used = info.used_up + info.used_down;
  const extra = info.extra ?? 0;
  // Traffic packages are spent after the tariff's traffic: they add to what is left.
  const left = info.limit != null ? Math.max(0, info.limit - used) + extra : null;
  const cap = info.limit != null ? Math.max(info.limit, used) + extra : 0;
  const ofTotal = (limit: number, more: number) => t("sub.of", { total: more > 0 ? t("sub.plusPackages", { limit: bytes(limit), extra: bytes(more) }) : bytes(limit) });
  return (
    <>
      <section className="glass sub-card">
        {b.title && <SectionTitle icon={ChartPie}>{b.title}</SectionTitle>}
        <div className="sub-traffic">
          <Remaining left={left} cap={cap} />
          <dl>
            <div>
              <dt>{t("sub.used")}</dt>
              <dd className="num">{bytes(used)} {info.limit != null && <span>{ofTotal(info.limit, extra)}</span>}</dd>
            </div>
            {info.resets_at && <div><dt>{t("sub.resets")}</dt><dd>{dateShort(info.resets_at)}</dd></div>}
            {info.device_limit > 0 && (
              <div>
                <dt>{t("sub.devices")}</dt>
                <dd>{t(info.device_mode === "online" ? "sub.upToOnline" : "sub.upTo", { n: info.device_limit })}</dd>
              </div>
            )}
            {!!info.speed_limit && <div><dt>{t("sub.speed")}</dt><dd>{t("sub.speedUpTo", { n: info.speed_limit })}</dd></div>}
          </dl>
        </div>
      </section>
      {info.pools?.length ? (
        <section className="glass sub-card">
          <SectionTitle icon={ChartPie}>{t("sub.pools")}</SectionTitle>
          <ul className="flex flex-col gap-3">
            {info.pools.map((pool) => (
              <li key={pool.name}>
                <div className="mb-1 flex items-center justify-between gap-2 text-[13px]">
                  <span className="font-medium">{pool.name}</span>
                  <span className="num text-xs text-[var(--ink-600)]">{pool.limit != null ? `${bytes(pool.used)} ${ofTotal(pool.limit, pool.extra ?? 0)}` : bytes(pool.used)}</span>
                </div>
                {pool.limit != null ? <Bar label={pool.name} pct={Math.min(100, (pool.used / (Math.max(pool.limit, pool.used, 1) + (pool.extra ?? 0))) * 100)} /> : null}
                {pool.limit != null && pool.used >= pool.limit && !pool.extra ? <p className="mt-1 text-xs text-[var(--berry-600)]">{t("sub.poolOut")}</p> : null}
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </>
  );
}

/** The tab a page opens on: the admin's, or the visitor's device. */
export function firstPlatform(config: PageConfig, detected: Platform): Platform {
  return config.apps.platform === "auto" ? detected : config.apps.platform;
}

function Apps({ block: b, config, subURL, brand, happ, tgMode, platform }: { block: PageBlock; config: PageConfig; subURL: string; brand: string; happ?: string; tgMode: boolean; platform?: Platform }) {
  const lists = Object.fromEntries(PLATFORMS.map((k) => [k, orderApps(APPS[k], config.apps[k])])) as Record<Platform, (typeof APPS)[Platform]>;
  const shown = PLATFORMS.filter((k) => lists[k].length > 0);
  const want = platform ?? firstPlatform(config, detectOnce());
  const [current, setCurrent] = useState<Platform>(shown.includes(want) ? want : (shown[0] ?? want));
  if (shown.length === 0) return null;
  const tab = shown.includes(current) ? current : shown[0]!;
  return (
    <section className="glass sub-card">
      <SectionTitle icon={MonitorSmartphone}>{blockTitle(b, t("sub.connect"))}</SectionTitle>
      {shown.length > 1 && (
        <div className="sub-tabs" role="group" aria-label={t("sub.platform")}>
          {shown.map((k) => (
            <button key={k} type="button" aria-pressed={tab === k} onClick={() => setCurrent(k)}>
              {PLATFORM_LABEL[k]}
            </button>
          ))}
        </div>
      )}
      <ul className="sub-group sub-apps">
        {lists[tab].map((a, i) => (
          <li key={a.name} className="sub-row">
            <span className="sub-avatar" aria-hidden>{a.name[0]}</span>
            <div>
              <div className="sub-row-name">
                <span>{a.name}</span>
                {i === 0 && <span className="sub-recommend">{t("sub.recommended")}</span>}
              </div>
              <div className="sub-detail">{t(`sub.notes.${a.note}`)}</div>
            </div>
            <a
              className={i === 0 ? "btn btn-primary btn-sm" : "btn btn-glass btn-sm"}
              href={a.link(subURL, brand, happ)}
              title={tgMode ? t("sub.tgBrowser") : undefined}
              aria-label={`${t("common.add")} ${a.name}`}
              {...outside(subURL + "#open=" + enc(a.name))}
            >
              <Plus size={16} aria-hidden />
              <span>{t("common.add")}</span>
            </a>
          </li>
        ))}
      </ul>
    </section>
  );
}

let detected: Platform | undefined;
// The device does not change while the page is open.
const detectOnce = (): Platform => (detected ??= detect());

function Guide({ block: b }: { block: PageBlock }) {
  return (
    <section className="glass sub-card">
      <SectionTitle icon={Route}>{blockTitle(b, t("sub.howTo"))}</SectionTitle>
      <ol className="sub-steps">
        {([1, 2, 3] as const).map((n) => (
          <li key={n}>
            <span aria-hidden>{n}</span>
            <div>
              <b className="block font-semibold text-[var(--ink-900)]">{t(`sub.steps.${n}.title`)}</b>
              {t(`sub.steps.${n}.text`)}
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}

function Instructions({ block: b, docs, onOpen }: { block: PageBlock; docs: DocItem[]; onOpen: (id: number) => void }) {
  return (
    <section className="glass sub-card">
      <SectionTitle icon={BookOpen}>{blockTitle(b, t("sub.docs"))}</SectionTitle>
      <ul className="sub-group">
        {docs.map((d) => (
          <li key={d.id}>
            <button type="button" id={`doc-${d.id}`} className="sub-row w-full text-left" onClick={() => onOpen(d.id)}>
              <span className="sub-avatar" aria-hidden>
                {d.emoji || <FileText size={16} />}
              </span>
              <span className="min-w-0">
                <span className="block text-sm font-semibold">{d.title}</span>
                {d.platform ? <span className="block text-xs text-[var(--ink-500)]">{PLATFORM_LABEL[d.platform as Platform] ?? d.platform}</span> : null}
              </span>
              <ChevronRight size={18} className="text-[var(--ink-400)]" aria-hidden />
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

function SubLink({ block: b, subURL, qr }: { block: PageBlock; subURL: string; qr: boolean }) {
  const [showQR, setShowQR] = useState(false);
  const [copied, setCopied] = useState(false);
  const field = useRef<HTMLSpanElement>(null);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(subURL);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // No clipboard here: the code, or the link selected for the system's own copy.
      if (qr) setShowQR(true);
      else if (field.current) window.getSelection()?.selectAllChildren(field.current);
    }
  };
  return (
    <section className="glass sub-card">
      <SectionTitle icon={Link2}>{blockTitle(b, t("sub.link"))}</SectionTitle>
      <div className="link-field">
        <span ref={field} className="mono">
          {subURL}
        </span>
        <button type="button" className="icon-btn" onClick={copy} aria-label={t("common.copyLink")}>
          {copied ? <Check size={18} className="text-[var(--leaf-500)]" /> : <Copy size={18} />}
        </button>
      </div>
      {qr ? (
        <>
          <button type="button" className="btn btn-glass btn-block sub-qr-toggle" onClick={() => setShowQR((v) => !v)} aria-expanded={showQR}>
            <QrCode size={16} aria-hidden /> {t("sub.qrOther")}
          </button>
          {showQR ? (
            <div className="sub-qr">
              <QR value={subURL} size={200} label={blockTitle(b, t("sub.link"))} />
            </div>
          ) : null}
        </>
      ) : null}
    </section>
  );
}

function Announce({ block: b, text, url }: { block: PageBlock; text: string; url?: string }) {
  const href = safeHref(url, { tg: true });
  return (
    <section className="glass sub-card sub-announce" role="note">
      <Megaphone size={20} aria-hidden />
      {b.title && <h2>{b.title}</h2>}
      <p className="break-words whitespace-pre-wrap text-[13px] leading-5 text-[var(--ink-700)]">{text}</p>
      {href ? (
        <a className="btn btn-glass btn-sm mt-3" href={href} target="_blank" rel="noreferrer noopener" {...outside(href)}>
          {t("sub.announceMore")}
        </a>
      ) : null}
    </section>
  );
}

function Locations({ block: b, names }: { block: PageBlock; names: string[] }) {
  return (
    <section className="glass sub-card">
      <SectionTitle icon={Globe2}>{blockTitle(b, t("sub.locations"))}</SectionTitle>
      <ul className="flex flex-wrap gap-2">
        {names.map((n) => (
          <li key={n} className="sub-place">
            <MapPin size={14} className="text-[var(--mikan-600)]" aria-hidden />
            {n}
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Links of the Markdown open outside the Mini App (Telegram's bridge), in a new tab elsewhere. */
const mdLink = (tgMode: boolean) => (tgMode ? (href: string) => outside(href) : undefined);

function TextBlock({ block: b, tgMode }: { block: PageBlock; tgMode: boolean }) {
  return (
    <section className="glass sub-card">
      {b.title ? <h2 className="mb-3">{b.title}</h2> : null}
      <Markdown text={b.text ?? ""} link={mdLink(tgMode)} />
    </section>
  );
}

function Links({ block: b }: { block: PageBlock }) {
  const buttons = (b.links ?? []).map((l, i) => {
    const href = safeHref(l.url, { tg: true });
    return href ? (
      <a key={i} className="btn btn-glass btn-block sub-action" href={href} target="_blank" rel="noreferrer noopener" {...outside(href)}>
        {l.emoji ? (
          <span className="text-base leading-none" aria-hidden>
            {l.emoji}
          </span>
        ) : null}
        <span className="truncate">{l.label}</span>
      </a>
    ) : null;
  });
  if (!b.title) return <>{buttons}</>;
  return (
    <section className="glass sub-card">
      <h2 className="mb-3">{b.title}</h2>
      <div className="flex flex-col gap-2">{buttons}</div>
    </section>
  );
}

/** An instruction on a screen of its own, with the way back to the page. */
export function DocScreen({ item, load, onBack, tgMode }: { item?: DocItem; load: () => Promise<DocView>; onBack: () => void; tgMode: boolean }) {
  const [doc, setDoc] = useState<DocView | "loading" | "failed">("loading");
  const [attempt, setAttempt] = useState(0);
  const heading = useRef<HTMLHeadingElement>(null);
  const loadRef = useRef(load);
  loadRef.current = load;
  useEffect(() => {
    let live = true;
    setDoc("loading");
    loadRef
      .current()
      .then((d) => live && setDoc(d))
      .catch(() => live && setDoc("failed"));
    return () => {
      live = false;
    };
  }, [attempt]);
  useEffect(() => {
    if (typeof doc === "object") heading.current?.focus();
  }, [doc]);
  const shown = typeof doc === "object" ? doc : item;
  return (
    <>
      <div>
        <Button variant="ghost" size="sm" className="-ml-2" onClick={onBack}>
          <ChevronLeft size={16} aria-hidden /> {t("sub.docsBack")}
        </Button>
      </div>
      <article className="glass sub-card" aria-busy={doc === "loading" || undefined}>
        {shown ? (
          <div className="mb-3 flex items-start gap-3">
            {shown.emoji ? (
              <span className="text-[24px] leading-7" aria-hidden>
                {shown.emoji}
              </span>
            ) : null}
            <div className="min-w-0">
              <h1 ref={heading} tabIndex={-1} className="font-display text-xl leading-7 font-medium tracking-tight outline-none">
                {shown.title}
              </h1>
              {shown.platform ? <div className="mt-1 text-xs text-[var(--ink-500)]">{PLATFORM_LABEL[shown.platform as Platform] ?? shown.platform}</div> : null}
            </div>
          </div>
        ) : null}
        {doc === "loading" ? (
          <div className="flex flex-col gap-2" role="status" aria-label={t("common.loading")}>
            <Skeleton style={{ width: "92%" }} />
            <Skeleton style={{ width: "80%" }} />
            <Skeleton style={{ width: "86%" }} />
            <Skeleton style={{ width: "40%" }} />
          </div>
        ) : doc === "failed" ? (
          <div role="alert">
            <p className="text-[13px] text-[var(--ink-600)]">{t("sub.docsFailed")}</p>
            <Button variant="primary" size="sm" className="mt-3" onClick={() => setAttempt((n) => n + 1)}>
              {t("common.retry")}
            </Button>
          </div>
        ) : doc.body ? (
          <Markdown text={doc.body} link={mdLink(tgMode)} />
        ) : (
          <p className="text-[13px] text-[var(--ink-500)]">{t("sub.docsEmpty")}</p>
        )}
      </article>
    </>
  );
}
