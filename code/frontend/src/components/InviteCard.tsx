import { T } from "../editable";
import { useCollection } from "../data";
import { businessNow } from "../lib/format";
import type { Meetup } from "../lib/meetup";
import CopyButton from "./CopyButton";

/** The sidebar's foot, where the template has its upgrade card: the invite link of the next meetup, to copy and send. */
export default function InviteCard() {
  const { items } = useCollection<Meetup>("meetups", { where: { status: ["surveying", "locked", "ordering"] }, sort: "date", pageSize: 20 });
  const today = businessNow().day;
  const next = items.find((m) => m.date >= today) ?? items[0];
  if (!next) return null;
  const path = `/join/${next.invite_code}`;
  return (
    <div className="mx-4 mb-4 mt-auto rounded bg-accent-ink/10 p-4 text-accent-ink">
      <p className="text-fine font-bold uppercase tracking-wider"><T k="app.invite.label" /></p>
      <p className="mt-1 break-words text-body font-semibold">{next.name}</p>
      <code data-testid="sidebar-invite" className="mt-2 block break-all rounded-sm bg-accent-ink/10 px-2 py-1 text-fine">{path}</code>
      <CopyButton value={`${window.location.origin}${path}`} className="mt-3 inline-flex min-h-9 w-full items-center justify-center gap-2 rounded-sm bg-success px-3 py-1.5 text-body font-semibold text-status-ink hover:opacity-90" />
    </div>
  );
}
