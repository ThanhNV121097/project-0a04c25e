import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of banks. */
export default function AdminBanks() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.banks");
  return <RequireRole roles={["admin"]}><ListPage collection="banks" title={title} nav={nav} /></RequireRole>;
}
