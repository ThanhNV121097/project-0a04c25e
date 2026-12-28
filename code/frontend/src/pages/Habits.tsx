import { T } from "../editable";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import HabitFigures from "../components/HabitFigures";
import { WhenWhere, DrinksAndPayers } from "../components/HabitCharts";
import MeetupHistory from "../components/MeetupHistory";
import { useHabitHistory, useHabitStats, viewOf } from "../lib/habits";
import { useTableQuery } from "../lib/table";

/** What the group does again and again: the hours it is free, the venues, the drinks, and who pays. Worked out by the server from the caller's meetups. */
export default function Habits() {
  usePageMeta("pages.habits.title", "pages.habits.description");
  const t = useTableQuery({ size: 8, sort: "-date" });
  const sort = t.sort || "-date";
  const { stats, loading: statsLoading } = useHabitStats();
  const history = useHabitHistory({ page: t.page, limit: t.size, sort });
  const view = viewOf(stats);
  // Without the statistics the history has nothing to stand on: it draws no rows rather than a half-answered table.
  const statsFailed = !statsLoading && stats === null;
  const { set } = t;
  // The default order is not in the address, so the hook's own toggle would drop the sort it is already on: choose the next order here.
  const onSort = (field: string) => set("sort", sort === field ? `-${field}` : sort === `-${field}` ? field : field);
  return (
    <AppShell>
      <PageTitle k="pages.habits.title" testid="habits-title" />
      <HabitFigures together={view.together} start={view.start} venue={view.venue} drink={view.drink} />
      <WhenWhere hours={view.hours} venues={view.venues} />
      <DrinksAndPayers drinks={view.drinks} payers={view.payers} />
      <MeetupHistory rows={statsFailed ? [] : history.items} total={statsFailed ? 0 : history.total} page={t.page} pages={statsFailed ? 1 : history.pages} size={t.size} sort={sort}
        loading={history.loading || statsLoading} onSort={onSort} onPage={t.setPage} />
      <p className="mt-4 max-w-[70ch] text-caption text-ink-soft"><T k="pages.habits.note" /></p>
    </AppShell>
  );
}
