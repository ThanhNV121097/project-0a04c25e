import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { T } from "../editable";
import Logo from "./Logo";
import Icon from "./Icon";
import AppFooter from "./AppFooter";
import { BTN_OUTLINE } from "../lib/tone";

/** The few pages outside the app — the policies, the invite page — in the same white bar and pale ground, with no sidebar. */
export default function PublicShell({ children, width = "max-w-3xl" }: { children: ReactNode; width?: string }) {
  return (
    <div className="min-h-screen bg-ground text-ink">
      <header className="flex h-[var(--header-h)] items-center justify-between bg-surface px-4 shadow-md lg:px-6">
        <Link to="/" className="text-accent-text"><Logo /></Link>
        <Link to="/sign-in" className={BTN_OUTLINE}><Icon name="login" size={16} /><T k="app.public.signIn" /></Link>
      </header>
      <main className={`mx-auto px-4 py-8 lg:px-6 ${width}`}>
        {children}
        <AppFooter />
      </main>
    </div>
  );
}
