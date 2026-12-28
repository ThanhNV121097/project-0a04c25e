import { type ReactNode } from "react";
import { Navigate } from "react-router-dom";
import { allowed, useSession, useSessionStatus } from "../lib/session";
import AppShell from "./AppShell";
import AdminsOnly from "./AdminsOnly";

/**
 * Keeps an area to the roles it belongs to: a visitor who is signed out goes
 * to /sign-in, one signed in with another role is told the area is for admins
 * (the only role-gated area this site has). Say the same in design/pages.json
 * ("roles"): the walk reads it and reports a page that draws anyway.
 *
 * A courtesy to the person, not a defence: the server answers 403 to every
 * admin endpoint called by an Organizer.
 */
export default function RequireRole({ roles, children, fallback }: {
  roles: readonly string[];
  children: ReactNode;
  /** What to show instead of the default "Admins only" page. */
  fallback?: ReactNode;
}) {
  const session = useSession();
  const status = useSessionStatus();
  // The server has not answered yet: drawing nothing beats sending a signed-in person to sign in.
  if (status === "loading") return null;
  if (!session) return <Navigate to="/sign-in" replace />;
  if (allowed(session, roles)) return <>{children}</>;
  if (fallback !== undefined) return <>{fallback}</>;
  return <AppShell><AdminsOnly /></AppShell>;
}
