import { T } from "../editable";
import { useCollection } from "../data";
import ChartCard from "./ChartCard";
import ProgressRows, { type ProgressRow } from "./ProgressRows";
import { useWords } from "../lib/words";
import { invitedCount } from "../lib/invited";
import type { Meetup, Order, Payment, Response } from "../lib/meetup";

const pct = (n: number, d: number) => (d > 0 ? Math.min(100, Math.round((100 * n) / d)) : 0);

/** Where a meetup stands, as five progress rows: answers, time and venue, orders, the bill, the money. */
export default function MeetupJourney({ meetup }: { meetup: Meetup }) {
  const { items: responses } = useCollection<Response>("responses", { where: { meetup: meetup.id }, pageSize: 100 });
  const { items: orders } = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const { items: payments } = useCollection<Payment>("payments", { where: { meetup: meetup.id }, pageSize: 100 });
  const w = useWords("pages.meetup.journey");
  const invited = invitedCount(meetup.invited, responses.length);
  const going = responses.filter((r) => r.rsvp === "going").length;
  const orderers = new Set(orders.map((o) => o.member || o.name)).size;
  const paid = payments.filter((p) => p.status === "paid").length;
  const billed = meetup.status === "split" || meetup.status === "settled";
  const done = (yes: boolean) => (yes ? w("done") : w("waiting"));
  const rows: ProgressRow[] = [
    { key: "answers", label: w("answers"), value: pct(responses.length, invited), tone: "danger", to: `/survey?m=${meetup.id}`, text: `${responses.length} / ${invited}` },
    { key: "lock", label: w("lock"), value: meetup.chosen_slot ? 100 : 0, tone: "warning", to: `/survey?m=${meetup.id}`, text: done(Boolean(meetup.chosen_slot)) },
    { key: "orders", label: w("orders"), value: meetup.orders_locked ? 100 : pct(orderers, going), tone: "accent", to: `/drinks?m=${meetup.id}`, text: meetup.orders_locked ? w("locked") : `${orderers} / ${going}` },
    { key: "bill", label: w("bill"), value: billed ? 100 : 0, tone: "info", to: `/bill?m=${meetup.id}`, text: done(billed) },
    { key: "paid", label: w("paid"), value: meetup.status === "settled" ? 100 : pct(paid, payments.length), tone: "success", to: `/bill?m=${meetup.id}`, text: payments.length ? `${paid} / ${payments.length}` : w("waiting") },
  ];
  return (
    <ChartCard title={<T k="pages.meetup.journey.title" />}>
      <ProgressRows rows={rows} />
    </ChartCard>
  );
}
