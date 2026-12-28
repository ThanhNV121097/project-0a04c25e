import type { HabitStats, HistoryPage, HistoryQuery, HistoryRow } from "../habits";

// Mock for GET /v1/habits/stats and GET /v1/habits/history (services.md §3.19). Deleted when the API lands.

const HAS_HISTORY = ["linh.nguyen@example.com", "admin@example.com"];
const DELAY_MS = 250;

const STATS: HabitStats = {
  meetups_together: 9,
  usual_start_hour: 15,
  favourite_venue: { venue: "v-3", name: "Cà phê Muối", visits: 4 },
  most_ordered: { item: "mi-1", name: "Cà phê muối", orders: 11 },
  free_hours: [0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 0, 0, 0, 3, 9, 4, 3, 2, 6, 1, 0, 0, 0],
  venues: [
    { venue: "v-3", name: "Cà phê Muối", meetups: 4 },
    { venue: "v-2", name: "The Coffee House", meetups: 2 },
    { venue: "v-4", name: "Phúc Long", meetups: 2 },
    { venue: "v-5", name: "Highlands", meetups: 1 },
  ],
  top_drinks: [
    { item: "mi-1", name: "Cà phê muối", orders: 11 },
    { item: "mi-7", name: "Trà đào cam sả", orders: 8 },
    { item: "mi-9", name: "Matcha latte", orders: 6 },
    { item: "mi-2", name: "Bạc xỉu", orders: 5 },
    { item: "mi-12", name: "Trà sữa trân châu", orders: 3 },
  ],
  payers: [
    { name: "An Pham", member: "m-an", times_paid: 3, still_owes: 70000 },
    { name: "Duy Hoang", member: "m-duy", times_paid: 0, still_owes: 50000 },
    { name: "Chi Vo", member: "m-chi", times_paid: 0, still_owes: 20000 },
    { name: "Bao Le", member: "m-bao", times_paid: 2, still_owes: 0 },
    { name: "Linh Nguyen", member: "m-linh", times_paid: 4, still_owes: 0 },
  ],
};

const row = (id: string, date: string, name: string, venue: string | null, paidBy: string | null, total: number | null, status: HistoryRow["status"]): HistoryRow =>
  ({ id, date, name, venue_name: venue, paid_by_name: paidBy, total, status });

const HISTORY: HistoryRow[] = [
  row("mt-11", "2026-12-30", "Year-end catch-up", "Cà phê Muối", null, null, "surveying"),
  row("mt-10", "2026-12-27", "Sunday drinks", "Phúc Long", null, null, "ordering"),
  row("mt-9", "2026-12-20", "Design team coffee", "Cà phê Muối", "An Pham", 282000, "split"),
  row("mt-8", "2026-12-13", "Study group", "The Coffee House", "Linh Nguyen", 470000, "settled"),
  row("mt-7", "2026-12-06", "Birthday round", "Cà phê Muối", "An Pham", 356000, "settled"),
  row("mt-6", "2026-11-29", "Friday wrap-up", "Phúc Long", "Bao Le", 410000, "settled"),
  row("mt-5", "2026-11-22", "Project kickoff", "Cà phê Muối", "Linh Nguyen", 298000, "settled"),
  row("mt-4", "2026-11-15", "Old friends", "The Coffee House", "An Pham", 330000, "settled"),
  row("mt-3", "2026-11-08", "Rainy afternoon", "Phúc Long", "Linh Nguyen", 250000, "settled"),
  row("mt-2", "2026-10-25", "Team lunch after", "Cà phê Muối", "Bao Le", 512000, "settled"),
  row("mt-1", "2026-10-11", "First meetup", "Highlands", "Linh Nguyen", 190000, "settled"),
];

const EMPTY_STATS: HabitStats = {
  meetups_together: 0, usual_start_hour: null, favourite_venue: null, most_ordered: null,
  free_hours: Array.from({ length: 24 }, () => 0), venues: [], top_drinks: [], payers: [],
};

const later = <T,>(value: T) => new Promise<T>((resolve) => { window.setTimeout(() => resolve(value), DELAY_MS); });

export function fetchStats(email: string): Promise<HabitStats> {
  return later(HAS_HISTORY.includes(email) ? STATS : EMPTY_STATS);
}

function order(a: HistoryRow, b: HistoryRow, field: string): number {
  if (field === "name") return a.name.localeCompare(b.name);
  if (field === "total") return (a.total ?? -1) - (b.total ?? -1);
  return a.date.localeCompare(b.date);
}

export function fetchHistory(email: string, q: HistoryQuery): Promise<HistoryPage> {
  const all = HAS_HISTORY.includes(email) ? HISTORY : [];
  const desc = q.sort.startsWith("-");
  const field = desc ? q.sort.slice(1) : q.sort;
  const sorted = [...all].sort((a, b) => (desc ? -1 : 1) * order(a, b, field) || a.id.localeCompare(b.id));
  const from = (q.page - 1) * q.limit;
  return later({ items: sorted.slice(from, from + q.limit), total: all.length, page: q.page, limit: q.limit });
}
