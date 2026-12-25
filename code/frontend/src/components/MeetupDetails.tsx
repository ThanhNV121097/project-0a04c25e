import { T } from "../editable";
import ChartCard from "./ChartCard";
import SpecList from "./SpecList";
import { formatDate, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import type { Meetup, Venue } from "../lib/meetup";

/** The meetup's description and what is fixed about it, as a short table. */
export default function MeetupDetails({ meetup, organizer, venue, proposed }: { meetup: Meetup; organizer: string; venue?: Venue; proposed: string }) {
  const w = useWords("pages.meetup");
  return (
    <ChartCard title={<T k="pages.meetup.details.title" />}>
      {meetup.description && <p className="mb-4 max-w-[60ch] text-body">{meetup.description}</p>}
      <SpecList items={[
        [w("details.organizer"), organizer],
        [w("details.venue"), venue ? `${venue.name}, ${venue.area}` : proposed || w("fig.noVenue")],
        [w("details.slots"), meetup.slots.map((s) => `${formatDate(s, "medium")} ${formatTime(s)}`).join(" · ")],
        [w("details.zone"), w("details.zoneValue")],
      ]} />
    </ChartCard>
  );
}
