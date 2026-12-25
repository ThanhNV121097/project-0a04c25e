import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of members. */
export default function AdminMembers() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.members");
  return <RequireRole roles={["admin"]}><ListPage collection="members" title={title} nav={nav} /></RequireRole>;
}
