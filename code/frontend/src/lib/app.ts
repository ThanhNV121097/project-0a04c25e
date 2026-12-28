import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useCollection } from "../data";
import { useSession } from "./session";
import { useDemo } from "./demo";
import type { Meetup, Member, Stage } from "./meetup";

const DEMO_EMAIL = "linh.nguyen@example.com";

export interface Viewer {
  email: string;
  name: string;
  role: "organizer" | "admin";
  /** The member this visitor acts as. A mock sign-in with an unknown address acts as the sample organizer. */
  memberId: string;
  avatar?: string;
}

/** Who is looking: the signed-in visitor, or the sample organizer while the design is being shown. */
export function useViewer(): Viewer | null {
  const session = useSession();
  const demo = useDemo();
  const email = session?.email ?? (demo ? DEMO_EMAIL : "");
  const { items } = useCollection<Member>("members", { where: { email: email || "-" }, pageSize: 1 });
  if (!email) return null;
  const member = items[0];
  return {
    email,
    // The record wins over the session's copy, so a renamed profile shows in the top bar at once.
    name: member?.name ?? session?.name ?? "",
    role: session?.role === "admin" ? "admin" : "organizer",
    memberId: member?.id ?? "m-linh",
    avatar: member?.avatar,
  };
}

/**
 * The meetup a page is about: the one in the address (?m=), else the first one
 * in the stage the page is for, else the newest. `choose` changes it.
 */
export function useFocusMeetup(prefer: readonly Stage[]) {
  const [params, setParams] = useSearchParams();
  const { items, loading } = useCollection<Meetup>("meetups", { pageSize: 100, sort: "-date" });
  const asked = params.get("m");
  const meetup =
    items.find((m) => m.id === asked) ??
    prefer.map((s) => items.find((m) => m.status === s)).find(Boolean) ??
    items[0];
  const choose = useCallback((id: string) => setParams({ m: id }, { replace: true }), [setParams]);
  return { meetup, meetups: items, choose, loading };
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
