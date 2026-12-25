import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of venues. */
export default function AdminVenues() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.venues");
  return <RequireRole roles={["admin"]}><ListPage collection="venues" title={title} nav={nav} /></RequireRole>;
}
