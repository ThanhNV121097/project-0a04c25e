import { Link } from "react-router-dom";
import { T } from "../editable";
import { useCollection } from "../data";
import ChartCard from "./ChartCard";
import DataTable, { type Column } from "./DataTable";
import StatusBadge from "./StatusBadge";
import { useTableQuery } from "../lib/table";
import { formatDate, formatPrice } from "../lib/format";
import { grandTotal } from "../lib/split";
import { useWords } from "../lib/words";
import { indexById, type Meetup, type Member, type Venue } from "../lib/meetup";
import { BTN } from "../lib/tone";

/** Every meetup the group has had, newest first: the history the habits are read from. */
export default function MeetupHistory() {
  const t = useTableQuery({ size: 8, sort: "-date" });
  const { items, total, pages, page, loading } = useCollection<Meetup>("meetups", { sort: t.sort || "-date", page: t.page, pageSize: t.size });
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const w = useWords("pages.habits.history");
  const venueBy = indexById(venues);
  const memberBy = indexById(members);
  const columns: Column<Meetup>[] = [
    { key: "date", label: w("date"), sortable: true, render: (m) => <span className="tabular-nums">{formatDate(m.date, "medium")}</span> },
    { key: "name", label: w("name"), sortable: true, render: (m) => <Link to={`/meetups/${m.id}`} className="font-semibold text-accent-text hover:underline">{m.name}</Link> },
    { key: "venue", label: w("venue"), secondary: true, render: (m) => venueBy[m.venue ?? ""]?.name ?? "" },
    { key: "paid_by", label: w("paidBy"), secondary: true, render: (m) => memberBy[m.paid_by]?.name ?? "" },
    { key: "bill_total", label: w("total"), sortable: true, align: "right", render: (m) => (m.bill_total > 0 ? formatPrice(grandTotal({ total: m.bill_total, shipping: m.bill_shipping, discount: m.bill_discount, tip: m.bill_tip })) : "—") },
    { key: "status", label: w("stage"), render: (m) => <StatusBadge stage={m.status} /> },
  ];
  return (
    <section className="mt-6">
      <ChartCard title={<T k="pages.habits.history.title" />}>
        <DataTable<Meetup> columns={columns} rows={items} rowKey={(m) => m.id} total={total} page={page} pages={pages} size={t.size} sort={t.sort || "-date"}
          onSort={t.toggleSort} onPage={t.setPage} loading={loading} caption={w("caption")} exportName="meetup-history"
          empty={<div className="space-y-3"><p><T k="pages.habits.history.empty" /></p><Link to="/meetups/new" className={BTN}><T k="pages.habits.history.start" /></Link></div>} />
      </ChartCard>
    </section>
  );
}
