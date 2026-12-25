import { useId } from "react";
import { TONES } from "../lib/tone";
import { useSeen } from "../lib/app";
import type { Tone } from "../lib/meetup";

export interface Slice {
  key: string;
  label: string;
  value: number;
  tone: Tone;
}

const STROKE: Record<Tone, string> = {
  accent: "stroke-accent", success: "stroke-success", info: "stroke-info",
  warning: "stroke-warning", danger: "stroke-danger", secondary: "stroke-secondary",
};

/**
 * A ring in the status colours with its legend underneath. It sweeps round once
 * when seen, through a mask that draws clockwise from twelve o'clock.
 */
export default function RingChart({ slices, label }: { slices: readonly Slice[]; label: string }) {
  const [ref, seen] = useSeen<HTMLDivElement>();
  const id = useId().replace(/:/g, "");
  const total = slices.reduce((s, x) => s + x.value, 0);
  let at = 0;
  const segments = slices.map((s) => {
    const len = total ? (s.value / total) * 100 : 0;
    const seg = { s, len, from: at };
    at += len;
    return seg;
  });
  return (
    <div ref={ref} data-play={seen ? "" : undefined}>
      <svg viewBox="0 0 200 200" role="img" aria-label={label} className="mx-auto h-auto w-full max-w-60">
        <defs>
          <mask id={id}>
            <circle cx={100} cy={100} r={70} pathLength={1} strokeDasharray={1} strokeWidth={36} transform="rotate(-90 100 100)" className="chart-draw fill-none stroke-surface" />
          </mask>
        </defs>
        <circle cx={100} cy={100} r={70} strokeWidth={30} className="fill-none stroke-line" />
        <g mask={`url(#${id})`}>
          {segments.filter((g) => g.len > 0).map((g) => (
            <circle key={g.s.key} cx={100} cy={100} r={70} pathLength={100} strokeWidth={30} strokeDasharray={`${g.len} ${100 - g.len}`} strokeDashoffset={-g.from}
              transform="rotate(-90 100 100)" className={`fill-none ${STROKE[g.s.tone]}`} />
          ))}
        </g>
      </svg>
      <ul className="mt-4 flex flex-wrap justify-center gap-x-4 gap-y-1 text-body">
        {slices.map((s) => (
          <li key={s.key} className="flex items-center gap-1.5">
            <span aria-hidden="true" className={`h-2.5 w-2.5 rounded-pill ${TONES[s.tone].bg}`} />
            {s.label}
            <span className="font-bold tabular-nums">{s.value}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
