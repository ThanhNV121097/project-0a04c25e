import { Suspense } from "react";
import { Outlet } from "react-router-dom";
import AppShell from "./AppShell";
import { Skeleton } from "./ui/skeleton";

/**
 * The one layout route of every signed-in screen: the sidebar and the top bar
 * are mounted here once, and only the Outlet inside them changes when the
 * address does. The Suspense is inside the shell on purpose: a page that is
 * still loading its code must blank the content area, never the menu.
 */
export default function ShellLayout() {
  return (
    <AppShell>
      <Suspense fallback={<Skeleton aria-busy="true" className="h-64 w-full" />}>
        <Outlet />
      </Suspense>
    </AppShell>
  );
}
