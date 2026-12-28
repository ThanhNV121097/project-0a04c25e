import { Link } from "react-router-dom";
import { T } from "../editable";
import ChartCard from "./ChartCard";
import DataTable, { type Column } from "./DataTable";
import StatusBadge from "./StatusBadge";
import { formatDate, formatPrice } from "../lib/format";
import { useWords } from "../lib/words";
import type { HistoryRow } from "../lib/habits";
import { BTN } from "../lib/tone";

/** Every meetup the caller took part in, a page at a time. The server pages and sorts; this only draws the page it was given. */
export default function MeetupHistory({ rows, total, page, pages, size, sort, loading, onSort, onPage }: {
  rows: readonly HistoryRow[];
  total: number;
  page: number;
  pages: number;
  size: number;
  sort: string;
  loading: boolean;
  onSort: (field: string) => void;
  onPage: (page: number) => void;
}) {
  const w = useWords("pages.habits.history");
  const columns: Column<HistoryRow>[] = [
    { key: "date", label: w("date"), sortable: true, render: (m) => <span className="tabular-nums">{formatDate(m.date, "medium")}</span> },
    { key: "name", label: w("name"), sortable: true, render: (m) => <Link to={`/meetups/${m.id}`} className="font-semibold text-accent-text hover:underline">{m.name}</Link> },
    { key: "venue_name", label: w("venue"), secondary: true, render: (m) => m.venue_name ?? "" },
    { key: "paid_by_name", label: w("paidBy"), secondary: true, render: (m) => m.paid_by_name ?? "" },
    { key: "total", label: w("total"), sortable: true, align: "right", render: (m) => (m.total === null ? "—" : formatPrice(m.total)) },
    { key: "status", label: w("stage"), render: (m) => <StatusBadge stage={m.status} /> },
  ];
  return (
    <section className="mt-6">
      <ChartCard title={<T k="pages.habits.history.title" />}>
        <DataTable<HistoryRow> columns={columns} rows={rows} rowKey={(m) => m.id} total={total} page={page} pages={pages} size={size} sort={sort}
          onSort={onSort} onPage={onPage} loading={loading} caption={w("caption")} exportName="meetup-history"
          empty={total > 0 ? <p><T k="pages.habits.history.pastEnd" /></p>
            : <div className="space-y-3"><p><T k="pages.habits.history.empty" /></p><Link to="/meetups/new" className={BTN}><T k="pages.habits.history.start" /></Link></div>} />
      </ChartCard>
    </section>
  );
}
