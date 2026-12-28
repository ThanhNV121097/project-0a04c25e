import { useState, type FormEvent } from "react";
import { T } from "../editable";
import { saveRecord } from "../data";
import ChartCard from "./ChartCard";
import Avatar from "./Avatar";
import Icon from "./Icon";
import { AUTH_LIMITS } from "../lib/auth";
import type { Viewer } from "../lib/app";
import type { Member } from "../lib/meetup";
import { BTN, FIELD, LABEL } from "../lib/tone";

/** Who you are here: your photo, your name (which you can change) and the role you act as. */
export default function ProfileCard({ member, viewer }: { member: Member; viewer: Viewer }) {
  const [name, setName] = useState(member.name);
  const [saved, setSaved] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    await saveRecord("members", { ...member, name: name.trim() });
    setSaved(true);
  };
  return (
    <ChartCard title={<T k="pages.account.profile.title" />}>
      <form onSubmit={submit} className="space-y-4">
        <div className="flex items-center gap-4">
          <Avatar name={member.name} src={member.avatar} size={64} />
          <p className="text-body"><span className="block font-bold text-ink">{viewer.email}</span><span className="text-ink-soft"><T k={`app.role.${viewer.role}`} /></span></p>
        </div>
        <div>
          <label htmlFor="profile-name" className={LABEL}><T k="pages.account.profile.name" /></label>
          <input id="profile-name" required value={name} onChange={(e) => { setName(e.target.value); setSaved(false); }} maxLength={AUTH_LIMITS.name} className={FIELD} />
        </div>
        <button type="submit" className={BTN}><Icon name="save" size={16} /><T k="pages.account.profile.save" /></button>
        {saved && <p role="status" className="text-body font-semibold text-success-text"><T k="pages.account.profile.saved" /></p>}
      </form>
    </ChartCard>
  );
}
