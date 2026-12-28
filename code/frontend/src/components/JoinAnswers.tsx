import { useState, type FormEvent } from "react";
import { T, useContent } from "../editable";
import { saveRecord, useCollection } from "../data";
import ChartCard from "./ChartCard";
import Select from "./Select";
import CopyButton from "./CopyButton";
import Icon from "./Icon";
import { MAX_LENGTH, focusFirstInvalid } from "../lib/forms";
import { formatDate, formatPrice, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { useSession } from "../lib/session";
import type { Meetup, Member, Response } from "../lib/meetup";
import { BTN, FIELD, FOCUS, LABEL } from "../lib/tone";

const BUDGETS = [40000, 50000, 60000];

interface Draft {
  name: string;
  rsvp: Response["rsvp"];
  free: string[];
  area: string;
  budget: string;
  favourites: string;
  allergies: string;
}

function draftOf(r?: Response): Draft {
  return {
    name: r?.name ?? "",
    rsvp: r?.rsvp ?? "pending",
    free: r?.free_slots ?? [],
    area: r?.area ?? "",
    budget: String(r?.budget || BUDGETS[1]),
    favourites: r?.favourites ?? "",
    allergies: r?.allergies ?? "",
  };
}

/**
 * The fields and the id of the answer they were filled from. A personal link
 * whose answer arrives after the first draw fills the form once; saving marks
 * the new id as seen, so the form is never remounted or re-filled and the
 * "saved" note stays on screen.
 */
function useDraft(response?: Response) {
  const [draft, setDraft] = useState(() => draftOf(response));
  const [seeded, setSeeded] = useState(response?.id ?? "");
  if (response && response.id !== seeded) {
    setSeeded(response.id);
    setDraft(draftOf(response));
  }
  const set = <K extends keyof Draft>(key: K, value: Draft[K]) => setDraft((d) => ({ ...d, [key]: value }));
  return { draft, set, seen: setSeeded };
}

function Slots({ slots, value, onToggle }: { slots: readonly string[]; value: readonly string[]; onToggle: (s: string) => void }) {
  return (
    <div className="flex flex-wrap gap-2">
      {slots.map((s) => (
        <button key={s} type="button" aria-pressed={value.includes(s)} onClick={() => onToggle(s)} data-testid={`free-${s}`}
          className={`inline-flex min-h-9 items-center gap-2 rounded-sm border px-3 py-1.5 text-body tabular-nums ${FOCUS} ${value.includes(s) ? "border-accent bg-accent text-accent-ink" : "border-field bg-surface text-ink hover:bg-ground"}`}>
          <Icon name={value.includes(s) ? "check" : "date"} size={16} />{formatDate(s, "medium")}, {formatTime(s)}
        </button>
      ))}
    </div>
  );
}

function Saved({ code, id }: { code: string; id: string }) {
  const link = `${window.location.origin}/join/${code}?me=${id}`;
  return (
    <div data-testid="answers-saved" role="status" className="space-y-3 rounded border border-success bg-success/10 p-4">
      <p className="flex items-center gap-2 text-body font-bold text-success-text"><Icon name="done" size={18} /><T k="app.join.saved" /></p>
      <p className="text-body"><T k="app.join.personal" /></p>
      <code className="block break-all rounded-sm border border-line bg-surface px-3 py-2 text-fine text-ink">{link}</code>
      <CopyButton value={link} />
    </div>
  );
}

/** What only someone who is coming is asked: when they are free and a few preferences. */
function GoingFields({ meetup, draft, set }: { meetup: Meetup; draft: Draft; set: <K extends keyof Draft>(key: K, value: Draft[K]) => void }) {
  const w = useWords("app.join");
  const hint = useContent<string>("app.join.areaHint");
  const toggle = (s: string) => set("free", draft.free.includes(s) ? draft.free.filter((x) => x !== s) : [...draft.free, s]);
  return (
    <>
      {meetup.chosen_slot ? (
        <p className="text-body"><T k="app.join.timeLocked" /></p>
      ) : (
        <fieldset><legend className={LABEL}><T k="app.join.free" /></legend><Slots slots={meetup.slots} value={draft.free} onToggle={toggle} /></fieldset>
      )}
      <div><label htmlFor="guest-area" className={LABEL}><T k="app.join.area" /></label><input id="guest-area" value={draft.area} onChange={(e) => set("area", e.target.value)} placeholder={hint} maxLength={60} className={FIELD} /></div>
      <div><span className={LABEL}><T k="app.join.budget" /></span><Select value={draft.budget} onChange={(v) => set("budget", v)} aria-label={w("budget")} options={BUDGETS.map((b) => ({ value: String(b), label: formatPrice(b) }))} /></div>
      <div><label htmlFor="guest-fav" className={LABEL}><T k="app.join.favourites" /></label><input id="guest-fav" value={draft.favourites} onChange={(e) => set("favourites", e.target.value)} maxLength={120} className={FIELD} /></div>
      <div><label htmlFor="guest-allergy" className={LABEL}><T k="app.join.allergies" /></label><input id="guest-allergy" value={draft.allergies} onChange={(e) => set("allergies", e.target.value)} maxLength={120} className={FIELD} /></div>
    </>
  );
}

/**
 * A guest's name, whether they are going, when they are free, and a few
 * preferences. Opened again from the personal link, the same form edits only
 * that guest's own answers.
 */
export default function JoinAnswers({ meetup, response, onSaved }: { meetup: Meetup; response?: Response; onSaved: (id: string) => void }) {
  const w = useWords("app.join");
  const { draft, set, seen } = useDraft(response);
  const [savedId, setSavedId] = useState("");
  const [failed, setFailed] = useState(false);
  const session = useSession();
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const account = session ? members.find((m) => m.email?.toLowerCase() === session.email.toLowerCase()) : undefined;

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!e.currentTarget.checkValidity() || draft.rsvp === "pending") {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    // A signed-in member's new answer carries their member id; an existing one keeps its owner.
    const base = response ?? { id: "", meetup: meetup.id, _source: "owner", ...(account ? { member: account.id } : {}) };
    // Once the time is locked the votes are closed: the stored slots stay as they were.
    const free = meetup.chosen_slot ? response?.free_slots ?? [] : draft.free;
    try {
      const saved = await saveRecord("responses", {
        ...base, name: draft.name.trim(), rsvp: draft.rsvp, free_slots: draft.rsvp === "going" ? free : [],
        area: draft.area.trim(), budget: Number(draft.budget), favourites: draft.favourites.trim(), allergies: draft.allergies.trim(),
      });
      setFailed(false);
      setSavedId(saved.id);
      seen(saved.id);
      onSaved(saved.id);
    } catch {
      setFailed(true);
    }
  };

  return (
    <ChartCard title={<T k="app.join.answers" />} bodyClassName="p-5">
      <form onSubmit={submit} className="space-y-5">
        <div>
          <label htmlFor="guest-name" className={LABEL}><T k="app.join.name" /></label>
          <input id="guest-name" required value={draft.name} onChange={(e) => set("name", e.target.value)} maxLength={MAX_LENGTH.name} autoComplete="given-name" className={FIELD} />
        </div>
        <fieldset>
          <legend className={LABEL}><T k="app.join.coming" /></legend>
          <div className="grid grid-cols-2 gap-3">
            {([["going", "check"], ["not_going", "close"]] as const).map(([k, icon]) => (
              <button key={k} type="button" aria-pressed={draft.rsvp === k} onClick={() => set("rsvp", k)} data-testid={`rsvp-${k === "going" ? "going" : "not-going"}`}
                className={`inline-flex min-h-12 items-center justify-center gap-2 rounded border px-3 py-2 text-body font-bold ${FOCUS} ${draft.rsvp === k ? (k === "going" ? "border-success bg-success text-status-ink" : "border-danger bg-danger text-danger-ink") : "border-field bg-surface text-ink hover:bg-ground"}`}>
                <Icon name={icon} size={18} />{w(k)}
              </button>
            ))}
          </div>
        </fieldset>
        {draft.rsvp === "going" && <GoingFields meetup={meetup} draft={draft} set={set} />}
        <button type="submit" data-testid="submit-answers" className={`${BTN} w-full`}><Icon name="send" size={16} /><T k={response ? "app.join.update" : "app.join.submit"} /></button>
        {draft.rsvp === "pending" && <p className="text-caption text-ink-soft"><T k="app.join.pickOne" /></p>}
        {failed && <p role="alert" data-testid="answers-error" className="text-body font-semibold text-danger-text"><T k="app.join.saveError" /></p>}
        {savedId && !failed && <Saved code={meetup.invite_code} id={savedId} />}
        <p className="text-caption text-ink-soft"><T k="app.join.own" /></p>
      </form>
    </ChartCard>
  );
}
