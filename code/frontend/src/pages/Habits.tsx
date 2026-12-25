import { T } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import HabitFigures from "../components/HabitFigures";
import { WhenWhere, DrinksAndPayers } from "../components/HabitCharts";
import MeetupHistory from "../components/MeetupHistory";
import { freeHours, payerRows, topDrinks, usualStart, venueVisits } from "../lib/stats";
import { indexById, type Meetup, type MenuItem, type Member, type Order, type Payment, type Response, type Venue } from "../lib/meetup";

/** What the group does again and again: the hours it is free, the venues, the drinks, and who pays. Worked out from every meetup so far. */
export default function Habits() {
  usePageMeta("pages.habits.title", "pages.habits.description");
  const { items: meetups } = useCollection<Meetup>("meetups", { pageSize: 100 });
  const { items: responses } = useCollection<Response>("responses", { pageSize: 200 });
  const { items: orders } = useCollection<Order>("orders", { pageSize: 300 });
  const { items: payments } = useCollection<Payment>("payments", { pageSize: 300 });
  const { items: menu } = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const { items: venues } = useCollection<Venue>("venues", { pageSize: 50 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const places = venueVisits(meetups, indexById(venues));
  const drinks = topDrinks(orders, indexById(menu));
  const together = meetups.filter((m) => m.status === "settled" || m.status === "split").length;
  return (
    <AppShell>
      <PageTitle k="pages.habits.title" testid="habits-title" />
      <HabitFigures together={together} start={usualStart(meetups)} venue={places[0]} drink={drinks[0]} />
      <WhenWhere hours={freeHours(responses, meetups)} venues={places} />
      <DrinksAndPayers drinks={drinks} payers={payerRows(meetups, payments, members)} />
      <MeetupHistory />
      <p className="mt-4 max-w-[70ch] text-caption text-ink-soft"><T k="pages.habits.note" /></p>
    </AppShell>
  );
}
