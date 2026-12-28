import { useSyncExternalStore } from "react";
import { apiBase, type Self } from "./auth";

/**
 * Who is signed in, on this browser: the server's session, read once with
 * GET /v1/sessions/current the first time a component asks, and kept in memory.
 * The cookie is HttpOnly, so nothing about the person is kept in the page's
 * storage.
 *
 *   useSession()          the person signed in, or null (also while loading).
 *   useSessionStatus()    "loading" until the server has answered, then "in" or "out".
 *   enterAs(self)         after sign-in or sign-up: a full page load to the person's home.
 *   signOut()             ends the session on the server, then a full page load to /sign-in.
 *
 * Entering and leaving are full page loads on purpose: the data layer caches
 * rows in memory, and a person's private fields must not survive into the next
 * person's session on the same tab.
 */
export interface Session {
  id: string;
  email: string;
  name: string;
  /** "organizer" or "admin" (the account's current role). */
  role?: string;
  avatar?: string;
}

export type SessionStatus = "loading" | "in" | "out";

interface State { status: SessionStatus; session: Session | null }

let state: State = { status: "loading", session: null };
let asked = false;
const listeners = new Set<() => void>();

function publish(next: State) {
  state = next;
  listeners.forEach((l) => l());
}

function sessionOf(self: Self): Session {
  return { id: self.id, email: self.email, name: self.name, role: self.role, avatar: self.avatar ?? undefined };
}

/** Asks the server once. A person with no session, or no answer at all, is signed out. */
function ask() {
  if (asked) return;
  asked = true;
  fetch(`${apiBase}/v1/sessions/current`, { credentials: "include", headers: { Accept: "application/json" } })
    .then(async (res) => (res.ok ? ((await res.json()) as { member?: Self }).member ?? null : null))
    .catch(() => null)
    .then((self) => publish(self ? { status: "in", session: sessionOf(self) } : { status: "out", session: null }));
}

function subscribe(onChange: () => void) {
  listeners.add(onChange);
  ask();
  return () => {
    listeners.delete(onChange);
  };
}

const read = () => state;
const readStatus = () => state.status;

/** The person signed in, or null. */
export function useSession(): Session | null {
  return useSyncExternalStore(subscribe, read, read).session;
}

/** Whether the server has answered yet, and what it said. */
export function useSessionStatus(): SessionStatus {
  return useSyncExternalStore(subscribe, readStatus, readStatus);
}

/** Leaves the sign-in or sign-up page for the person's home: /admin for an Admin, / for an Organizer. */
export function enterAs(self: Pick<Self, "role">): void {
  window.location.assign(self.role === "admin" ? "/admin" : "/");
}

/**
 * Ends the session. A network failure still leaves the page: the next load asks
 * the server. An answer that says the session was NOT ended (a failed delete)
 * does not, because the person must not be told they are signed out while the
 * server still has the session.
 */
export async function signOut(): Promise<void> {
  try {
    const res = await fetch(`${apiBase}/v1/sessions/current`, { method: "DELETE", credentials: "include" });
    if (!res.ok) return;
  } catch {
    // No answer: the next page load asks the server.
  }
  window.location.assign("/sign-in");
}

/** The role the person acts as, or "" when nobody is signed in. */
export function useRole(): string {
  return useSession()?.role ?? "";
}

/**
 * Whether the person may enter an area open to `roles`. An empty list is open
 * to anyone signed in; nobody signed in is never allowed.
 */
export function allowed(session: Session | null, roles?: readonly string[]): boolean {
  if (!session) return false;
  if (!roles || roles.length === 0) return true;
  const role = session.role ?? "";
  return roles.some((r) => r.trim().toLowerCase() === role);
}
