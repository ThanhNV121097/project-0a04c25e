import type { CSSProperties, ReactNode } from "react";
import { Link } from "react-router-dom";
import { TONES } from "../lib/tone";
import { useSeen } from "../lib/app";
import type { Tone } from "../lib/meetup";

export interface ProgressRow {
  key: string;
  label: ReactNode;
  /** 0–100 */
  value: number;
  /** Written at the right; the percentage when not given. */
  text?: ReactNode;
  tone: Tone;
  to?: string;
}

/**
 * PROGRESS ROWS: a label and a figure on one line over a thin rounded bar, each
 * bar in its own status colour. The bars grow once, when seen.
 */
export default function ProgressRows({ rows }: { rows: readonly ProgressRow[] }) {
  const [ref, seen] = useSeen<HTMLUListElement>();
  return (
    <ul ref={ref} data-play={seen ? "" : undefined} className="space-y-4">
      {rows.map((r, i) => (
        <li key={r.key}>
          <div className="mb-1 flex items-baseline justify-between gap-3 text-body font-semibold text-ink">
            <span className="min-w-0 break-words">{r.to ? <Link to={r.to} className="hover:underline">{r.label}</Link> : r.label}</span>
            <span className="shrink-0 tabular-nums">{r.text ?? `${r.value}%`}</span>
          </div>
          <div className="h-3 overflow-hidden rounded-pill bg-accent-soft" role="presentation">
            <div className={`chart-grow h-full rounded-pill ${TONES[r.tone].bg}`} style={{ width: `${Math.min(100, Math.max(0, r.value))}%`, "--i": i } as CSSProperties} />
          </div>
        </li>
      ))}
    </ul>
  );
}
