import { T } from "../editable";
import { stageOf, type Stage } from "../lib/meetup";
import { TONES } from "../lib/tone";

/** A meetup's stage as a word in its status colour, never a colour alone. */
export default function StatusBadge({ stage }: { stage: Stage }) {
  const s = stageOf(stage);
  return (
    <span className={`inline-flex items-center gap-1.5 whitespace-nowrap rounded-sm px-2 py-0.5 text-fine font-bold uppercase tracking-wider ${TONES[s.tone].badge}`}>
      <span aria-hidden="true" className={`h-1.5 w-1.5 rounded-pill ${TONES[s.tone].bg}`} />
      <T k={`app.stage.${s.key}`} />
    </span>
  );
}
