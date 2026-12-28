import { useCallback, useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { apiBase } from "./auth";
import type { Meetup, MenuItem, Order, Response } from "./meetup";

/**
 * A guest on an invite page has no account. Their answer is theirs by a personal
 * token: the one in the link they were given (?me=…) or the one this browser
 * remembers for the invite code. The token travels in X-Guest-Token and is
 * never part of a URL the server sees.
 */
const key = (code: string) => `chot:guest:${code}`;
const held = new Map<string, string>();

/** The token this browser holds for an invite: the link's, else the one it remembers. */
export function tokenFor(code: string, linked = new URLSearchParams(window.location.search).get("me") ?? ""): string {
  if (linked) return linked;
  const memory = held.get(code);
  if (memory) return memory;
  try {
    return localStorage.getItem(key(code)) ?? "";
  } catch {
    return "";
  }
}

export function rememberToken(code: string, token: string) {
  held.set(code, token);
  try {
    localStorage.setItem(key(code), token);
  } catch {
    // Storage refused: the personal link on screen still works.
  }
}

export interface InviteMeetup {
  id: string;
  name: string;
  description: string;
  status: Meetup["status"];
  organizer_name: string;
  slots: string[];
  chosen_slot?: string;
  orders_locked: boolean;
}

export interface InviteVenue {
  id: string;
  name: string;
  area: string;
}

/** What GET /v1/invites/{code} answers: the public facts, the café and menu, and the caller's own part. */
export interface Invite {
  meetup: InviteMeetup;
  venue?: InviteVenue;
  menu: MenuItem[];
  me: {
    response?: Response;
    orders: Order[];
    order_total: number;
    payment?: { id: string; amount: number; status: "unpaid" | "paid"; payer_name: string; has_bank: boolean };
  };
}

/** The API sends null for "no value"; the page was drawn against records that leave the key out. */
function dropNulls<T>(value: T): T {
  if (Array.isArray(value)) return value.map(dropNulls) as T;
  if (value && typeof value === "object") {
    return Object.fromEntries(Object.entries(value).filter(([, v]) => v !== null).map(([k, v]) => [k, dropNulls(v)])) as T;
  }
  return value;
}

/** A request to the API; a non-2xx answer throws the server's own words. */
async function request<T>(method: string, path: string, code: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const token = tokenFor(code);
  if (token) headers["X-Guest-Token"] = token;
  const res = await fetch(`${apiBase}/v1${path}`, {
    method,
    credentials: "include",
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = (await res.json().catch(() => null)) as T | { error?: { message?: string } } | null;
  if (!res.ok) {
    const message = (data as { error?: { message?: string } } | null)?.error?.message;
    throw new Error(message || "The server could not be reached.");
  }
  return dropNulls(data) as T;
}

export type InviteStatus = "loading" | "missing" | "error" | "ready";

/**
 * Everything the invite page needs, in one read: the meetup, its café and menu,
 * and this caller's own answer, drinks and share. 404 is the only "not valid".
 */
export function useInvite(code: string) {
  const [params] = useSearchParams();
  const linked = params.get("me") ?? "";
  const [state, setState] = useState<{ status: InviteStatus; invite?: Invite }>({ status: "loading" });
  const [round, setRound] = useState(0);

  useEffect(() => {
    let live = true;
    request<Invite>("GET", `/invites/${encodeURIComponent(code)}`, code)
      .then((invite) => {
        if (!live) return;
        // A link that opens an answer is worth keeping for the next visit from this browser.
        if (linked && invite.me.response) rememberToken(code, linked);
        setState({ status: "ready", invite });
      })
      .catch(async (err: unknown) => {
        if (!live) return;
        // 404 is the one answer that means the link is not valid; the server says nothing else about it.
        const missing = await notFound(code);
        setState((s) => (missing ? { status: "missing" } : s.invite ? s : { status: "error" }));
        void err;
      });
    return () => {
      live = false;
    };
  }, [code, linked, round]);

  const reload = useCallback(() => setRound((n) => n + 1), []);
  return { ...state, response: state.invite?.me.response, reload };
}

/** Whether the invite read answers 404, asked only after a failure, to tell "not valid" from "could not load". */
async function notFound(code: string): Promise<boolean> {
  try {
    const res = await fetch(`${apiBase}/v1/invites/${encodeURIComponent(code)}`, { credentials: "include", headers: { Accept: "application/json" } });
    return res.status === 404;
  } catch {
    return false;
  }
}

/** A Meetup of the shape the drink and calendar components take, built from the invite's public facts. */
export function meetupOf(invite: Invite, code: string): Meetup {
  const { meetup, venue } = invite;
  return {
    id: meetup.id,
    name: meetup.name,
    description: meetup.description,
    status: meetup.status,
    organizer: "",
    venue: venue?.id,
    slots: meetup.slots,
    chosen_slot: meetup.chosen_slot,
    date: (meetup.chosen_slot ?? meetup.slots[0] ?? "").slice(0, 10),
    invite_code: code,
    invited: 0,
    guests: 0,
    orders_locked: meetup.orders_locked,
    bill_total: 0,
    bill_shipping: 0,
    bill_discount: 0,
    bill_tip: 0,
    split_mode: "by_order",
    paid_by: "",
  };
}

/** The fields an answer carries; nothing else is sent. */
export interface AnswerBody {
  name: string;
  rsvp: "going" | "not_going";
  free_slots?: string[];
  area: string;
  budget: number;
  favourites: string;
  allergies: string;
}

/** A first answer. A guest gets a personal token back, once; a signed-in member does not. */
export async function createAnswer(code: string, body: AnswerBody): Promise<{ response: Response; token?: string }> {
  const created = await request<Response & { personal_token?: string }>("POST", "/responses", code, { invite_code: code, ...body });
  const { personal_token: token, ...response } = created;
  if (token) rememberToken(code, token);
  return { response: response as Response, token };
}

/** A change to the caller's own answer, by their token or their session. */
export function updateAnswer(code: string, id: string, body: Partial<AnswerBody>): Promise<Response> {
  return request<Response>("PUT", `/responses/${encodeURIComponent(id)}`, code, body);
}

/** How the caller wants to be reminded: the channel and the address or number, together. */
export function saveReminder(code: string, id: string, body: { reminder_channel: string; reminder_contact: string }): Promise<Response> {
  return request<Response>("PUT", `/responses/${encodeURIComponent(id)}`, code, body);
}
