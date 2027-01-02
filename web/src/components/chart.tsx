import { useEffect, useId, useMemo, useRef, useState } from "react";
import type { TrafficPoint } from "../api/client";
import { t } from "../i18n";
import { bytes, dateShort, time } from "../lib/format";

type Pt = { x: number; y: number };

// Monotone cubic interpolation (Fritsch–Carlson): smooth without overshooting below zero.
function monotone(p: Pt[]): string {
  const n = p.length;
  if (n === 0) return "";
  if (n === 1) return `M${p[0]!.x},${p[0]!.y}`;
  const dx: number[] = [];
  const m: number[] = [];
  const t: number[] = [];
  for (let i = 0; i < n - 1; i++) {
    dx[i] = p[i + 1]!.x - p[i]!.x;
    m[i] = (p[i + 1]!.y - p[i]!.y) / dx[i]!;
  }
  t[0] = m[0]!;
  t[n - 1] = m[n - 2]!;
  for (let i = 1; i < n - 1; i++) t[i] = m[i - 1]! * m[i]! <= 0 ? 0 : (m[i - 1]! + m[i]!) / 2;
  for (let i = 0; i < n - 1; i++) {
    if (m[i] === 0) {
      t[i] = 0;
      t[i + 1] = 0;
      continue;
    }
    const a = t[i]! / m[i]!;
    const b = t[i + 1]! / m[i]!;
    const s = a * a + b * b;
    if (s > 9) {
      const k = 3 / Math.sqrt(s);
      t[i] = k * a * m[i]!;
      t[i + 1] = k * b * m[i]!;
    }
  }
  let d = `M${p[0]!.x.toFixed(1)},${p[0]!.y.toFixed(1)}`;
  for (let i = 0; i < n - 1; i++) {
    const h = dx[i]!;
    d += ` C${(p[i]!.x + h / 3).toFixed(1)},${(p[i]!.y + (t[i]! * h) / 3).toFixed(1)} ${(p[i + 1]!.x - h / 3).toFixed(1)},${(p[i + 1]!.y - (t[i + 1]! * h) / 3).toFixed(1)} ${p[i + 1]!.x.toFixed(1)},${p[i + 1]!.y.toFixed(1)}`;
  }
  return d;
}

// Keep each tick a round number in the unit displayed by bytes().
function niceMax(v: number): number {
  if (v === 0) return 4;
  const unit = 1024 ** Math.min(5, Math.floor(Math.log(v) / Math.log(1024)));
  const step = (v * 1.05) / (4 * unit);
  const exp = Math.max(unit === 1 ? 1 : .1, 10 ** Math.floor(Math.log10(step)));
  const tick = [1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].find(n => n * exp >= step) ?? 10;
  return 4 * tick * exp * unit;
}

export type Range = "24h" | "7d" | "30d";

/** Fills gaps with zero buckets so quiet hours are drawn as zero, not interpolated. */
export function buckets(points: TrafficPoint[], range: Range, now = Date.now()): TrafficPoint[] {
  const step = range === "30d" ? 86_400_000 : 3_600_000;
  const count = range === "24h" ? 24 : range === "7d" ? 168 : 30;
  const end = Math.floor(now / step) * step;
  const byT = new Map(points.map((p) => [Math.floor(new Date(p.t).getTime() / step) * step, p]));
  const out: TrafficPoint[] = [];
  for (let i = count - 1; i >= 0; i--) {
    const t = end - i * step;
    const p = byT.get(t);
    out.push({ t: new Date(t).toISOString(), up: p?.up ?? 0, down: p?.down ?? 0 });
  }
  if (range !== "7d") return out;
  // 168 hourly points are too dense to hover; merge into 2-hour buckets.
  const merged: TrafficPoint[] = [];
  for (let i = 0; i < out.length; i += 2) {
    const a = out[i]!;
    const b = out[i + 1];
    merged.push({ t: a.t, up: a.up + (b?.up ?? 0), down: a.down + (b?.down ?? 0) });
  }
  return merged;
}

const PAD = { l: 60, r: 6, t: 12, b: 30 };

