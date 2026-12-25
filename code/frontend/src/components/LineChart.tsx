import { useSeen } from "../lib/app";
import type { Point } from "../lib/stats";

/** The top of a scale that ends on a round number: 916.000 → 1.000.000. */
export function niceMax(v: number): number {
  const p = Math.pow(10, Math.floor(Math.log10(Math.max(v, 1))));
  const n = v / p;
  const m = n <= 1 ? 1 : n <= 2 ? 2 : n <= 2.5 ? 2.5 : n <= 5 ? 5 : 10;
  return m * p;
}

/**
 * An area-and-line chart. The line draws itself left to right the first time it
 * is seen (index.css, only on a site that moves); otherwise it is drawn whole.
 */
export default function LineChart({ points, format, label }: { points: readonly Point[]; format: (n: number) => string; label: string }) {
  const [ref, seen] = useSeen<HTMLDivElement>();
  const W = 640;
  const H = 300;
  const L = 96;
  const R = 16;
  const T = 14;
  const B = 34;
  const top = niceMax(Math.max(1, ...points.map((p) => p.value)));
  const x = (i: number) => L + (points.length < 2 ? (W - L - R) / 2 : (i * (W - L - R)) / (points.length - 1));
  const y = (v: number) => T + (H - T - B) * (1 - v / top);
  const line = points.map((p, i) => `${i ? "L" : "M"}${x(i).toFixed(1)} ${y(p.value).toFixed(1)}`).join(" ");
  const area = points.length ? `${line} L${x(points.length - 1).toFixed(1)} ${H - B} L${x(0).toFixed(1)} ${H - B} Z` : "";
  const skip = points.length > 12 ? 2 : 1;
  return (
    <div ref={ref} data-play={seen ? "" : undefined}>
      <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={label} className="h-auto w-full">
        {[0, 1, 2, 3, 4].map((i) => {
          const t = (top * i) / 4;
          return (
            <g key={i}>
              <line x1={L} x2={W - R} y1={y(t)} y2={y(t)} className="stroke-line" strokeWidth={1} />
              <text x={L - 10} y={y(t) + 4} textAnchor="end" className="fill-ink-soft text-fine">{format(t)}</text>
            </g>
          );
        })}
        <path d={area} className="chart-fade fill-accent/10" />
        <path d={line} pathLength={1} strokeDasharray={1} className="chart-draw fill-none stroke-accent" strokeWidth={2.5} strokeLinecap="round" strokeLinejoin="round" />
        {points.map((p, i) => (
          <g key={`${p.label}-${i}`} className="chart-fade">
            <circle cx={x(i)} cy={y(p.value)} r={4} className="fill-surface stroke-accent" strokeWidth={2}>
              <title>{`${p.label}: ${format(p.value)}`}</title>
            </circle>
            {i % skip === 0 && <text x={x(i)} y={H - 10} textAnchor="middle" className="fill-ink-soft text-fine">{p.label}</text>}
          </g>
        ))}
      </svg>
    </div>
  );
}
