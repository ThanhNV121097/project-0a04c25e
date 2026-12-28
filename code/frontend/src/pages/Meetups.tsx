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
import { invitedCount } from "../lib/invited";
import { STAGES, indexById, type Meetup, type Member, type Response, type Venue } from "../lib/meetup";
import { BTN } from "../lib/tone";

/** Every meetup in one table: search it, filter by stage, sort it, page through it. */
export default function Meetups() {
  usePageMeta("pages.meetups.title", "pages.meetups.description");
  const t = useTableQuery({ size: 10, sort: "-date" });
  const status = t.get("status");
  const { items, total, pages, page, loading } = useCollection<Meetup>("meetups", {
    q: t.q, search: ["name", "description"], where: { status: status || undefined }, sort: t.sort || "-date", page: t.page, pageSize: t.size,
  });
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const { items: responses } = useCollection<Response>("responses", { pageSize: 500 });
  const answers = responses.reduce<Record<string, number>>((n, r) => ({ ...n, [r.meetup]: (n[r.meetup] ?? 0) + 1 }), {});
  const venueBy = indexById(venues);
  const memberBy = indexById(members);
  const w = useWords("pages.meetups");
  const a = useWords("app");
  const placeholder = useContent<string>("pages.meetups.search");

  const columns: Column<Meetup>[] = [
    { key: "name", label: w("col.name"), sortable: true, render: (m) => <Link to={`/meetups/${m.id}`} className="font-semibold text-accent-text hover:underline" data-record={`meetups:${m.id}`}>{m.name}</Link> },
    { key: "date", label: w("col.when"), sortable: true, render: (m) => <span className="tabular-nums">{formatDate(m.date, "medium")}{m.chosen_slot ? `, ${formatTime(m.chosen_slot)}` : ""}</span> },
    { key: "venue", label: w("col.venue"), secondary: true, render: (m) => venueBy[m.venue ?? ""]?.name ?? w("col.noVenue") },
    { key: "organizer", label: w("col.organizer"), secondary: true, render: (m) => memberBy[m.organizer]?.name ?? "" },
    { key: "status", label: w("col.stage"), sortable: true, render: (m) => <StatusBadge stage={m.status} /> },
    { key: "invited", label: w("col.invited"), sortable: true, align: "right", secondary: true, render: (m) => <span className="tabular-nums">{invitedCount(m.invited, answers[m.id] ?? 0)}</span> },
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
            sort={t.sort || "-date"} onSort={t.toggleSort} onPage={t.setPage} onSize={t.setSize} sizes={[10, 20, 50]} loading={loading}
            caption={w("caption")} exportName="meetups"
            empty={<div className="space-y-3"><p><T k="pages.meetups.empty" /></p><Link to="/meetups/new" className={BTN}><Icon name="plus" size={16} /><T k="pages.meetups.new" /></Link></div>} />
        </ChartCard>
      </section>
    </AppShell>
  );
}
