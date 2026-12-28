/**
 * The bill split's API client: the page's data, the live shares while the
 * organizer types, the save, the paid marks and the transfer QR. Every share is
 * worked out by the server; this module only asks.
 */
import { useCallback, useEffect, useState } from "react";
import { apiBase } from "./auth";
import { HttpError, UNREACHABLE } from "./site-data";
import type { Stage } from "./meetup";
import type { Bill, SplitMode } from "./split";

export interface BillRow {
  person_key: string;
  name: string;
  member: string | null;
  ordered_amount: number;
  share: number;
  payment: string | null;
  status: "paid" | "unpaid" | null;
  paid_at: string | null;
  is_payer: boolean;
}

export interface BillPayer {
  member: string;
  name: string;
  has_bank: boolean;
}

export interface BillData {
  meetup_id: string;
  stage: Stage;
  has_orders: boolean;
  is_saved: boolean;
  bill_total: number;
  bill_shipping: number;
  bill_discount: number;
  bill_tip: number;
  split_mode: SplitMode;
  paid_by: string | null;
  payer: BillPayer;
  grand_total: number;
  paid_so_far: number;
  still_to_collect: number;
  people_paid: number;
  people_total: number;
  people: BillRow[];
}

export interface Preview {
  grand_total: number;
  assigned: number;
  unassigned: number;
  payer: BillPayer;
  people: BillRow[];
}

export interface QrData {
  payment: string;
  amount: number;
  memo: string;
  payer_name: string;
  caption: string | null;
  has_bank: boolean;
  image: string | null;
}

/** What the invite page's `me.payment` holds: the guest's share and who it goes to. */
export interface MyPayment {
  id: string;
  amount: number;
  status: "paid" | "unpaid";
  payer_name: string;
  has_bank: boolean;
}

export interface SplitBody {
  bill_total: number;
  bill_shipping: number;
  bill_discount: number;
  bill_tip: number;
  split_mode: SplitMode;
  paid_by: string;
  shares?: { person_key: string; amount: number }[];
}

/** A refusal with the contract's own code, so a page can tell "somebody was marked paid meanwhile" from any other 409. */
export class ApiError extends HttpError {
  constructor(message: string, status: number, readonly code: string) {
    super(message, status);
  }
}

async function send(method: string, path: string, body?: unknown, token?: string): Promise<unknown> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers["X-Guest-Token"] = token;
  let res: Response;
  try {
    res = await fetch(`${apiBase}/v1${path}`, { method, credentials: "include", headers, body: body === undefined ? undefined : JSON.stringify(body) });
  } catch {
    throw new Error(UNREACHABLE);
  }
  let data: unknown;
  try {
    data = await res.json();
  } catch {
    throw new Error(UNREACHABLE);
  }
  if (!res.ok) {
    const e = (data as { error?: { message?: string; details?: { code?: string }[] } } | null)?.error;
    throw new ApiError(e?.message || UNREACHABLE, res.status, e?.details?.[0]?.code ?? "");
  }
  return data;
}

/** The request body for what the organizer has typed. Shares are sent in custom mode only: elsewhere the server's are the shares. */
export function bodyOf(bill: Bill, mode: SplitMode, payer: string, shares?: Record<string, number>): SplitBody {
  const body: SplitBody = { bill_total: bill.total, bill_shipping: bill.shipping, bill_discount: bill.discount, bill_tip: bill.tip, split_mode: mode, paid_by: payer };
  if (mode === "custom") body.shares = Object.entries(shares ?? {}).map(([person_key, amount]) => ({ person_key, amount }));
  return body;
}

export const getBill = (meetupId: string) => send("GET", `/meetups/${encodeURIComponent(meetupId)}/bill`) as Promise<BillData>;

export const previewSplit = (meetupId: string, body: SplitBody) =>
  send("POST", `/meetups/${encodeURIComponent(meetupId)}/split-previews`, body) as Promise<Preview>;

export const saveSplit = (meetupId: string, body: SplitBody, confirm: boolean) =>
  send("PUT", `/meetups/${encodeURIComponent(meetupId)}/bill`, { ...body, confirm_paid_changes: confirm }) as Promise<BillData>;

export const markPayment = (paymentId: string, status: "paid" | "unpaid") =>
  send("PATCH", `/payments/${encodeURIComponent(paymentId)}`, { status });

export const getQr = (paymentId: string, token?: string) =>
  send("GET", `/payments/${encodeURIComponent(paymentId)}/qr`, undefined, token) as Promise<QrData>;

/** The personal token of a guest on an invite page: the link's ?me=, else the one this browser remembers. */
export function guestToken(code: string): string {
  const asked = new URLSearchParams(window.location.search).get("me");
  if (asked) return asked;
  try {
    return localStorage.getItem(`chot:guest:${code}`) ?? "";
  } catch {
    return "";
  }
}

export type BillStatus = "loading" | "ready" | "missing" | "error";

/** The bill of one meetup, and `refresh()` to read it again after a mark; `set` takes the answer of a save. */
export function useBill(meetupId: string) {
  const [state, setState] = useState<{ bill?: BillData; status: BillStatus }>({ status: "loading" });
  const refresh = useCallback(async () => {
    try {
      setState({ bill: await getBill(meetupId), status: "ready" });
    } catch (e) {
      setState((s) => ({ ...s, status: e instanceof HttpError && e.status === 404 ? "missing" : "error" }));
    }
  }, [meetupId]);
  useEffect(() => {
    void refresh();
  }, [refresh]);
  const set = useCallback((bill: BillData) => setState({ bill, status: "ready" }), []);
  return { bill: state.bill, status: state.status, refresh, set };
}

/**
 * The transfer QR of one saved share. `nonce` reads it again (after a save, or
 * once the payer has typed their bank details). Nothing is asked without an id.
 */
export function useQr(paymentId: string | undefined, token?: string, nonce = 0) {
  const [state, setState] = useState<{ id?: string; qr?: QrData; failed?: boolean }>({});
  useEffect(() => {
    if (!paymentId) return undefined;
    let live = true;
    getQr(paymentId, token)
      .then((qr) => { if (live) setState({ id: paymentId, qr }); })
      .catch(() => { if (live) setState({ id: paymentId, failed: true }); });
    return () => { live = false; };
  }, [paymentId, token, nonce]);
  const mine = state.id === paymentId ? state : {};
  return { qr: mine.qr, failed: Boolean(mine.failed), loading: Boolean(paymentId) && !mine.qr && !mine.failed };
}

/** The guest's own share, from the invite page's one read. Null while it loads and when there is none. */
export function useMyPayment(code: string, token?: string): MyPayment | null {
  const [mine, setMine] = useState<MyPayment | null>(null);
  useEffect(() => {
    let live = true;
    send("GET", `/invites/${encodeURIComponent(code)}`, undefined, token)
      .then((data) => { if (live) setMine((data as { me?: { payment?: MyPayment | null } }).me?.payment ?? null); })
      .catch(() => { if (live) setMine(null); });
    return () => { live = false; };
  }, [code, token]);
  return mine;
}
