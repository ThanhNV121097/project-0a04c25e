import { useContent } from "../editable";
import type { NavGroup } from "../components/DashboardLayout";

const ITEMS = [
  { to: "/admin/data/meetups", key: "meetups", icon: "bookings" },
  { to: "/admin/data/members", key: "members", icon: "people" },
  { to: "/admin/data/venues", key: "venues", icon: "store" },
  { to: "/admin/data/menu-items", key: "menu", icon: "coffee" },
  { to: "/admin/data/responses", key: "responses", icon: "reports" },
  { to: "/admin/data/orders", key: "orders", icon: "orders" },
  { to: "/admin/data/payments", key: "payments", icon: "wallet" },
  { to: "/admin/data/banks", key: "banks", icon: "card" },
] as const;

/** The management area's menu: back to the platform overview, then one line per table. */
export function useAdminNav(): NavGroup[] {
  const words = useContent<Record<string, string>>("pages.admin.nav");
  return [
    { items: [{ to: "/admin", label: words.back, icon: "dashboard" }] },
    { heading: words.tables, items: ITEMS.map((i) => ({ to: i.to, label: words[i.key], icon: i.icon })) },
  ];
}
