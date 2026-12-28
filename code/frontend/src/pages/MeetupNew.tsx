import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { saveRecord, useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import ChartCard from "../components/ChartCard";
import ProgressRows from "../components/ProgressRows";
import Icon, { type IconName } from "../components/Icon";
import { MAX_LENGTH, focusFirstInvalid } from "../lib/forms";
import { businessNow } from "../lib/format";
import { shiftLocal } from "../lib/reminders";
import { useViewer } from "../lib/app";
import { useWords } from "../lib/words";
import { STAGES, type Venue } from "../lib/meetup";
import { mockInviteCode } from "../lib/mock/create-and-manage-meetups-meetups-and-invite-link";
import { BTN, BTN_OUTLINE, FIELD, FOCUS, LABEL } from "../lib/tone";

interface Slot {
  day: string;
  time: string;
}

const NEXT_ICONS: IconName[] = ["share", "reports", "date", "wallet"];

/** Start a meetup: a name, why, the times to vote on and the cafés in the running. Ends on the page with the invite link. */
export default function MeetupNew() {
  usePageMeta("pages.meetupNew.title", "pages.meetupNew.description");
  const navigate = useNavigate();
  const viewer = useViewer();
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const w = useWords("pages.meetupNew");
  const a = useWords("app");
  const first = shiftLocal(`${businessNow().day}T15:00`, 3 * 1440);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [slots, setSlots] = useState<Slot[]>([{ day: first.slice(0, 10), time: "15:00" }]);
  const [picked, setPicked] = useState<string[]>([]);
  const [venueName, setVenueName] = useState("");
  const [venueArea, setVenueArea] = useState("");
  const [error, setError] = useState("");
  const venuePlaceholder = useContent<string>("pages.meetupNew.venueName");

  const setSlot = (i: number, patch: Partial<Slot>) => setSlots((s) => s.map((x, j) => (j === i ? { ...x, ...patch } : x)));
  const toggle = (id: string) => setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : [...p, id]));
  const addVenue = async () => {
    if (!venueName.trim()) return;
    const saved = await saveRecord("venues", { id: "", name: venueName.trim(), area: venueArea.trim(), kind: "coffee", notes: "", _source: "owner" });
    setPicked((p) => [...p, saved.id]);
    setVenueName("");
    setVenueArea("");
  };

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!e.currentTarget.checkValidity()) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    const times = slots.filter((s) => s.day && s.time).map((s) => `${s.day}T${s.time}`).sort();
    if (times.length === 0) {
      setError(w("errorNoSlot"));
      return;
    }
    setError("");
    try {
      const saved = await saveRecord("meetups", {
        id: "", name: name.trim(), description: description.trim(), status: "surveying", organizer: viewer?.memberId ?? "m-linh",
        venue_options: picked, slots: times, date: times[0].slice(0, 10), invite_code: mockInviteCode(), invited: 0, guests: 0,
        orders_locked: false, bill_total: 0, bill_shipping: 0, bill_discount: 0, bill_tip: 0, split_mode: "by_order", paid_by: viewer?.memberId ?? "m-linh", _source: "owner",
      });
      navigate(`/meetups/${saved.id}`);
    } catch {
      setError(w("errorFailed"));
    }
  };

  const rows = STAGES.map((s) => ({ key: s.key, label: a(`stage.${s.key}`), value: s.pct, tone: s.tone }));

  return (
    <AppShell>
      <PageTitle k="pages.meetupNew.title" testid="new-title" />
      <section className="grid grid-cols-1 gap-6 xl:grid-cols-12">
        <form onSubmit={submit} className="min-w-0 xl:col-span-8">
          <ChartCard title={<T k="pages.meetupNew.card" />} bodyClassName="space-y-6 p-5">
            <div>
              <label htmlFor="meetup-name" className={LABEL}><T k="pages.meetupNew.name" /></label>
              <input id="meetup-name" required value={name} onChange={(e) => setName(e.target.value)} maxLength={80} className={FIELD} />
            </div>
            <div>
              <label htmlFor="meetup-description" className={LABEL}><T k="pages.meetupNew.description_label" /></label>
              <textarea id="meetup-description" rows={3} value={description} onChange={(e) => setDescription(e.target.value)} maxLength={600} className={FIELD} />
            </div>
            <fieldset>
              <legend className={LABEL}><T k="pages.meetupNew.slots" /></legend>
              <ul className="space-y-2">
                {slots.map((s, i) => (
                  <li key={i} className="flex flex-wrap items-center gap-2">
                    <div className="w-44 max-w-full"><input type="date" aria-label={w("slotDay")} value={s.day} onChange={(e) => setSlot(i, { day: e.target.value })} className={FIELD} /></div>
                    <div className="w-36 max-w-full"><input type="time" aria-label={w("slotTime")} value={s.time} onChange={(e) => setSlot(i, { time: e.target.value })} className={FIELD} /></div>
                    {slots.length > 1 && (
                      <button type="button" aria-label={w("removeSlot")} onClick={() => setSlots((x) => x.filter((_s, j) => j !== i))}
                        className={`inline-flex h-10 w-10 items-center justify-center rounded-sm text-ink-soft hover:bg-ground hover:text-ink ${FOCUS}`}><Icon name="remove" size={16} /></button>
                    )}
                  </li>
                ))}
              </ul>
              <button type="button" onClick={() => setSlots((x) => [...x, { day: x[x.length - 1]?.day ?? first.slice(0, 10), time: "19:00" }])} className={`${BTN_OUTLINE} mt-3`}>
                <Icon name="plus" size={16} /><T k="pages.meetupNew.addSlot" />
              </button>
              <T k="pages.meetupNew.slotsHint" as="p" className="mt-2 text-caption text-ink-soft" />
            </fieldset>
            <fieldset>
              <legend className={LABEL}><T k="pages.meetupNew.venues" /></legend>
              <div className="flex flex-wrap gap-2">
                {venues.map((v) => (
                  <button key={v.id} type="button" aria-pressed={picked.includes(v.id)} onClick={() => toggle(v.id)}
                    className={`inline-flex min-h-9 items-center gap-2 rounded-sm border px-3 py-1.5 text-body ${FOCUS} ${picked.includes(v.id) ? "border-accent bg-accent text-accent-ink" : "border-field bg-surface text-ink hover:bg-ground"}`}>
                    <Icon name={picked.includes(v.id) ? "check" : "coffee"} size={16} />{v.name}<span className="text-fine opacity-80">{v.area}</span>
                  </button>
                ))}
              </div>
              <div className="mt-4 flex flex-wrap items-end gap-2">
                <div className="w-full sm:w-auto sm:min-w-56 sm:flex-1"><label htmlFor="venue-name" className={LABEL}><T k="pages.meetupNew.addVenue" /></label>
                  <input id="venue-name" value={venueName} onChange={(e) => setVenueName(e.target.value)} placeholder={venuePlaceholder} maxLength={80} className={FIELD} /></div>
                <div className="w-full sm:w-40"><label htmlFor="venue-area" className={LABEL}><T k="pages.meetupNew.venueArea" /></label>
                  <input id="venue-area" value={venueArea} onChange={(e) => setVenueArea(e.target.value)} maxLength={MAX_LENGTH.text} className={FIELD} /></div>
                <button type="button" onClick={addVenue} className={BTN_OUTLINE}><Icon name="plus" size={16} /><T k="pages.meetupNew.addVenueButton" /></button>
              </div>
            </fieldset>
            <div className="flex flex-wrap items-center gap-3 border-t border-line pt-5">
              <button type="submit" data-testid="create-meetup" className={BTN}><Icon name="send" size={16} /><T k="pages.meetupNew.create" /></button>
              <Link to="/meetups" className={BTN_OUTLINE}><Icon name="close" size={16} /><T k="pages.meetupNew.cancel" /></Link>
              {error && <p role="alert" data-testid="create-error" className="w-full text-body font-semibold text-danger-text">{error}</p>}
            </div>
          </ChartCard>
        </form>
        <div className="min-w-0 space-y-6 xl:col-span-4">
          <ChartCard title={<T k="pages.meetupNew.nextTitle" />}>
            <ul className="space-y-3 text-body">
              {NEXT_ICONS.map((name, i) => (
                <li key={name} className="flex gap-3"><Icon name={name} size={18} className="mt-0.5 text-accent-text" /><T k={`pages.meetupNew.next.${i}`} /></li>
              ))}
            </ul>
          </ChartCard>
          <ChartCard title={<T k="pages.meetupNew.journey" />}>
            <ProgressRows rows={rows} />
          </ChartCard>
        </div>
      </section>
    </AppShell>
  );
}
