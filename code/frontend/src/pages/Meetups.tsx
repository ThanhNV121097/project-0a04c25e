import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import ChartCard from "../components/ChartCard";
import StageLegend from "../components/StageLegend";
import StatusBadge from "../components/StatusBadge";
import DataTable, { type Column } from "../components/DataTable";
import TableFilters, { FilterSelect, SearchBox } from "../components/TableFilters";
import Icon from "../components/Icon";
import { useTableQuery } from "../lib/table";
import { formatDate, formatTime } from "../lib/format";
import { useWords } from "../lib/words";
import { STAGES, countsOf, type Meetup } from "../lib/meetup";
import { BTN } from "../lib/tone";

/** Every meetup in one table: search it, filter by stage, sort it, page through it. */
export default function Meetups() {
  usePageMeta("pages.meetups.title", "pages.meetups.description");
  const t = useTableQuery({ size: 10, sort: "-date" });
  const status = t.get("status");
  const { items, total, pages, page, loading } = useCollection<Meetup>("meetups", {
    q: t.q, search: ["name", "description"], where: { status: status || undefined }, sort: t.sort || "-date", page: t.page, pageSize: t.size,
  });
  // The default order is -date, so the shared toggle (which drops back to the default after a descending press) would never leave it.
  const sort = t.sort || "-date";
  const onSort = (field: string) =>
    t.set("sort", sort === field ? `-${field}` : sort === `-${field}` ? (field === "date" ? field : "") : field);
  const w = useWords("pages.meetups");
  const a = useWords("app");
  const placeholder = useContent<string>("pages.meetups.search");

  const columns: Column<Meetup>[] = [
    { key: "name", label: w("col.name"), sortable: true, render: (m) => <Link to={`/meetups/${m.id}`} className="font-semibold text-accent-text hover:underline" data-record={`meetups:${m.id}`}>{m.name}</Link> },
    { key: "date", label: w("col.when"), sortable: true, render: (m) => <span className="tabular-nums">{formatDate(m.date, "medium")}{m.chosen_slot ? `, ${formatTime(m.chosen_slot)}` : ""}</span> },
    { key: "venue", label: w("col.venue"), secondary: true, render: (m) => m.venue_name ?? w("col.noVenue") },
    { key: "organizer", label: w("col.organizer"), secondary: true, render: (m) => m.organizer_name ?? "" },
    { key: "status", label: w("col.stage"), sortable: true, render: (m) => <StatusBadge stage={m.status} /> },
    { key: "invited_n", label: w("col.invited"), sortable: true, align: "right", secondary: true, render: (m) => <span className="tabular-nums">{countsOf(m).invited_n}</span> },
  ];

  return (
    <AppShell>
      <PageTitle k="pages.meetups.title" testid="meetups-title">
        <Link to="/meetups/new" data-magnetic className={BTN}><Icon name="plus" size={16} /><T k="pages.meetups.new" /></Link>
      </PageTitle>
      <section aria-label={w("legend")}><StageLegend max={6} active={status} /></section>
      <section className="mt-6">
        <ChartCard title={<T k="pages.meetups.card" />} menu={[{ label: w("menu.habits"), to: "/habits" }]} bodyClassName="space-y-4 p-5">
          <TableFilters onClear={t.filtering ? t.clear : undefined}>
            <SearchBox value={t.q} onChange={t.setQ} placeholder={placeholder} />
            <FilterSelect label={w("col.stage")} value={status} onChange={(v) => t.set("status", v)} anyLabel={w("anyStage")}
              options={STAGES.map((s) => [s.key, a(`stage.${s.key}`)] as const)} />
          </TableFilters>
          <DataTable<Meetup> columns={columns} rows={items} rowKey={(m) => m.id} total={total} page={page} pages={pages} size={t.size}
            sort={sort} onSort={onSort} onPage={t.setPage} onSize={t.setSize} sizes={[10, 20, 50]} loading={loading}
            caption={w("caption")} exportName="meetups"
            empty={<div className="space-y-3"><p><T k="pages.meetups.empty" /></p><Link to="/meetups/new" className={BTN}><Icon name="plus" size={16} /><T k="pages.meetups.new" /></Link></div>} />
        </ChartCard>
      </section>
    </AppShell>
  );
}
