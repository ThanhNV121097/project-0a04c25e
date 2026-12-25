import { T } from "../editable";
import { saveRecord, useCollection } from "../data";
import ChartCard from "./ChartCard";
import Avatar from "./Avatar";
import Icon from "./Icon";
import { useViewer } from "../lib/app";
import { useWords } from "../lib/words";
import { fill, type Meetup, type Response } from "../lib/meetup";
import { TONES, FOCUS } from "../lib/tone";

const BADGE = { going: TONES.success.badge, not_going: TONES.danger.badge, pending: TONES.secondary.badge } as const;

/**
 * Who has answered and whether they are going. Each person changes only their
 * own answer: the viewer's row has the two buttons, everyone else's is read-only.
 */
export default function MeetupPeople({ meetup }: { meetup: Meetup }) {
  const { items } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const viewer = useViewer();
  const a = useWords("app");
  const w = useWords("app.people");
  const mine = items.find((r) => r.member === viewer?.memberId);
  const waiting = Math.max(0, meetup.invited - items.length);

  const answer = async (rsvp: Response["rsvp"]) => {
    if (!viewer) return;
    await saveRecord("responses", mine
      ? { ...mine, rsvp }
      : { id: "", meetup: meetup.id, member: viewer.memberId, name: viewer.name, rsvp, free_slots: [], area: "", budget: 0, favourites: "", allergies: "", _source: "owner" });
  };
  const choice = "inline-flex min-h-9 items-center gap-1.5 rounded-sm border px-3 py-1 text-body font-semibold";

  return (
    <ChartCard title={<T k="app.people.title" />} menu={[{ label: w("menuSurvey"), to: `/survey?m=${meetup.id}` }]}>
      <div className="mb-4 flex flex-wrap items-center gap-2" role="group" aria-label={w("yours")}>
        <span className="mr-1 text-body font-semibold text-ink"><T k="app.people.yours" /></span>
        {([["going", "check"], ["not_going", "close"]] as const).map(([k, icon]) => (
          <button key={k} type="button" aria-pressed={mine?.rsvp === k} onClick={() => answer(k)} data-testid={`my-${k}`}
            className={`${choice} ${FOCUS} ${mine?.rsvp === k ? `${k === "going" ? "border-success bg-success text-status-ink" : "border-danger bg-danger text-danger-ink"}` : "border-field bg-surface text-ink hover:bg-ground"}`}>
            <Icon name={icon} size={16} />{a(`rsvp.${k}`)}
          </button>
        ))}
      </div>
      <ul className="divide-y divide-line">
        {items.map((r) => (
          <li key={r.id} data-record={`responses:${r.id}`} className="flex items-center gap-3 py-2.5">
            <Avatar name={r.name} size={32} />
            <span className="min-w-0 flex-1 break-words text-body font-semibold text-ink">{r.name}</span>
            <span className={`rounded-sm px-2 py-0.5 text-fine font-bold uppercase tracking-wider ${BADGE[r.rsvp]}`}>{a(`rsvp.${r.rsvp}`)}</span>
            {r.member !== viewer?.memberId && <Icon name="lock" size={14} className="text-ink-soft" label={w("locked")} />}
          </li>
        ))}
      </ul>
      {waiting > 0 && <p className="mt-3 text-caption text-ink-soft">{fill(waiting === 1 ? w("waiting_one") : w("waiting"), { n: waiting })}</p>}
    </ChartCard>
  );
}
