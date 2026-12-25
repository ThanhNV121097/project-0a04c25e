import { Link, useLocation } from "react-router-dom";
import Icon, { type IconName } from "./Icon";
import Logo from "./Logo";
import InviteCard from "./InviteCard";
import { useContent } from "../editable";

interface Item {
  label: string;
  to: string;
  icon: IconName;
}
interface Group {
  label: string;
  role?: string;
  items: Item[];
}

/**
 * GRADIENT SIDEBAR content: the mark and name, grouped white links with small
 * icons, hairline rules between groups, tiny capital group labels and the
 * invite-link card at the foot. Used by the desktop column and the phone menu.
 */
export default function SideNav({ role, onNavigate }: { role: string; onNavigate?: () => void }) {
  const groups = useContent<Group[]>("app.nav.groups");
  const label = useContent<string>("app.nav.label");
  const { pathname } = useLocation();
  const visible = groups.filter((g) => !g.role || g.role === role);
  const here = visible
    .flatMap((g) => g.items)
    .filter((i) => (i.to === "/" ? pathname === "/" : pathname === i.to || pathname.startsWith(`${i.to}/`)))
    .sort((a, b) => b.to.length - a.to.length)[0];
  return (
    <div className="flex min-h-full flex-1 flex-col">
      <Link to="/" onClick={onNavigate} className="flex h-[var(--header-h)] shrink-0 items-center border-b border-accent-ink/15 px-5 text-accent-ink">
        <Logo />
      </Link>
      <nav aria-label={label}>
        {visible.map((g, gi) => (
          <div key={g.label || gi} className={gi > 0 ? "border-t border-accent-ink/15" : ""}>
            {g.label && <p className="px-5 pb-1 pt-4 text-fine font-bold uppercase tracking-wider text-accent-ink/80">{g.label}</p>}
            <ul className="pb-2">
              {g.items.map((i) => {
                const active = here?.to === i.to;
                return (
                  <li key={i.to}>
                    <Link to={i.to} onClick={onNavigate} aria-current={active ? "page" : undefined}
                      className={`flex items-center gap-3 px-5 py-3 text-body text-accent-ink transition-colors hover:bg-sidebar-bottom/25 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent-ink ${active ? "bg-sidebar-bottom/40 font-bold" : "font-semibold"}`}>
                      <Icon name={i.icon} size={16} />
                      {i.label}
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </nav>
      <InviteCard />
    </div>
  );
}
