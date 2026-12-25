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
export default function SwatchCards({ items }: { items: readonly Swatch[] }) {
  return (
    <Grid count={items.length} max={2} phone={2} className="gap-4">
      {items.map((s) => (
        <Link key={s.key} to={s.to} data-testid={`swatch-${s.key}`}
          className={`block min-w-0 rounded px-5 py-4 shadow-md transition-transform hover:-translate-y-0.5 ${TONES[s.tone].bg} ${TONES[s.tone].ink}`}>
          <span className="block text-h3 font-bold">{s.name}</span>
          <span className="mt-0.5 block text-fine">{s.code}</span>
        </Link>
      ))}
    </Grid>
  );
}
