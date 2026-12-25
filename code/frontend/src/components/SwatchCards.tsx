import { Link } from "react-router-dom";
import Grid from "./Grid";
import { TONES } from "../lib/tone";
import type { Tone } from "../lib/meetup";

export interface Swatch {
  key: string;
  name: string;
  /** The small line under the name. */
  code: string;
  tone: Tone;
  to: string;
}

/**
 * COLOUR SWATCH CARDS: solid cards in the status colours with a name and a
 * small code. Here they are the legend of the meetup stages, and each one is
 * the filter that opens the meetup list on that stage.
 */
export default function SwatchCards({ items, max = 2, active }: { items: readonly Swatch[]; max?: 2 | 3 | 4 | 5 | 6; active?: string }) {
  return (
    <Grid count={items.length} max={max} phone={2} className="gap-4">
      {items.map((s) => (
        <Link key={s.key} to={s.to} data-testid={`swatch-${s.key}`} aria-current={active === s.key ? "true" : undefined}
          className={`block min-w-0 rounded px-5 py-4 shadow-md transition-transform hover:-translate-y-0.5 aria-[current=true]:outline-2 aria-[current=true]:outline-offset-2 aria-[current=true]:outline-ink ${TONES[s.tone].swatch} ${TONES[s.tone].ink}`}>
          <span className="block text-h3 font-bold">{s.name}</span>
          <span className="mt-0.5 block text-fine">{s.code}</span>
        </Link>
      ))}
    </Grid>
  );
}
