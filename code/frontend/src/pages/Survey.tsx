import { useState, type CSSProperties } from "react";
import { T } from "../editable";
import { saveRecord, useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import FigureCard from "../components/FigureCard";
import ChartCard from "../components/ChartCard";
import RingChart from "../components/RingChart";
import ProgressRows from "../components/ProgressRows";
import Select from "../components/Select";
import Avatar from "../components/Avatar";
import CopyButton from "../components/CopyButton";
import Icon from "../components/Icon";
import { useSeen, useFocusMeetup, useViewer } from "../lib/app";
import { formatDate, formatPrice, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { bestSlot, fill, indexById, tallySlots, type Meetup, type Response, type Tone, type Venue } from "../lib/meetup";
import { BTN, FOCUS } from "../lib/tone";

const AREA_TONES: Tone[] = ["accent", "success", "info", "warning", "danger", "secondary"];

const median = (xs: number[]) => {
  const s = [...xs].sort((a, b) => a - b);
  return s.length ? (s.length % 2 ? s[(s.length - 1) / 2] : Math.round((s[s.length / 2 - 1] + s[s.length / 2]) / 2)) : 0;
};

/** The organizer's reading of the survey: who is free when, where and for how much, and the button that locks the time and café. */
export default function Survey() {
  usePageMeta("pages.survey.title", "pages.survey.description");
  const { meetup, meetups, choose } = useFocusMeetup(["surveying", "locked"]);
  const w = useWords("pages.survey");
  return (
    <AppShell>
      <PageTitle k="pages.survey.title" testid="survey-title">
        {meetup && <Select value={meetup.id} onChange={choose} aria-label={w("pick")} className="w-64 max-w-full" options={meetups.map((m) => ({ value: m.id, label: m.name }))} />}
      </PageTitle>
      {meetup ? <SurveyBody key={meetup.id} meetup={meetup} /> : <section><ChartCard title={<T k="pages.survey.empty.title" />}><p className="text-body"><T k="pages.survey.empty.line" /></p></ChartCard></section>}
    </AppShell>
  );
}

function SurveyBody({ meetup }: { meetup: Meetup }) {
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const viewer = useViewer();
  const w = useWords("pages.survey");
  const a = useWords("app");
  const [ref, seen] = useSeen<HTMLFieldSetElement>();
  const tally = tallySlots(meetup.slots, responses);
  const best = bestSlot(tally);
  const [slot, setSlot] = useState(meetup.chosen_slot ?? "");
  const [venue, setVenue] = useState(meetup.venue ?? "");
  const venueBy = indexById(venues);
  const options = (meetup.venue_options?.length ? meetup.venue_options : venues.map((v) => v.id)).filter((id) => venueBy[id]);
  const slotValue = slot || best?.slot || "";
  const venueValue = venue || options[0] || "";
  const isOrganizer = meetup.organizer === viewer?.memberId;
  const locked = Boolean(meetup.chosen_slot);

  const going = responses.filter((r) => r.rsvp === "going");
  const budgets = responses.map((r) => r.budget).filter((b) => b > 0);
  const areas = new Map<string, number>();
  responses.forEach((r) => r.area && areas.set(r.area, (areas.get(r.area) ?? 0) + 1));
  const areaRows = [...areas.entries()].sort((x, y) => y[1] - x[1]);
  const lockIn = async () => {
    await saveRecord("meetups", { ...meetup, chosen_slot: slotValue, venue: venueValue, date: slotValue.slice(0, 10), status: meetup.status === "surveying" ? "locked" : meetup.status });
  };
  const when = (s: string) => `${formatDate(s, "long")}, ${formatTime(s)}`;
  const band = (lo: number, hi: number) => budgets.filter((b) => b >= lo && b < hi).length;
  const bands = [
    { key: "low", label: fill(w("budget.under"), { n: formatPrice(45000) }), n: band(0, 45000), tone: "info" as const },
    { key: "mid", label: fill(w("budget.between"), { from: formatPrice(45000), to: formatPrice(55000) }), n: band(45000, 55000), tone: "accent" as const },
    { key: "high", label: fill(w("budget.over"), { n: formatPrice(55000) }), n: band(55000, Infinity), tone: "warning" as const },
  ];

  if (responses.length === 0) {
    return (
      <section>
        <ChartCard title={<T k="pages.survey.empty.title" />}>
          <p className="mb-3 max-w-[60ch] text-body"><T k="pages.survey.empty.noAnswers" /></p>
          <CopyButton value={`${window.location.origin}/join/${meetup.invite_code}`} className={BTN} />
        </ChartCard>
      </section>
    );
  }

  return (
    <>
      <section className="grid gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
        <FigureCard label={<T k="pages.survey.fig.answered" />} tone="accent" icon="people" count sub={fill(w("fig.answeredSub"), { n: meetup.invited })}>{responses.length}</FigureCard>
        <FigureCard label={<T k="pages.survey.fig.going" />} tone="success" icon="check" count sub={fill(w("fig.goingSub"), { n: responses.length - going.length })}>{going.length}</FigureCard>
        <FigureCard label={<T k="pages.survey.fig.budget" />} tone="info" icon="wallet" sub={fill(w("fig.budgetSub"), { from: formatPrice(budgets.length ? Math.min(...budgets) : 0), to: formatPrice(budgets.length ? Math.max(...budgets) : 0) })}>{formatPrice(median(budgets))}</FigureCard>
        <FigureCard label={<T k="pages.survey.fig.area" />} tone="warning" icon="address" sub={fill(w("fig.areaSub"), { n: areaRows[0]?.[1] ?? 0 })}>{areaRows[0]?.[0] ?? "—"}</FigureCard>
      </section>

      <section className="mt-6 grid gap-6 xl:grid-cols-12">
        <ChartCard title={<T k="pages.survey.slots.title" />} className="xl:col-span-8" menu={[{ label: w("menu.meetup"), to: `/meetups/${meetup.id}` }]}>
          <fieldset ref={ref} data-play={seen ? "" : undefined} disabled={locked || !isOrganizer}>
            <legend className="mb-3 max-w-[60ch] text-body"><T k="pages.survey.slots.line" /></legend>
            <ul className="space-y-3">
              {tally.map((t, i) => (
                <li key={t.slot} data-testid={`slot-${t.slot}`}>
                  <label className={`flex cursor-pointer items-start gap-3 rounded border border-line p-3 has-[:checked]:border-accent has-[:checked]:bg-accent-soft has-[:disabled]:cursor-default ${FOCUS}`}>
                    <input type="radio" name="slot" value={t.slot} checked={slotValue === t.slot} onChange={() => setSlot(t.slot)} className="mt-1 h-4 w-4 accent-accent" />
                    <span className="min-w-0 flex-1">
                      <span className="flex flex-wrap items-baseline justify-between gap-2">
                        <span className="text-body font-bold text-ink tabular-nums">{when(t.slot)}{best?.slot === t.slot && <span className="ml-2 rounded-sm bg-success/15 px-2 py-0.5 text-fine font-bold uppercase tracking-wider text-success-text"><T k="pages.survey.slots.best" /></span>}</span>
                        <span className="shrink-0 text-body font-semibold tabular-nums">{t.free} / {responses.filter((r) => r.rsvp !== "not_going").length}</span>
                      </span>
                      <span className="mt-2 block h-3 overflow-hidden rounded-pill bg-accent-soft">
                        <span className="chart-grow block h-full rounded-pill bg-accent" style={{ width: `${t.pct}%`, "--i": i } as CSSProperties} />
                      </span>
                      <span className="mt-1 block break-words text-fine text-ink-soft">{t.names.join(", ") || w("slots.nobody")}</span>
                    </span>
                  </label>
                </li>
              ))}
            </ul>
          </fieldset>
        </ChartCard>

        <ChartCard title={<T k="pages.survey.lock.title" />} className="xl:col-span-4">
          {locked && (
            <p data-testid="locked-banner" className="mb-4 flex gap-2 rounded border border-success bg-success/10 p-3 text-body font-semibold text-success-text">
              <Icon name="lock" size={16} className="mt-1" />
              <span>{fill(w("lock.locked"), { when: when(meetup.chosen_slot ?? ""), venue: venueBy[meetup.venue ?? ""]?.name ?? w("lock.noVenue") })}</span>
            </p>
          )}
          <p className="mb-1 text-fine font-bold uppercase tracking-wider text-ink-soft"><T k="pages.survey.lock.time" /></p>
          <p className="mb-4 text-body font-semibold text-ink tabular-nums">{slotValue ? when(slotValue) : "—"}</p>
          <p className="mb-1 text-fine font-bold uppercase tracking-wider text-ink-soft"><T k="pages.survey.lock.venue" /></p>
          <Select value={venueValue} onChange={setVenue} aria-label={w("lock.venue")} className={locked || !isOrganizer ? "pointer-events-none opacity-60" : ""}
            options={options.map((id) => ({ value: id, label: `${venueBy[id].name} · ${venueBy[id].area}` }))} />
          {isOrganizer ? (
            <button type="button" onClick={lockIn} disabled={locked || !slotValue} data-testid="lock-in" className={`${BTN} mt-5 w-full`}>
              <Icon name="lock" size={16} /><T k={locked ? "pages.survey.lock.done" : "pages.survey.lock.button"} />
            </button>
          ) : (
            <p className="mt-4 text-fine text-ink-soft"><T k="pages.survey.lock.notYours" /></p>
          )}
          <p className="mt-3 text-fine text-ink-soft"><T k="pages.survey.lock.then" /></p>
        </ChartCard>
      </section>

      <section className="mt-6 grid gap-6 lg:grid-cols-12">
        <ChartCard title={<T k="pages.survey.areas.title" />} className="lg:col-span-4">
          <RingChart label={w("areas.aria")} slices={areaRows.map(([label, value], i) => ({ key: label, label, value, tone: AREA_TONES[i % AREA_TONES.length] }))} />
        </ChartCard>
        <ChartCard title={<T k="pages.survey.budget.title" />} className="lg:col-span-4">
          <ProgressRows rows={bands.map((b) => ({ key: b.key, label: b.label, value: budgets.length ? Math.round((100 * b.n) / budgets.length) : 0, text: String(b.n), tone: b.tone }))} />
        </ChartCard>
        <ChartCard title={<T k="pages.survey.diet.title" />} className="lg:col-span-4" bodyClassName="p-0">
          <ul className="max-h-80 divide-y divide-line overflow-y-auto">
            {responses.map((r) => (
              <li key={r.id} data-record={`responses:${r.id}`} className="flex gap-3 px-5 py-3">
                <Avatar name={r.name} size={32} />
                <span className="min-w-0 flex-1">
                  <span className="block break-words text-body font-semibold text-ink">{r.name}</span>
                  <span className="block break-words text-fine text-ink-soft">{r.favourites || a("rsvp.pending")}</span>
                  {r.allergies && <span className="mt-1 inline-flex items-center gap-1 rounded-sm bg-danger/15 px-2 py-0.5 text-fine font-bold text-danger-text"><Icon name="alert" size={12} />{r.allergies}</span>}
                </span>
              </li>
            ))}
          </ul>
        </ChartCard>
      </section>
    </>
  );
}
