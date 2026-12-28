import { useCallback, useEffect, useRef, useState } from "react";
import { UNREACHABLE } from "./site-data";
import { changed, watch } from "./site-store";
import type { Order, Size } from "./meetup";

/**
 * The drinks API: a person's own lines, the organizer's lock and totals, and the
 * café's menu. Who is asking is never sent: the server reads it from the session
 * cookie or, on the invite page, from the personal token in X-Guest-Token.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

export type OrderFailure = "locked" | "not_going" | "invalid" | "forbidden";

export class OrderError extends Error {
  readonly code: OrderFailure;
  constructor(code: OrderFailure) {
    super(code);
    this.code = code;
  }
}

export interface OrderDraft { item: string; size: Size; sugar: string; ice: string; note: string; qty: number }

export interface PersonTotal { person_key: string; name: string; member: string | null; drinks: number; amount: number }
export interface DrinkTotal { item: string; name: string; m: number; l: number; qty: number; amount: number }
export interface Waiting { person_key: string; name: string; member: string | null }

/** `GET /v1/meetups/{id}/order-summary`: every figure of the Drinks page. */
export interface OrderSummary {
  meetup_id: string;
  orders_locked: boolean;
  lines: number;
  drinks_ordered: number;
  order_total: number;
  going: number;
  people_ordered: number;
  still_to_order: Waiting[];
  by_person: PersonTotal[];
  by_drink: DrinkTotal[];
}

class ApiError extends Error {
  constructor(message: string, readonly status: number, readonly code: string) {
    super(message);
  }
}

async function send(method: string, path: string, body?: unknown, token?: string): Promise<unknown> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers["X-Guest-Token"] = token;
  let res: Response;
  try {
    res = await fetch(`${apiBase}/v1${path}`, {
      method,
      credentials: "include",
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new Error(UNREACHABLE);
  }
  if (res.status === 204) return undefined;
  let data: unknown;
  try {
    data = await res.json();
  } catch {
    throw new Error(UNREACHABLE);
  }
  if (!res.ok) {
    const error = (data as { error?: { message?: unknown; details?: { code?: unknown }[] } } | null)?.error;
    const code = error?.details?.[0]?.code;
    throw new ApiError(typeof error?.message === "string" && error.message ? error.message : UNREACHABLE, res.status, typeof code === "string" ? code : "");
  }
  return data;
}

/** The four refusals the screens know; anything else (network, 5xx) is left as it is. */
function refusal(e: unknown): never {
  if (e instanceof ApiError) {
    if (e.status === 409 && e.code === "ORDERS_LOCKED") throw new OrderError("locked");
    if (e.status === 403 && e.code === "NOT_GOING") throw new OrderError("not_going");
    if (e.status === 403) throw new OrderError("forbidden");
    if (e.status === 404 || e.status === 422 || (e.status === 409 && e.code === "VENUE_NOT_LOCKED")) throw new OrderError("invalid");
  }
  throw e;
}

/** The personal token of this browser on an invite page: ?me=, else what it remembers for the invite code. */
export function guestToken(code: string): string {
  try {
    return new URLSearchParams(window.location.search).get("me") || localStorage.getItem(`chot:guest:${code}`) || "";
  } catch {
    return "";
  }
}

const withoutNull = (o: Order): Order => ({ ...o, member: o.member ?? undefined });

/** Every line of one meetup, others' too, kept in step with each write made here. */
export function useOrders(meetupId: string, token = "") {
  const [state, setState] = useState<{ orders: Order[]; loading: boolean }>({ orders: [], loading: true });
  const seq = useRef(0);
  const load = useCallback(async () => {
    const mine = ++seq.current;
    try {
      const all: Order[] = [];
      for (let page = 1; ; page += 1) {
        const answer = (await send("GET", `/orders?meetup=${encodeURIComponent(meetupId)}&limit=100&page=${page}`, undefined, token)) as { items?: Order[]; total?: number };
        const items = answer.items ?? [];
        all.push(...items.map(withoutNull));
        if (items.length === 0 || all.length >= (answer.total ?? 0)) break;
      }
      if (seq.current === mine) setState({ orders: all, loading: false });
    } catch {
      if (seq.current === mine) setState({ orders: [], loading: false });
    }
  }, [meetupId, token]);
  useEffect(() => {
    void load();
    return () => {
      seq.current += 1;
    };
  }, [load]);
  useEffect(() => {
    return watch("orders", () => void load());
  }, [load]);
  return state;
}

/** The figures and tables of one meetup's orders; undefined while they load or when the caller may not read them. */
export function useOrderSummary(meetupId: string) {
  const [state, setState] = useState<{ summary?: OrderSummary; loading: boolean }>({ loading: true });
  const seq = useRef(0);
  const load = useCallback(async () => {
    const mine = ++seq.current;
    try {
      const summary = (await send("GET", `/meetups/${encodeURIComponent(meetupId)}/order-summary`)) as OrderSummary;
      if (seq.current === mine) setState({ summary, loading: false });
    } catch {
      if (seq.current === mine) setState({ loading: false });
    }
  }, [meetupId]);
  useEffect(() => {
    void load();
    return () => {
      seq.current += 1;
    };
  }, [load]);
  useEffect(() => {
    const stops = [watch("orders", () => void load()), watch("meetups", () => void load())];
    return () => stops.forEach((stop) => stop());
  }, [load]);
  return state;
}

/** Adds a line for the person asking. The first drink on a Locked meetup moves it to Ordering. */
export async function addOrder(meetupId: string, draft: OrderDraft, token?: string): Promise<void> {
  try {
    await send("POST", "/orders", { meetup: meetupId, ...draft }, token);
  } catch (e) {
    refusal(e);
  }
  changed("orders");
  changed("meetups");
}

/** Removes one of the person's own lines. */
export async function removeOrder(order: Order, token?: string): Promise<void> {
  try {
    await send("DELETE", `/orders/${encodeURIComponent(order.id)}`, undefined, token);
  } catch (e) {
    refusal(e);
  }
  changed("orders");
}

/** The organizer's "Lock orders": final, and it needs a café. */
export async function lockOrders(meetupId: string): Promise<void> {
  try {
    await send("POST", `/meetups/${encodeURIComponent(meetupId)}/order-lock`, {});
  } catch (e) {
    refusal(e);
  }
  changed("meetups");
}

/** The organizer adds a drink to a café's menu. */
export async function addMenuItem(venueId: string, dish: { name: string; priceM: number; priceL?: number }): Promise<void> {
  try {
    await send("POST", "/menu_items", { venue: venueId, name: dish.name.trim(), price_m: dish.priceM, price_l: dish.priceL || null });
  } catch (e) {
    refusal(e);
  }
  changed("menu_items");
}
