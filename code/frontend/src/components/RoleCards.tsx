import { T } from "../editable";
import Grid from "./Grid";
import Icon, { type IconName } from "./Icon";
import { TONES } from "../lib/tone";
import type { Tone } from "../lib/meetup";

const ROLES: { key: string; tone: Tone; icon: IconName }[] = [
  { key: "organizer", tone: "accent", icon: "bookings" },
  { key: "guest", tone: "info", icon: "people" },
];

/** The two roles as solid colour swatch cards, each with what it can and cannot do. */
export default function RoleCards() {
  return (
    <Grid count={2} max={2} phone={1} className="gap-4">
      {ROLES.map((r) => (
        <div key={r.key} className={`h-full rounded p-5 shadow-md ${TONES[r.tone].swatch} ${TONES[r.tone].ink}`}>
          <Icon name={r.icon} size={22} />
          <p className="mt-2 text-h3 font-bold"><T k={`pages.account.roles.${r.key}.name`} /></p>
          <p className="mt-1 text-body"><T k={`pages.account.roles.${r.key}.line`} /></p>
          <p className="mt-3 text-fine font-bold uppercase tracking-wider"><T k={`pages.account.roles.${r.key}.code`} /></p>
        </div>
      ))}
    </Grid>
  );
}
