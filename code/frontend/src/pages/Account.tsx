import { T } from "../editable";
import { useRecord } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import ChartCard from "../components/ChartCard";
import ProfileCard from "../components/ProfileCard";
import ReminderPrefs from "../components/ReminderPrefs";
import RoleCards from "../components/RoleCards";
import BankForm from "../components/BankForm";
import Icon, { type IconName } from "../components/Icon";
import { signOut } from "../lib/session";
import { useViewer } from "../lib/app";
import type { Member } from "../lib/meetup";
import { BTN_OUTLINE } from "../lib/tone";

const RULES: IconName[] = ["lock", "share", "qr"];

/** Your profile, how you are reminded, the bank details friends pay you at, and what each role may do. */
export default function Account() {
  usePageMeta("pages.account.title", "pages.account.description");
  const viewer = useViewer();
  const { item: member } = useRecord<Member>("members", viewer?.memberId);
  return (
    <AppShell>
      <PageTitle k="pages.account.title" testid="account-title">
        <button type="button" onClick={signOut} className={BTN_OUTLINE}><Icon name="logout" size={16} /><T k="pages.account.signOut" /></button>
      </PageTitle>
      <section className="grid grid-cols-1 gap-6 xl:grid-cols-12">
        <div className="min-w-0 space-y-6 xl:col-span-7">
          {member && viewer && <ProfileCard key={member.id} member={member} viewer={viewer} />}
          {member && <ReminderPrefs member={member} />}
          <ChartCard title={<T k="pages.account.bank.title" />}>
            <p className="mb-4 max-w-[60ch] text-body"><T k="pages.account.bank.line" /></p>
            {member && <BankForm key={`${member.id}-${member.account_no ?? ""}`} member={member} />}
          </ChartCard>
        </div>
        <div className="min-w-0 space-y-6 xl:col-span-5">
          <ChartCard title={<T k="pages.account.roles.title" />}><RoleCards /></ChartCard>
          <ChartCard title={<T k="pages.account.rules.title" />}>
            <ul className="space-y-3 text-body">
              {RULES.map((name, i) => (
                <li key={name} className="flex gap-3"><Icon name={name} size={18} className="mt-0.5 text-accent-text" /><T k={`pages.account.rules.items.${i}`} /></li>
              ))}
            </ul>
          </ChartCard>
        </div>
      </section>
    </AppShell>
  );
}
