import { Link } from "react-router-dom";
import { T } from "../editable";
import { usePageMeta } from "../seo";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import PlatformFigures from "../components/PlatformFigures";
import RequireRole from "../components/RequireRole";
import AdminsOnly from "../components/AdminsOnly";
import Icon from "../components/Icon";
import { useAdminFigures } from "../lib/overview";
import { BTN } from "../lib/tone";

/** Asked only once the role is known to be admin, so the platform endpoint is never called for anyone else. */
function AdminBody() {
  const { data, ready } = useAdminFigures();
  // Not drawn at all until the figures are in: zeros that then change would be read as the answer.
  return ready ? <PlatformFigures data={data} /> : null;
}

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
