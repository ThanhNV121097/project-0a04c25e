import { useState } from "react";
import { T } from "../editable";
import { saveRecord } from "../data";
import ChartCard from "./ChartCard";
import Select from "./Select";
import QrBox from "./QrBox";
import Icon from "./Icon";
import { buildIcs, downloadIcs } from "../lib/ics";
import { formatPrice } from "../lib/format";
import { guestToken, useMyPayment, useQr } from "../lib/split-the-bill";
import { useWords } from "../lib/words";
import { fill, type Meetup, type Response, type Venue } from "../lib/meetup";
import { BTN_OUTLINE, FIELD, LABEL } from "../lib/tone";

/** "Add to my calendar", and how the guest wants to be reminded: by email or Zalo, at the address they give. */
export function JoinCalendar({ meetup, venue, response }: { meetup: Meetup; venue?: Venue; response?: Response }) {
  const w = useWords("app.join");
  const slot = meetup.chosen_slot ?? "";
  const [channel, setChannel] = useState<string>(String(response?.reminder_channel ?? "email"));
  const [contact, setContact] = useState(String(response?.reminder_contact ?? ""));
  const [saved, setSaved] = useState(false);
  const add = () => downloadIcs(meetup.name, buildIcs({ uid: meetup.id, title: meetup.name, start: slot, location: venue ? `${venue.name}, ${venue.area}` : undefined, description: meetup.description }));
  const remind = async () => {
    if (!response) return;
    await saveRecord("responses", { ...response, reminder_channel: channel, reminder_contact: contact.trim() });
    setSaved(true);
  };
  return (
    <ChartCard title={<T k="app.join.calendar" />} bodyClassName="space-y-5 p-5">
      <div>
        <button type="button" onClick={add} disabled={!slot} data-testid="join-add-to-calendar" className={BTN_OUTLINE}><Icon name="date" size={16} /><T k="app.join.addToCalendar" /></button>
        {!slot && <p className="mt-2 text-caption text-ink-soft"><T k="app.join.calendarWait" /></p>}
      </div>
      <div className="space-y-3">
        <p className="text-body"><T k="app.join.remindLine" /></p>
        <div><span className={LABEL}><T k="app.join.remindBy" /></span><Select value={channel} onChange={setChannel} aria-label={w("remindBy")} options={[{ value: "email", label: w("email") }, { value: "zalo", label: w("zalo") }]} /></div>
        <div><label htmlFor="remind-contact" className={LABEL}>{channel === "zalo" ? w("zaloNumber") : w("emailAddress")}</label><input id="remind-contact" value={contact} onChange={(e) => setContact(e.target.value)} maxLength={120} className={FIELD} /></div>
        <button type="button" onClick={remind} disabled={!response || !contact.trim()} className={BTN_OUTLINE}><Icon name="notify" size={16} /><T k="app.join.remindSave" /></button>
        {saved && <p role="status" className="text-body font-semibold text-success-text"><T k="app.join.remindSaved" /></p>}
        {!response && <p className="text-caption text-ink-soft"><T k="app.join.answerFirst" /></p>}
      </div>
    </ChartCard>
  );
}

/** What this guest owes and to whom, with the transfer QR once the payer has given bank details. */
export function JoinPay({ meetup }: { meetup: Meetup }) {
  const w = useWords("app.join");
  const bill = useWords("pages.bill");
  const token = guestToken(meetup.invite_code);
  const mine = useMyPayment(meetup.invite_code, token || undefined);
  const draws = mine?.status === "unpaid" && mine.has_bank;
  const { qr, failed, loading } = useQr(draws ? mine.id : undefined, token || undefined);
  if (!mine) return null;
  const payer = mine.payer_name;
  const waiting = draws && (loading || failed);
  return (
    <ChartCard title={<T k="app.join.pay" />} bodyClassName="space-y-4 p-5">
      <p className="text-figure font-bold tabular-nums text-ink" data-testid="join-owed">{formatPrice(mine.amount)}</p>
      <p className="text-body">{fill(mine.status === "paid" ? w("paidLine") : w("owesLine"), { payer })}</p>
      {mine.status !== "paid" && <QrBox label={w("qrAria")} src={qr?.image ?? undefined} missing={waiting ? bill(failed ? "qr.failed" : "qr.loading") : fill(w("qrMissing"), { payer })} />}
    </ChartCard>
  );
}
