import { useEffect } from "react";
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
  const { stats } = useHabitStats();
  const history = useHabitHistory({ page: t.page, limit: t.size, sort });
  const view = viewOf(stats);
  const { setPage } = t;
  // A page past the last comes back empty with the real total: step back onto the last one.
  useEffect(() => {
    if (!history.loading && history.total > 0 && t.page > history.pages) setPage(history.pages);
  }, [history.loading, history.total, history.pages, t.page, setPage]);
  return (
    <AppShell>
      <PageTitle k="pages.habits.title" testid="habits-title" />
      <HabitFigures together={view.together} start={view.start} venue={view.venue} drink={view.drink} />
      <WhenWhere hours={view.hours} venues={view.venues} />
      <DrinksAndPayers drinks={view.drinks} payers={view.payers} />
      <MeetupHistory rows={history.items} total={history.total} page={t.page} pages={history.pages} size={t.size} sort={sort}
        loading={history.loading} onSort={t.toggleSort} onPage={t.setPage} />
      <p className="mt-4 max-w-[70ch] text-caption text-ink-soft"><T k="pages.habits.note" /></p>
    </AppShell>
  );
}
