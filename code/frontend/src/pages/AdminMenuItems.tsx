import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of menu items. */
export default function AdminMenuItems() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.menu");
  return <RequireRole roles={["admin"]}><ListPage collection="menu_items" title={title} nav={nav} /></RequireRole>;
}
