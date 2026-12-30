import { useParams } from "react-router-dom";
import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import AppShell from "../components/AppShell";
import AdminsOnly from "../components/AdminsOnly";
import NotFound from "./NotFound";
import { useAdminNav } from "../lib/admin-nav";
import { spec as meetups } from "./AdminMeetups";
import { spec as members } from "./AdminMembers";
import { spec as venues } from "./AdminVenues";
import { spec as menuItems } from "./AdminMenuItems";
import { spec as responses } from "./AdminResponses";
import { spec as orders } from "./AdminOrders";
import { spec as payments } from "./AdminPayments";
import { spec as banks } from "./AdminBanks";

/** One management table: its address, its collection and the menu word that titles it. Each Admin<Name>.tsx says its own. */
export type TableSpec = { slug: string; collection: string; word: string };

// One page for every table, so moving between tables keeps the management menu mounted.
const TABLES: TableSpec[] = [meetups, members, venues, menuItems, responses, orders, payments, banks];

/** The management table the address names (/admin/data/:table). */
export default function AdminTable() {
  const { table } = useParams();
  const nav = useAdminNav();
  const words = useContent<Record<string, string>>("pages.admin.nav");
  const spec = TABLES.find((t) => t.slug === table);
  if (!spec) return <NotFound />;
  return (
    <RequireRole roles={["admin"]} fallback={<AppShell><AdminsOnly /></AppShell>}>
      <ListPage collection={spec.collection} title={words[spec.word] ?? ""} nav={nav} />
    </RequireRole>
  );
}
