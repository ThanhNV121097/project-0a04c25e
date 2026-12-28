import { Link } from "react-router-dom";
import { T } from "../editable";
import ChartCard from "./ChartCard";
import ProgressRows from "./ProgressRows";
import StageLegend from "./StageLegend";
import RemindersCard from "./RemindersCard";
import AfterLaunch from "./AfterLaunch";
import Icon, { type IconName } from "./Icon";
import { formatDate, formatTime } from "../lib/format";
import { useSession } from "../lib/session";
import { useWords } from "../lib/words";
import { fill, stageOf } from "../lib/meetup";
import type { OverviewFigures } from "../lib/overview";
import { BTN, BTN_OUTLINE } from "../lib/tone";

const RULE_ICONS: IconName[] = ["lock", "check", "hours"];

/** Meetups in progress with the stage legend, then what is next, its reminders and the house rules. */
export default function HomePanels({ data }: { data: OverviewFigures }) {
  const w = useWords("pages.home");
  const session = useSession();
  const next = data.next_meetup;
  const rows = data.in_progress.map((m) => {
    const s = stageOf(m.status);
    return { key: m.id, label: m.name, value: s.pct, text: s.pct === 100 ? w("progress.complete") : undefined, tone: s.tone, to: `/meetups/${m.id}` };
  });
  const when = next ? `${next.date}T${next.time}` : "";
  return (
    <section className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
      <div className="min-w-0 space-y-6">
        <ChartCard title={<T k="pages.home.progress.title" />} menu={[{ label: w("menu.meetups"), to: "/meetups" }]}>
          <ProgressRows rows={rows} />
        </ChartCard>
        <StageLegend max={2} counts={data.stage_counts} />
      </div>
      <div className="min-w-0 space-y-6">
        <ChartCard title={<T k="pages.home.next.title" />} menu={next ? [{ label: w("menu.open"), to: `/meetups/${next.id}` }] : []}>
          {next ? (
            <>
              <p className="max-w-[60ch] text-body">{fill(w("next.line"), { name: next.name, date: formatDate(next.date), time: formatTime(when), venue: next.venue_name ?? w("next.noVenue") })}</p>
              <Link to={`/meetups/${next.id}`} className="mt-3 inline-flex items-center gap-1.5 text-body font-semibold text-accent-text hover:underline">
                <T k="pages.home.next.open" /><Icon name="arrow" size={16} />
              </Link>
              <AfterLaunch className="mt-4 pt-9">
                <button type="button" className={BTN_OUTLINE}><Icon name="date" size={16} /><T k="pages.home.next.google" /></button>
              </AfterLaunch>
            </>
          ) : (
            <>
              <p className="max-w-[60ch] text-body"><T k="pages.home.next.empty" /></p>
              <Link to="/meetups/new" className={`${BTN} mt-3`}><Icon name="plus" size={16} /><T k="pages.home.newMeetup" /></Link>
            </>
          )}
        </ChartCard>
        {next && session && <RemindersCard meetup={{ id: next.id, organizer: session.id }} name={next.name} />}
        <ChartCard title={<T k="pages.home.rules.title" />}>
          <ul className="space-y-3 text-body">
            {RULE_ICONS.map((name, i) => (
              <li key={name} className="flex gap-3"><Icon name={name} size={16} className="mt-1 text-accent-text" /><T k={`pages.home.rules.items.${i}`} /></li>
            ))}
          </ul>
        </ChartCard>
      </div>
    </section>
  );
}
