import SwatchCards from "./SwatchCards";
import { useWords } from "../lib/words";
import { useMeetupStages } from "../lib/create-and-manage-meetups-meetups-and-invite-link";
import { STAGES, fill } from "../lib/meetup";

/** The six meetup stages as colour swatch cards: a legend that is also the filter into the list. */
<<<<<<< refs/heads/feature/overview-dashboard-and-admin-platform-figures-ui
export default function StageLegend({ max = 2, active = "", counts }: { max?: 2 | 3 | 4 | 5 | 6; active?: string; counts?: Readonly<Record<string, number>> }) {
  const { items: meetups } = useCollection<Meetup>("meetups", { pageSize: 100 });
=======
export default function StageLegend({ max = 2, active = "" }: { max?: 2 | 3 | 4 | 5 | 6; active?: string }) {
  const stages = useMeetupStages();
>>>>>>> refs/heads/main
  const a = useWords("app");
  const count = (n: number) => fill(n === 1 ? a("legend.count_one") : a("legend.count"), { n });
  // The overview already holds the counts the server worked out; the list page counts its own records.
  const of = (key: string) => counts ? counts[key] ?? 0 : meetups.filter((m) => m.status === key).length;
  const all = counts ? STAGES.reduce((s, x) => s + of(x.key), 0) : meetups.length;
  const items = [
<<<<<<< refs/heads/feature/overview-dashboard-and-admin-platform-figures-ui
    ...STAGES.map((s) => ({ key: s.key, name: a(`stage.${s.key}`), code: count(of(s.key)), tone: s.tone, to: `/meetups?status=${s.key}` })),
    { key: "all", name: a("legend.all"), code: count(all), tone: "secondary" as const, to: "/meetups" },
=======
    ...STAGES.map((s) => ({ key: s.key, name: a(`stage.${s.key}`), code: count(stages.counts[s.key] ?? 0), tone: s.tone, to: `/meetups?status=${s.key}` })),
    { key: "all", name: a("legend.all"), code: count(stages.total), tone: "secondary" as const, to: "/meetups" },
>>>>>>> refs/heads/main
  ];
  return <SwatchCards items={items} max={max} active={active || "all"} />;
}
