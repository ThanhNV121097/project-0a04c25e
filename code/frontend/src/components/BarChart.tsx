import type { CSSProperties } from "react";
import { useSeen } from "../lib/app";
import type { Point } from "../lib/stats";

/** Vertical bars with their counts on top; the tallest is in the accent, the rest softer. They rise once when seen. */
export default function BarChart({ points, label }: { points: readonly Point[]; label: string }) {
  const [ref, seen] = useSeen<HTMLDivElement>();
  const max = Math.max(1, ...points.map((p) => p.value));
  return (
    <div ref={ref} data-play={seen ? "" : undefined} role="img" aria-label={label}>
      <div className="flex h-56 items-end gap-2 border-b border-line sm:gap-4">
        {points.map((p, i) => (
          <div key={p.label} className="flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-1">
            <span className="text-body font-bold tabular-nums text-ink">{p.value}</span>
            <div className={`chart-rise w-full rounded-t-sm ${p.value === max ? "bg-accent" : "bg-accent/55"}`} style={{ height: `${(p.value / max) * 80}%`, "--i": i } as CSSProperties} />
          </div>
        ))}
      </div>
      <div className="mt-2 flex gap-2 sm:gap-4">
        {points.map((p) => (
          <span key={p.label} className="min-w-0 flex-1 text-center text-caption text-ink-soft tabular-nums">{p.label}</span>
        ))}
      </div>
    </div>
  );
}
