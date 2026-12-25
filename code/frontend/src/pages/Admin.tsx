import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import FigureCard from "../components/FigureCard";
import ChartCard from "../components/ChartCard";
import LineChart from "../components/LineChart";
import RingChart from "../components/RingChart";
import ProgressRows from "../components/ProgressRows";
import RequireRole from "../components/RequireRole";
import Icon from "../components/Icon";
import { formatPrice } from "../lib/format";
import { grandTotal } from "../lib/split";
import { monthlyCount } from "../lib/stats";
import { useWords } from "../lib/words";
import { STAGES, fill, indexById, type Meetup, type Member, type Payment } from "../lib/meetup";
import { BTN } from "../lib/tone";

const TABLES = ["meetups", "members", "venues", "menu-items", "responses", "orders", "payments", "banks"] as const;

/** What anyone who is not an admin sees: no figures, no title of the platform page, no way into the tables. */
function Denied() {
  return (
    <>
      <PageTitle k="pages.admin.denied.title" testid="admin-denied" />
      <ChartCard title={<T k="pages.admin.denied.card" />}>
        <p className="max-w-[60ch] text-body"><T k="pages.admin.denied.line" /></p>
      </ChartCard>
    </>
  );
}

/** The platform overview for the admin: how many meetups, members and dong have gone through, and the way into the data tables. */
export default function Admin() {
  usePageMeta("pages.admin.title", "pages.admin.description");
  return (
    <AppShell>
      <RequireRole roles={["admin"]} fallback={<Denied />}>
        <PageTitle k="pages.admin.title" testid="admin-title">
          <Link to="/admin/data/meetups" className={BTN}><Icon name="folder" size={16} /><T k="pages.admin.manage" /></Link>
        </PageTitle>
        <AdminBody />
      </RequireRole>
    </AppShell>
  );
}

function AdminBody() {
  const { items: meetups } = useCollection<Meetup>("meetups", { pageSize: 100 });
  const { items: members } = useCollection<Member>("members", { pageSize: 100 });
  const { items: payments } = useCollection<Payment>("payments", { pageSize: 300 });
  const months = useContent<string[]>("app.months");
  const w = useWords("pages.admin");
  const a = useWords("app");
  const split = meetups.reduce((s, m) => s + grandTotal({ total: m.bill_total, shipping: m.bill_shipping, discount: m.bill_discount, tip: m.bill_tip }), 0);
  const all = payments.reduce((s, p) => s + p.amount, 0);
  const back = payments.filter((p) => p.status === "paid").reduce((s, p) => s + p.amount, 0);
  const rate = all ? Math.round((100 * back) / all) : 0;
  const memberBy = indexById(members);
  const byOrganizer = new Map<string, number>();
  meetups.forEach((m) => byOrganizer.set(m.organizer, (byOrganizer.get(m.organizer) ?? 0) + 1));
  const top = [...byOrganizer.entries()].sort((x, y) => y[1] - x[1]).slice(0, 5);
  const most = Math.max(1, ...top.map(([, n]) => n));
  const tones = ["accent", "success", "info", "warning", "danger"] as const;
  return (
    <>
      <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4" aria-label={w("figures")}>
        <FigureCard label={<T k="pages.admin.fig.meetups" />} tone="accent" icon="bookings" count>{meetups.length}</FigureCard>
        <FigureCard label={<T k="pages.admin.fig.members" />} tone="success" icon="people" count>{members.length}</FigureCard>
        <FigureCard label={<T k="pages.admin.fig.split" />} tone="info" icon="wallet">{formatPrice(split)}</FigureCard>
        <FigureCard label={<T k="pages.admin.fig.rate" />} tone="warning" icon="done" bar={rate} sub={fill(w("fig.rateSub"), { n: formatPrice(all - back) })}>{rate}%</FigureCard>
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 xl:grid-cols-12">
        <ChartCard title={<T k="pages.admin.line.title" />} className="xl:col-span-8"><LineChart points={monthlyCount(meetups, months)} format={(n) => String(n)} label={w("line.aria")} /></ChartCard>
        <ChartCard title={<T k="pages.admin.ring.title" />} className="xl:col-span-4">
          <RingChart label={w("ring.aria")} slices={STAGES.map((s) => ({ key: s.key, label: a(`stage.${s.key}`), value: meetups.filter((m) => m.status === s.key).length, tone: s.tone }))} />
        </ChartCard>
      </section>
      <section className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
        <ChartCard title={<T k="pages.admin.top.title" />}>
          <ProgressRows rows={top.map(([id, n], i) => ({ key: id, label: memberBy[id]?.name ?? id, value: Math.round((100 * n) / most), text: String(n), tone: tones[i % tones.length] }))} />
        </ChartCard>
        <ChartCard title={<T k="pages.admin.data.title" />}>
          <p className="mb-3 max-w-[60ch] text-body"><T k="pages.admin.data.line" /></p>
          <ul className="grid gap-x-6 gap-y-1 sm:grid-cols-2">
            {TABLES.map((t) => (
              <li key={t}><Link to={`/admin/data/${t}`} className="inline-flex items-center gap-2 py-1 text-body font-semibold text-accent-text hover:underline"><Icon name="arrow" size={14} />{w(`nav.${t === "menu-items" ? "menu" : t}`)}</Link></li>
            ))}
          </ul>
        </ChartCard>
      </section>
    </>
  );
}
