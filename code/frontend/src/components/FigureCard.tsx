import type { ReactNode } from "react";
import Icon, { type IconName } from "./Icon";
import { TONES } from "../lib/tone";
import type { Tone } from "../lib/meetup";

/**
 * FIGURE CARD WITH COLOURED EDGE: a white card with a 4px left edge in one of
 * the status colours, a tiny capital label in that colour, a bold figure and a
 * grey icon at the right. `bar` draws the template's inline progress line.
 */
export default function FigureCard({ label, tone, icon, children, sub, bar, count = false }: {
  label: ReactNode;
  tone: Tone;
  icon: IconName;
  children: ReactNode;
  sub?: ReactNode;
  /** 0–100 */
  bar?: number;
  /** The figure is a plain number that counts up when seen. */
  count?: boolean;
}) {
  const t = TONES[tone];
  return (
    <div data-tilt className={`flex min-w-0 items-center justify-between gap-3 rounded border-l-4 bg-surface px-6 py-5 shadow-md ${t.edge}`}>
      <div className="min-w-0 flex-1">
        <p className={`break-words text-fine font-bold uppercase tracking-wider ${t.text}`}>{label}</p>
        <p className="mt-1 flex min-w-0 items-center gap-3 text-figure font-bold text-ink">
          <span data-count={count ? "" : undefined} className="min-w-0 break-words tabular-nums">{children}</span>
          {bar !== undefined && (
            <span aria-hidden="true" className="h-2 min-w-12 flex-1 overflow-hidden rounded-pill bg-accent-soft">
              <span className={`block h-full rounded-pill ${t.bg}`} style={{ width: `${Math.min(100, Math.max(0, bar))}%` }} />
            </span>
          )}
        </p>
        {sub && <p className="mt-1 break-words text-caption text-ink-soft">{sub}</p>}
      </div>
      <Icon name={icon} size={32} className="text-ink-soft/35" />
    </div>
  );
}
