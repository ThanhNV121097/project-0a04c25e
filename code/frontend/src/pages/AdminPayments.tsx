import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of payments. */
export default function AdminPayments() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.payments");
  return <RequireRole roles={["admin"]}><ListPage collection="payments" title={title} nav={nav} /></RequireRole>;
}
