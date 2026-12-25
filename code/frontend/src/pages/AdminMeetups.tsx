import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import { useAdminNav } from "../lib/admin-nav";

/** The management table of meetups. */
export default function AdminMeetups() {
  const nav = useAdminNav();
  const title = useContent<string>("pages.admin.nav.meetups");
  return <RequireRole roles={["admin"]}><ListPage collection="meetups" title={title} nav={nav} /></RequireRole>;
}
