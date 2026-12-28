import { Link, useParams } from "react-router-dom";
import { T } from "../editable";
import { useCollection, useRecord } from "../data";
import { useRecordMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import ChartCard from "../components/ChartCard";
import StatusBadge from "../components/StatusBadge";
import MeetupFigures from "../components/MeetupFigures";
import MeetupJourney from "../components/MeetupJourney";
import MeetupDetails from "../components/MeetupDetails";
import MeetupPeople from "../components/MeetupPeople";
import RemindersCard from "../components/RemindersCard";
import CopyButton from "../components/CopyButton";
import AfterLaunch from "../components/AfterLaunch";
import Icon from "../components/Icon";
import { buildIcs, downloadIcs } from "../lib/ics";
import { indexById, type Meetup, type Venue } from "../lib/meetup";
import { BTN, BTN_OUTLINE } from "../lib/tone";

const NEXT_TO = { surveying: "/survey", locked: "/drinks", ordering: "/drinks", split: "/bill", settled: "/bill" } as const;

function Missing() {
  return (
    <AppShell>
      <PageTitle k="pages.meetup.missing" />
      <section>
        <ChartCard title={<T k="pages.meetup.missingCard" />}>
          <p className="mb-3 text-body"><T k="pages.meetup.missingLine" /></p>
          <Link to="/meetups" className={BTN}><Icon name="back" size={16} /><T k="pages.meetup.all" /></Link>
        </ChartCard>
      </section>
    </AppShell>
  );
}

/** One meetup: its facts, how far along it is, the invite link, who is coming, the calendar and the reminders. */
export default function MeetupDetail() {
  const { id } = useParams();
  const { item: m } = useRecord<Meetup>("meetups", id);
  useRecordMeta(m ? { name: m.name, description: m.description } : null);
  return m ? <Found m={m} /> : <Missing />;
}

function Found({ m }: { m: Meetup }) {
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const venueBy = indexById(venues);
  const named: Venue | undefined = m.venue && m.venue_name ? { id: m.venue, name: m.venue_name, area: m.venue_area ?? "", kind: "", notes: "" } : undefined;
  const venue = venueBy[m.venue ?? ""] ?? named;
  const slot = m.chosen_slot ?? "";
  const link = `/join/${m.invite_code}`;
  const step = m.status === "ordering" && m.orders_locked ? "split" : m.status;
  const proposed = (m.venue_options ?? []).map((v) => venueBy[v]?.name).filter(Boolean).join(", ");
  const addToCalendar = () => downloadIcs(m.name, buildIcs({ uid: m.id, title: m.name, start: slot, location: venue ? `${venue.name}, ${venue.area}` : undefined, description: m.description }));

  return (
    <AppShell>
      <PageTitle title={<span className="flex flex-wrap items-center gap-3">{m.name}<StatusBadge stage={m.status} /></span>} testid="meetup-title">
        <Link to={`${NEXT_TO[step]}?m=${m.id}`} data-magnetic className={BTN} data-testid="next-step"><Icon name="arrow" size={16} /><T k={`pages.meetup.next.${step}`} /></Link>
        <button type="button" onClick={addToCalendar} disabled={!slot} className={BTN_OUTLINE} data-testid="add-to-calendar"><Icon name="date" size={16} /><T k="pages.meetup.addToCalendar" /></button>
      </PageTitle>
      <MeetupFigures meetup={m} venueName={venue?.name ?? ""} />
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <div className="min-w-0 space-y-6 xl:col-span-7">
          <MeetupJourney meetup={m} />
          <MeetupDetails meetup={m} organizer={m.organizer_name ?? ""} venue={venue} proposed={proposed} />
        </div>
        <div className="min-w-0 space-y-6 xl:col-span-5">
          <ChartCard title={<T k="pages.meetup.invite.title" />}>
            <p className="mb-3 max-w-[48ch] text-body"><T k="pages.meetup.invite.line" /></p>
            <code data-testid="invite-link" className="block break-all rounded-sm border border-line bg-ground px-3 py-2 text-body text-ink">{link}</code>
            <div className="mt-3 flex flex-wrap gap-2">
              <CopyButton value={`${window.location.origin}${link}`} testid="copy-invite" />
              <Link to={link} className={BTN_OUTLINE}><Icon name="external" size={16} /><T k="pages.meetup.invite.open" /></Link>
            </div>
          </ChartCard>
          <MeetupPeople meetup={m} />
        </div>
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
        <ChartCard title={<T k="pages.meetup.calendar.title" />}>
          <p className="mb-4 max-w-[60ch] text-body"><T k="pages.meetup.calendar.line" /></p>
          <AfterLaunch className="pt-9"><button type="button" className={BTN_OUTLINE}><Icon name="date" size={16} /><T k="pages.meetup.calendar.google" /></button></AfterLaunch>
        </ChartCard>
        <RemindersCard meetup={m} />
      </section>
    </AppShell>
  );
}
