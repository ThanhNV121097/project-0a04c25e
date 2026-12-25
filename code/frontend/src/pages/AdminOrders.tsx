import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of drink orders. */
export default function AdminOrders() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.orders");
  return <RequireRole roles={["admin"]}><ListPage collection="orders" title={title} nav={nav} /></RequireRole>;
}
