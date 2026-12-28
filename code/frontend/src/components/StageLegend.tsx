import SwatchCards from "./SwatchCards";
import { useWords } from "../lib/words";
import { useMeetupStages } from "../lib/create-and-manage-meetups-meetups-and-invite-link";
import { STAGES, fill } from "../lib/meetup";

/** The six meetup stages as colour swatch cards: a legend that is also the filter into the list. */
export default function StageLegend({ max = 2, active = "" }: { max?: 2 | 3 | 4 | 5 | 6; active?: string }) {
  const stages = useMeetupStages();
  const a = useWords("app");
  const count = (n: number) => fill(n === 1 ? a("legend.count_one") : a("legend.count"), { n });
  const items = [
    ...STAGES.map((s) => ({ key: s.key, name: a(`stage.${s.key}`), code: count(stages.counts[s.key] ?? 0), tone: s.tone, to: `/meetups?status=${s.key}` })),
    { key: "all", name: a("legend.all"), code: count(stages.total), tone: "secondary" as const, to: "/meetups" },
  ];
  return <SwatchCards items={items} max={max} active={active || "all"} />;
}