export function TrafficChart({ points, range }: { points: TrafficPoint[]; range: Range }) {
  const uid = useId();
  const [W, setWidth] = useState(600);
  const H = W < 420 ? 190 : 234;
  const [hover, setHover] = useState<number | null>(null);
  const ref = useRef<SVGSVGElement>(null);
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) => {
      if (entry?.contentRect.width) setWidth(Math.max(220, Math.floor(entry.contentRect.width)));
    });
    observer.observe(ref.current!);
    return () => observer.disconnect();
  }, []);

  const g = useMemo(() => {
    const n = points.length;
    const max = niceMax(Math.max(0, ...points.map((p) => p.down), ...points.map((p) => p.up)));
    const x = (i: number) => PAD.l + ((W - PAD.l - PAD.r) * i) / Math.max(1, n - 1);
    const y = (v: number) => PAD.t + (H - PAD.t - PAD.b) * (1 - v / max);
    const down = monotone(points.map((p, i) => ({ x: x(i), y: y(p.down) })));
    const up = monotone(points.map((p, i) => ({ x: x(i), y: y(p.up) })));
    return { n, max, x, y, down, up, base: y(0) };
  }, [points, W, H]);

  const label = (iso: string) => (range === "30d" ? dateShort(iso) : range === "7d" ? `${dateShort(iso)}, ${time(iso)}` : time(iso));
  const ticks = Math.min(g.n, Math.max(2, Math.min(7, Math.floor((W - PAD.l) / (range === "24h" ? 64 : 85)))));
  const index = Math.min(hover ?? g.n - 1, g.n - 1);
  const selected = points[index];

  const onMove = (e: React.PointerEvent) => {
    const r = ref.current?.getBoundingClientRect();
    if (!r || g.n < 2) return;
    const px = ((e.clientX - r.left) * W) / r.width;
    const i = Math.round(((px - PAD.l) / (W - PAD.l - PAD.r)) * (g.n - 1));
    setHover(Math.max(0, Math.min(g.n - 1, i)));
  };

  const hp = hover !== null ? points[hover] : undefined;

  return (
    <div className="relative" style={{ marginInline: "-4px" }}>
      <svg
        ref={ref} viewBox={`0 0 ${W} ${H}`} className="block w-full overflow-visible" height={H}
        role="slider" tabIndex={g.n ? 0 : -1} aria-label={t("chart.label")} aria-valuemin={1} aria-valuemax={g.n || 1}
        aria-valuenow={Math.max(1, index + 1)}
        aria-valuetext={selected && `${label(selected.t)}, ${t("chart.down")} ${bytes(selected.down)}, ${t("chart.up")} ${bytes(selected.up)}`}
        onFocus={() => setHover(index)} onBlur={() => setHover(null)}
        onKeyDown={(e) => {
          if (!g.n) return;
          const next = { Home: 0, End: g.n - 1, ArrowLeft: index - 1, ArrowRight: index + 1, ArrowUp: index + 1, ArrowDown: index - 1 }[e.key];
          if (next === undefined) return;
          e.preventDefault();
          setHover(Math.min(g.n - 1, Math.max(0, next)));
        }}
      >
        <defs>
          <linearGradient id={uid + "-down"} x1="0" x2="0" y1="0" y2="1">
            <stop offset="0" style={{ stopColor: "var(--md-primary)", stopOpacity: 0.29 }} />
            <stop offset="1" style={{ stopColor: "var(--md-primary)", stopOpacity: 0 }} />
          </linearGradient>
          <linearGradient id={uid + "-up"} x1="0" x2="0" y1="0" y2="1">
            <stop offset="0" style={{ stopColor: "var(--lagoon-500)", stopOpacity: 0.2 }} />
            <stop offset="1" style={{ stopColor: "var(--lagoon-500)", stopOpacity: 0 }} />
          </linearGradient>
        </defs>
        {[0, 1, 2, 3, 4].map((k) => {
          const v = (g.max * k) / 4;
          return (
            <g key={k}>
              <line x1={PAD.l} x2={W - PAD.r} y1={g.y(v)} y2={g.y(v)} stroke="var(--ink-100)" strokeDasharray={k === 0 ? undefined : "4 4"} />
              <text x={PAD.l - 10} y={g.y(v) + 4} textAnchor="end" className="fill-[var(--ink-500)] text-[11px]">
                {k === 0 ? "0" : bytes(v)}
              </text>
            </g>
          );
        })}
        {Array.from({ length: ticks }, (_, k) => {
          const i = ticks === 1 ? 0 : Math.round((k * (g.n - 1)) / (ticks - 1));
          const p = points[i]!;
          return (
            <text key={p.t} x={g.x(i)} y={H - 5} textAnchor={i === 0 ? "start" : i === g.n - 1 ? "end" : "middle"} className="fill-[var(--ink-500)] text-[11px]">
              {range === "24h" ? time(p.t) : dateShort(p.t)}
            </text>
          );
        })}
        {g.n > 1 ? (
          <>
            <path d={`${g.down} L${g.x(g.n - 1)},${g.base} L${g.x(0)},${g.base} Z`} fill={`url(#${uid}-down)`} />
            <path d={`${g.up} L${g.x(g.n - 1)},${g.base} L${g.x(0)},${g.base} Z`} fill={`url(#${uid}-up)`} />
            <path d={g.down} fill="none" stroke="var(--md-primary)" strokeWidth={3.5} strokeLinecap="round" />
            <path d={g.up} fill="none" stroke="var(--lagoon-500)" strokeWidth={3} strokeLinecap="round" />
          </>
        ) : null}
        {hp && hover !== null ? (
          <g>
            <line x1={g.x(hover)} x2={g.x(hover)} y1={PAD.t} y2={g.base} stroke="var(--ink-300)" strokeDasharray="3 3" />
            <circle cx={g.x(hover)} cy={g.y(hp.down)} r={4.5} fill="var(--surface-solid)" stroke="var(--md-primary)" strokeWidth={2} />
            <circle cx={g.x(hover)} cy={g.y(hp.up)} r={4} fill="var(--surface-solid)" stroke="var(--lagoon-500)" strokeWidth={2} />
          </g>
        ) : null}
        <rect x={PAD.l} y={0} width={W - PAD.l - PAD.r} height={H} fill="transparent" onPointerDown={onMove} onPointerMove={onMove} onPointerLeave={() => setHover(null)} />
      </svg>
      {hp && hover !== null ? (
        <div
          className="glass-strong pointer-events-none absolute rounded-xl px-3 py-2 text-xs leading-5"
          style={{ left: Math.min(Math.max(g.x(hover) - 80, 0), W - 166), top: Math.max(0, g.y(hp.down) - 80), minWidth: 160 }}
        >
          <b className="font-semibold">{label(hp.t)}</b>
          <div className="flex justify-between gap-3">
            <span>{t("chart.down")}</span>
            <span className="num">{bytes(hp.down)}</span>
          </div>
          <div className="flex justify-between gap-3">
            <span>{t("chart.up")}</span>
            <span className="num">{bytes(hp.up)}</span>
          </div>
        </div>
      ) : null}
    </div>
  );
}
