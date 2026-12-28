import { Link } from "react-router-dom";
import { T } from "../editable";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import ChartCard from "../components/ChartCard";
import PlatformFigures from "../components/PlatformFigures";
import RequireRole from "../components/RequireRole";
import AdminsOnly from "../components/AdminsOnly";
import Icon from "../components/Icon";
import { useAdminFigures } from "../lib/overview";
import { BTN } from "../lib/tone";

<<<<<<< refs/heads/feature/overview-dashboard-and-admin-platform-figures-ui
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

/** Asked only once the role is known to be admin, so the platform endpoint is never called for anyone else. */
function AdminBody() {
  return <PlatformFigures data={useAdminFigures()} />;
}
=======
const TABLES = ["meetups", "members", "venues", "menu-items", "responses", "orders", "payments", "banks"] as const;
>>>>>>> refs/heads/main

/** The platform overview for the admin: how many meetups, members and dong have gone through, and the way into the data tables. */
export default function Admin() {
  usePageMeta("pages.admin.title", "pages.admin.description");
  return (
    <AppShell>
      <RequireRole roles={["admin"]} fallback={<AdminsOnly />}>
        <PageTitle k="pages.admin.title" testid="admin-title">
          <Link to="/admin/data/meetups" className={BTN}><Icon name="folder" size={16} /><T k="pages.admin.manage" /></Link>
        </PageTitle>
        <AdminBody />
      </RequireRole>
    </AppShell>
  );
}
