import { T } from "../editable";
import ChartCard from "./ChartCard";
import Select from "./Select";
import Icon from "./Icon";
import { when } from "./SlotsCard";
import { useWords } from "../lib/words";
import { fill, type Meetup } from "../lib/meetup";
import { BTN } from "../lib/tone";

function Banner({ meetup, venueName }: { meetup: Meetup; venueName: string }) {
  const w = useWords("pages.survey");
  return (
    <p data-testid="locked-banner" className="mb-4 flex gap-2 rounded border border-success bg-success/10 p-3 text-body font-semibold text-success-text">
      <Icon name="lock" size={16} className="mt-1" />
      <span>{fill(w("lock.locked"), { when: when(meetup.chosen_slot ?? ""), venue: venueName })}</span>
    </p>
  );
}

/** The decision: the chosen time, the café to pick from the ones proposed, and the button that locks both. */
export default function LockCard({ meetup, slot, venue, onVenue, options, isOrganizer, onLock, venueName }: {
  meetup: Meetup;
  slot: string;
  venue: string;
  onVenue: (id: string) => void;
  options: readonly { value: string; label: string }[];
  isOrganizer: boolean;
  onLock: () => void;
  venueName: string;
}) {
  const w = useWords("pages.survey");
  const locked = Boolean(meetup.chosen_slot);
  return (
    <ChartCard title={<T k="pages.survey.lock.title" />} className="xl:col-span-4">
      {locked && <Banner meetup={meetup} venueName={venueName} />}
      <p className="mb-1 text-fine font-bold uppercase tracking-wider text-ink-soft"><T k="pages.survey.lock.time" /></p>
      <p className="mb-4 text-body font-semibold tabular-nums text-ink">{slot ? when(slot) : "—"}</p>
      <p className="mb-1 text-fine font-bold uppercase tracking-wider text-ink-soft"><T k="pages.survey.lock.venue" /></p>
      <Select value={venue} onChange={onVenue} aria-label={w("lock.venue")} className={locked || !isOrganizer ? "pointer-events-none opacity-60" : ""} options={options} />
      {isOrganizer ? (
        <button type="button" onClick={onLock} disabled={locked || !slot} data-testid="lock-in" className={`${BTN} mt-5 w-full`}>
          <Icon name="lock" size={16} /><T k={locked ? "pages.survey.lock.done" : "pages.survey.lock.button"} />
        </button>
      ) : (
        <p className="mt-4 text-caption text-ink-soft"><T k="pages.survey.lock.notYours" /></p>
      )}
      <p className="mt-3 text-caption text-ink-soft"><T k="pages.survey.lock.then" /></p>
    </ChartCard>
  );
}
