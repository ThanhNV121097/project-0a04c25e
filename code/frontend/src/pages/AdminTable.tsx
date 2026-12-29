import { useParams } from "react-router-dom";
import { useContent } from "../editable";
import ListPage from "../components/admin/ListPage";
import RequireRole from "../components/RequireRole";
import AppShell from "../components/AppShell";
import AdminsOnly from "../components/AdminsOnly";
import NotFound from "./NotFound";
import { useAdminNav } from "../lib/admin-nav";

// One page for every table, so moving between tables keeps the management menu mounted.
const TABLES = [
  { slug: "meetups", collection: "meetups", word: "meetups" },
  { slug: "members", collection: "members", word: "members" },
  { slug: "venues", collection: "venues", word: "venues" },
  { slug: "menu-items", collection: "menu_items", word: "menu" },
  { slug: "responses", collection: "responses", word: "responses" },
  { slug: "orders", collection: "orders", word: "orders" },
  { slug: "payments", collection: "payments", word: "payments" },
  { slug: "banks", collection: "banks", word: "banks" },
] as const;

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
