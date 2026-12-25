import { useEffect, useState, type RefObject } from "react";
import { useSeen } from "../lib/app";
import type { Point } from "../lib/stats";

/** The top of a scale that ends on a round number: 916.000 → 1.000.000. */
export function niceMax(v: number): number {
  const p = Math.pow(10, Math.floor(Math.log10(Math.max(v, 1))));
  const n = v / p;
  const m = n <= 1 ? 1 : n <= 2 ? 2 : n <= 2.5 ? 2.5 : n <= 5 ? 5 : 10;
  return m * p;
}

/** The element's own width in pixels, kept up to date, so the chart is drawn at the size it is shown. */
function useWidth(ref: RefObject<HTMLElement | null>, fallback: number): number {
  const [width, setWidth] = useState(fallback);
  useEffect(() => {
    const el = ref.current;
    if (!el || typeof ResizeObserver === "undefined") return undefined;
    const ro = new ResizeObserver(() => {
      const w = Math.round(el.getBoundingClientRect().width);
      if (w > 0) setWidth(w);
    });
    ro.observe(el);
    return () => { ro.disconnect(); };
  }, [ref]);
  return width;
}

/**
 * An area-and-line chart. It is drawn in the pixels it is shown in — never a
 * wide drawing shrunk to a phone, whose labels would shrink with it — so the
 * axis text is always the page's caption size. The line draws itself left to
 * right the first time it is seen (index.css, only on a site that moves).
 */
export default function LineChart({ points, format, label }: { points: readonly Point[]; format: (n: number) => string; label: string }) {
  const [ref, seen] = useSeen<HTMLDivElement>();
  const W = useWidth(ref, 640);
  const H = W < 480 ? 240 : 300;
  const R = 16;
  const T = 14;
  const B = 34;
  const top = niceMax(Math.max(1, ...points.map((p) => p.value)));
  const ticks = [0, 1, 2, 3, 4].map((i) => (top * i) / 4);
  const L = Math.ceil(Math.max(...ticks.map((t) => format(t).length)) * 6.8) + 18;
  const x = (i: number) => L + (points.length < 2 ? (W - L - R) / 2 : (i * (W - L - R)) / (points.length - 1));
  const y = (v: number) => T + (H - T - B) * (1 - v / top);
  const line = points.map((p, i) => `${i ? "L" : "M"}${x(i).toFixed(1)} ${y(p.value).toFixed(1)}`).join(" ");
  const area = points.length ? `${line} L${x(points.length - 1).toFixed(1)} ${H - B} L${x(0).toFixed(1)} ${H - B} Z` : "";
  const gap = points.length < 2 ? Infinity : (W - L - R) / (points.length - 1);
  const skip = Math.max(1, Math.ceil(44 / gap));
  return (
    <div ref={ref} data-play={seen ? "" : undefined}>
      <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={label} className="block h-auto w-full">
        {ticks.map((t, i) => (
          <g key={i}>
            <line x1={L} x2={W - R} y1={y(t)} y2={y(t)} className="stroke-line" strokeWidth={1} />
            <text x={L - 10} y={y(t) + 4} textAnchor="end" className="fill-ink-soft text-caption">{format(t)}</text>
          </g>
        ))}
        <path d={area} className="chart-fade fill-accent/10" />
        <path d={line} pathLength={1} strokeDasharray={1} className="chart-draw fill-none stroke-accent" strokeWidth={2.5} strokeLinecap="round" strokeLinejoin="round" />
        {points.map((p, i) => (
          <g key={`${p.label}-${i}`} className="chart-fade">
            <circle cx={x(i)} cy={y(p.value)} r={4} className="fill-surface stroke-accent" strokeWidth={2}>
              <title>{`${p.label}: ${format(p.value)}`}</title>
            </circle>
            {i % skip === 0 && <text x={x(i)} y={H - 10} textAnchor="middle" className="fill-ink-soft text-caption">{p.label}</text>}
          </g>
        ))}
      </svg>
    </div>
  );
}
