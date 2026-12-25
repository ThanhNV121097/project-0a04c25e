import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import { T, useContent, useList } from "../editable";
import { useCollection } from "../data";
import Icon from "./Icon";
import Logo from "./Logo";
import MenuToggle from "./MenuToggle";
import MobileMenu from "./MobileMenu";
import SideNav from "./SideNav";
import Avatar from "./Avatar";
import PhotoCredits from "./PhotoCredits";
import { LegalLine } from "./PolicyPage";
import { signOut } from "../lib/session";
import { useViewer } from "../lib/app";
import { FOCUS } from "../lib/tone";

/**
 * The signed-in screen of the template: the gradient sidebar down the left, a
 * white top bar with a search field and the user at the right, the work on the
 * pale ground, and one thin footer. Below 1024px the sidebar is the solid
 * full-screen menu. A visitor who is not signed in is sent to sign in.
 */
export default function AppShell({ children }: { children: ReactNode }) {
  const viewer = useViewer();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const [open, setOpen] = useState(false);
  const [q, setQ] = useState("");
  const searchLabel = useContent<string>("app.search.label");
  const placeholder = useContent<string>("app.search.placeholder");
  const bell = useContent<string>("app.bell");
  const signOutLabel = useContent<string>("app.signOut");
  const links = useList<{ label: string; to: string }>("app.footer.links");
  const { total: unpaid } = useCollection("payments", { where: { status: "unpaid" }, pageSize: 1 });
  useEffect(() => { setOpen(false); }, [pathname]);
  if (!viewer) return <Navigate to="/sign-in" replace />;

  const search = (e: FormEvent) => {
    e.preventDefault();
    navigate(q.trim() ? `/meetups?q=${encodeURIComponent(q.trim())}` : "/meetups");
  };
  const icon = `inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-pill text-ink-soft hover:bg-ground hover:text-ink ${FOCUS}`;

  return (
    <div className="min-h-screen bg-ground text-ink">
      <aside className="fixed inset-y-0 left-0 z-40 hidden w-[var(--sidebar-w)] overflow-y-auto bg-gradient-to-b from-sidebar-top to-sidebar-bottom text-accent-ink lg:flex">
        <SideNav role={viewer.role} />
      </aside>

      <div className="lg:pl-[var(--sidebar-w)]">
        <header className="sticky top-0 z-30 flex h-[var(--header-h)] items-center gap-2 bg-surface px-4 shadow-md lg:px-6">
          <MenuToggle open={open} onToggle={() => setOpen((o) => !o)} className="lg:hidden" />
          <form role="search" onSubmit={search} className="flex min-w-0 max-w-sm flex-1">
            <input type="search" value={q} onChange={(e) => setQ(e.target.value)} placeholder={placeholder} aria-label={searchLabel} maxLength={80}
              className={`min-w-0 flex-1 rounded-l-sm border border-r-0 border-field bg-ground px-3 py-2 text-body text-ink placeholder:text-ink-soft ${FOCUS}`} />
            <button type="submit" aria-label={searchLabel} className={`inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-r-sm bg-accent text-accent-ink hover:opacity-90 ${FOCUS}`}>
              <Icon name="search" size={16} />
            </button>
          </form>
          <div className="ml-auto flex shrink-0 items-center gap-1">
            <Link to="/bill" aria-label={`${bell}: ${unpaid}`} className={`relative ${icon}`}>
              <Icon name="notify" size={18} />
              {unpaid > 0 && (
                <span className="absolute right-0.5 top-0.5 flex h-4 min-w-4 items-center justify-center rounded-pill bg-danger px-1 text-fine font-bold text-danger-ink">{unpaid}</span>
              )}
            </Link>
            <span aria-hidden="true" className="mx-2 hidden h-8 w-px bg-line sm:block" />
            <Link to="/account" className={`flex items-center gap-3 rounded-sm px-1 py-1 ${FOCUS}`}>
              <span className="hidden text-right leading-tight sm:block">
                <span className="block text-body font-semibold text-ink">{viewer.name}</span>
                <span className="block text-fine text-ink-soft"><T k={`app.role.${viewer.role}`} /></span>
              </span>
              <Avatar name={viewer.name} src={viewer.avatar} size={32} />
            </Link>
            <button type="button" onClick={signOut} aria-label={signOutLabel} className={icon}>
              <Icon name="logout" size={18} />
            </button>
          </div>
        </header>

        <main className="mx-auto max-w-page px-4 pb-6 pt-6 lg:px-6">
          {children}
          <footer className="mt-10 border-t border-line pt-6 text-center text-fine text-ink-soft">
            <p><T k="app.footer.line" /> <LegalLine /></p>
            <nav aria-label={useContent<string>("app.footer.label")} className="mt-2 flex flex-wrap justify-center gap-x-4 gap-y-1">
              {links.map((l, i) => <Link key={l.to} to={l.to} className="hover:text-ink hover:underline"><T k={`app.footer.links.${i}.label`} /></Link>)}
            </nav>
            <PhotoCredits className="mt-2" />
          </footer>
        </main>
      </div>

      <MobileMenu open={open} onClose={() => setOpen(false)}>
        <div className="-mx-[var(--gutter)] -my-10 flex flex-1 flex-col bg-gradient-to-b from-sidebar-top to-sidebar-bottom text-accent-ink">
          <SideNav role={viewer.role} onNavigate={() => setOpen(false)} />
        </div>
      </MobileMenu>
    </div>
  );
}

export { Logo };
