import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useCollection, useRecord } from "../data";
import { useSession } from "./session";
import type { Meetup, Member, Stage } from "./meetup";

export interface Viewer {
  email: string;
  name: string;
  role: "organizer" | "admin";
  /** The member record of the signed-in account. */
  memberId: string;
  avatar?: string;
}

/** Who is looking: the signed-in person, or null. */
export function useViewer(): Viewer | null {
  const session = useSession();
  // By id: a filter on email is refused to everyone but an Admin.
  const { item: member } = useRecord<Member>("members", session?.id);
  if (!session) return null;
  return {
    email: session.email,
    // The record wins over the session's copy, so a renamed profile shows in the top bar at once.
    name: member?.name ?? session.name,
    role: session.role === "admin" ? "admin" : "organizer",
    memberId: session.id,
    avatar: member?.avatar ?? session.avatar,
  };
}

/**
 * The meetup a page is about: the one in the address (?m=), else the first one
 * in the stage the page is for, else the newest. `choose` changes it.
 */
export function useFocusMeetup(prefer: readonly Stage[]) {
  const [params, setParams] = useSearchParams();
  const { items, loading, error } = useCollection<Meetup>("meetups", { pageSize: 100, sort: "-date" });
  const asked = params.get("m");
  const meetup =
    items.find((m) => m.id === asked) ??
    prefer.map((s) => items.find((m) => m.status === s)).find(Boolean) ??
    items[0];
  const choose = useCallback((id: string) => setParams({ m: id }, { replace: true }), [setParams]);
  return { meetup, meetups: items, choose, loading, error };
}

/** True once the element has been on screen: charts start drawing then (see index.css). */
export function useSeen<T extends HTMLElement>() {
  const ref = useRef<T>(null);
  const [seen, setSeen] = useState(false);
  useEffect(() => {
    const el = ref.current;
    if (!el) return undefined;
    const io = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        setSeen(true);
        io.disconnect();
      }
    }, { threshold: 0.2 });
    io.observe(el);
    return () => { io.disconnect(); };
  }, []);
  return [ref, seen] as const;
}
