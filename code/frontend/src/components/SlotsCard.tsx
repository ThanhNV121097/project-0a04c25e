import type { CSSProperties } from "react";
import { T } from "../editable";
import ChartCard from "./ChartCard";
import { useSeen } from "../lib/app";
import { formatDate, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import type { SlotResult } from "../lib/survey-results";
import { FOCUS } from "../lib/tone";

// Two-digit hour so 00:30 never reads 0:30 (SURV-008 AC-4's midnight case).
const clock = (s: string) => formatTime(s).replace(/^(\d):/, "0$1:");

export const when = (s: string) => `${formatDate(s, "long")}, ${clock(s)}`;

/**
 * The survey's answer to "when": each proposed slot with a bar of how many
 * people are free, their names, and a radio to choose it. The busiest is
 * marked best fit. Only the organizer can choose, and not after it is locked.
 */
export default function SlotsCard({ slots, value, onChange, disabled, menuTo }: {
  slots: readonly SlotResult[];
  value: string;
  onChange: (slot: string) => void;
  disabled: boolean;
  menuTo: string;
}) {
  const [ref, seen] = useSeen<HTMLFieldSetElement>();
  const w = useWords("pages.survey");
  return (
    <ChartCard title={<T k="pages.survey.slots.title" />} className="xl:col-span-8" menu={[{ label: w("menu.meetup"), to: menuTo }]}>
      <fieldset ref={ref} data-play={seen ? "" : undefined} disabled={disabled}>
        <legend className="mb-3 max-w-[60ch] text-body"><T k="pages.survey.slots.line" /></legend>
        <ul className="space-y-3">
          {slots.map((t, i) => (
            <li key={t.slot} data-testid={`slot-${t.slot}`}>
              <label className={`flex cursor-pointer items-start gap-3 rounded border border-line p-3 has-[:checked]:border-accent has-[:checked]:bg-accent-soft has-[:disabled]:cursor-default ${FOCUS}`}>
                <input type="radio" name="slot" value={t.slot} checked={value === t.slot} onChange={() => onChange(t.slot)} className="mt-1 h-4 w-4 accent-accent" />
                <span className="min-w-0 flex-1">
                  <span className="flex flex-wrap items-baseline justify-between gap-2">
                    <span className="text-body font-bold tabular-nums text-ink">
                      {when(t.slot)}
                      {t.is_best_fit && <span className="ml-2 rounded-sm bg-success/15 px-2 py-0.5 text-fine font-bold uppercase tracking-wider text-success-text"><T k="pages.survey.slots.best" /></span>}
                    </span>
                    <span className="shrink-0 text-body font-semibold tabular-nums">{t.free} / {t.people}</span>
                  </span>
                  <span className="mt-2 block h-3 overflow-hidden rounded-pill bg-accent-soft">
                    <span className="chart-grow block h-full rounded-pill bg-accent" style={{ width: `${t.people ? Math.round((100 * t.free) / t.people) : 0}%`, "--i": i } as CSSProperties} />
                  </span>
                  <span className="mt-1 block break-words text-caption text-ink">{t.names.join(", ") || w("slots.nobody")}</span>
                </span>
              </label>
            </li>
          ))}
        </ul>
      </fieldset>
    </ChartCard>
  );
}
