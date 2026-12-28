import { useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { T } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import ChartCard from "../components/ChartCard";
import Select from "../components/Select";
import CopyButton from "../components/CopyButton";
import SurveyFigures from "../components/SurveyFigures";
import SlotsCard from "../components/SlotsCard";
import LockCard from "../components/LockCard";
import SurveyPreferences from "../components/SurveyPreferences";
import { useFocusMeetup, useViewer } from "../lib/app";
import { useWords } from "../lib/words";
import { indexById, type Meetup, type Venue } from "../lib/meetup";
import { lockMeetup, useSurveyResults, type SurveyResults } from "../lib/survey-results";
import { BTN } from "../lib/tone";

/** The organizer's reading of the survey: who is free when, where and for how much, and the button that locks the time and café. */
export default function Survey() {
  usePageMeta("pages.survey.title", "pages.survey.description");
  const { meetup, meetups, choose, error } = useFocusMeetup(["surveying", "locked"]);
  const w = useWords("pages.survey");
  const [params, setParams] = useSearchParams();
  const asked = params.has("m");
  // A ?m= the server answers 404 for behaves as if it were absent (SURV-006.7).
  const dropAsked = () => setParams({}, { replace: true });
  return (
    <AppShell>
      <PageTitle k="pages.survey.title" testid="survey-title">
        {meetup && <Select value={meetup.id} onChange={choose} aria-label={w("pick")} className="w-64 max-w-full" options={meetups.map((m) => ({ value: m.id, label: m.name }))} />}
      </PageTitle>
      {meetup ? <SurveyBody key={meetup.id} meetup={meetup} onMissing={asked ? dropAsked : undefined} /> : error ? <LoadFailed /> : <NoMeetup />}
    </AppShell>
  );
}

function NoMeetup() {
  return <section><ChartCard title={<T k="pages.survey.empty.title" />}><p className="text-body"><T k="pages.survey.empty.line" /></p></ChartCard></section>;
}

function LoadFailed() {
  return <p role="alert" data-testid="survey-error" className="mb-4 text-body font-semibold text-danger-text"><T k="pages.survey.error" /></p>;
}

function NoAnswers({ meetup }: { meetup: Meetup }) {
  return (
    <section>
      <ChartCard title={<T k="pages.survey.empty.title" />}>
        <p className="mb-3 max-w-[60ch] text-body"><T k="pages.survey.empty.noAnswers" /></p>
        <CopyButton value={`${window.location.origin}/join/${meetup.invite_code}`} className={BTN} />
      </ChartCard>
    </section>
  );
}

function SurveyBody({ meetup, onMissing }: { meetup: Meetup; onMissing?: () => void }) {
  const { status, results, reload } = useSurveyResults(meetup.id);
  useEffect(() => {
    if (status === "missing") onMissing?.();
  }, [status, onMissing]);
  if (status === "loading") return null;
  // A meetup the person reads but does not organise answers 403: "nothing to read". A 404 with no ?m= to drop is the same.
  if (status === "forbidden") return <NoMeetup />;
  if (status === "missing") return onMissing ? null : <NoMeetup />;
  if (!results) return <LoadFailed />;
  if (results.responses === 0) return <NoAnswers meetup={meetup} />;
  return <SurveyReady meetup={meetup} results={results} reload={reload} />;
}

function SurveyReady({ meetup, results, reload }: { meetup: Meetup; results: SurveyResults; reload: () => void }) {
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const viewer = useViewer();
  const [slot, setSlot] = useState(meetup.chosen_slot ?? "");
  const [venue, setVenue] = useState(meetup.venue ?? "");
  const [lockFailed, setLockFailed] = useState(false);
  const venueBy = indexById(venues);
  const ids = (meetup.venue_options?.length ? meetup.venue_options : venues.map((v) => v.id)).filter((id) => venueBy[id]);
  const slotValue = slot;
  const venueValue = venue || ids[0] || "";
  const isOrganizer = meetup.organizer === viewer?.memberId || viewer?.role === "admin";
  const lockIn = async () => {
    try {
      await lockMeetup(meetup.id, slotValue, venueValue);
      setLockFailed(false);
      reload();
    } catch {
      setLockFailed(true);
    }
  };
  return (
    <>
      {lockFailed && <LoadFailed />}
      <SurveyFigures results={results} />
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <SlotsCard slots={results.slots} value={slotValue} onChange={setSlot}
          disabled={Boolean(meetup.chosen_slot) || !isOrganizer} menuTo={`/meetups/${meetup.id}`} />
        <LockCard meetup={meetup} slot={slotValue} venue={venueValue} onVenue={setVenue} isOrganizer={isOrganizer} onLock={() => void lockIn()}
          venueName={venueBy[meetup.venue ?? ""]?.name ?? ""} options={ids.map((id) => ({ value: id, label: `${venueBy[id].name} · ${venueBy[id].area}` }))} />
      </section>
      <SurveyPreferences results={results} />
    </>
  );
}
