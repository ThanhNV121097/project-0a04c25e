import type { ReactNode } from "react";
import { T } from "../editable";
import Logo from "./Logo";
import Icon, { type IconName } from "./Icon";
import AppFooter from "./AppFooter";

const PROMISES: IconName[] = ["share", "date", "wallet"];

/**
 * Sign in and sign up: the sidebar's gradient as the whole ground and one white
 * card on it, a brand panel at the left and the form at the right.
 */
export default function AuthFrame({ page, children }: { page: "signIn" | "signUp"; children: ReactNode }) {
  return (
    <div className="min-h-screen bg-gradient-to-b from-sidebar-top to-sidebar-bottom px-4 py-8 sm:py-12">
      <main className="mx-auto w-full max-w-4xl">
        <div className="grid overflow-hidden rounded bg-surface shadow-md lg:grid-cols-2">
          <div className="bg-ground p-8 sm:p-10">
            <span className="text-accent-text"><Logo /></span>
            <T k={`pages.${page}.headline`} as="h1" className="mt-8 text-h1 font-bold text-ink" />
            <T k={`pages.${page}.lede`} as="p" className="mt-2 max-w-[48ch] text-body" />
            <ul className="mt-8 space-y-4">
              {PROMISES.map((name, i) => (
                <li key={name} className="flex gap-3 text-body">
                  <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-sm bg-accent text-accent-ink"><Icon name={name} size={18} /></span>
                  <T k={`pages.${page}.promises.${i}`} />
                </li>
              ))}
            </ul>
          </div>
          <div className="p-8 sm:p-10">{children}</div>
        </div>
        <div className="text-accent-ink"><AppFooter /></div>
      </main>
    </div>
  );
}
