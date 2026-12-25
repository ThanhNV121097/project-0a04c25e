import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of survey answers. */
export default function AdminResponses() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.responses");
  return <RequireRole roles={["admin"]}><ListPage collection="responses" title={title} nav={nav} /></RequireRole>;
}
