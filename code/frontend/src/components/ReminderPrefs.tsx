import { T } from "../editable";
import { saveRecord } from "../data";
import ChartCard from "./ChartCard";
import Icon from "./Icon";
import { useWords } from "../lib/words";
import type { Member } from "../lib/meetup";
import { FOCUS } from "../lib/tone";

/** How you want to be reminded, one day and one hour before each meetup: by email or on Zalo. */
export default function ReminderPrefs({ member }: { member: Member }) {
  const w = useWords("pages.account.remind");
  const channel = member.reminder_channel ?? "email";
  return (
    <ChartCard title={<T k="pages.account.remind.title" />}>
      <p className="mb-4 max-w-[60ch] text-body"><T k="pages.account.remind.line" /></p>
      <div role="radiogroup" aria-label={w("title")} className="grid gap-3 sm:grid-cols-2">
        {([["email", "mail"], ["zalo", "chat"]] as const).map(([k, icon]) => (
          <button key={k} type="button" role="radio" aria-checked={channel === k} onClick={() => saveRecord("members", { ...member, reminder_channel: k })}
            className={`flex items-center gap-3 rounded border p-3 text-left text-body font-bold ${FOCUS} ${channel === k ? "border-accent bg-accent-soft text-ink" : "border-line bg-surface text-ink hover:bg-ground"}`}>
            <Icon name={icon} size={18} className="text-accent-text" />{w(k)}
          </button>
        ))}
      </div>
    </ChartCard>
  );
}
