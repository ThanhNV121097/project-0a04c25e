/**
 * The admin's Data panel: what the site holds, fill it with the made-up set,
 * clear everything but master data (GET /v1/admin/demo, POST …/load, POST …/clear;
 * 403 for anyone but an admin).
 */

const apiBase = import.meta.env.VITE_API_URL ?? "/api";

export interface DataCount {
  total: number;
  demo: number;
}

export interface DataStatus {
  collections: Record<string, DataCount>;
  /** What Clear keeps. */
  master: string[];
}

export interface DataReport {
  added?: Record<string, number>;
  removed?: Record<string, number>;
}

/** The word typed before everything is cleared; the server checks it too. */
export const CONFIRM_WORD = "CLEAR";

async function call<T>(method: "GET" | "POST", path: string, body?: unknown): Promise<T> {
  const res = await fetch(`${apiBase}/v1/admin/demo${path}`, {
    method,
    credentials: "include",
    headers: { Accept: "application/json", ...(body === undefined ? {} : { "Content-Type": "application/json" }) },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    let message = `${method} ${path} answered ${res.status}`;
    try {
      const err = (await res.json()) as { message?: string };
      if (err.message) message = err.message;
    } catch { /* the status says enough */ }
    throw new Error(message);
  }
  return (await res.json()) as T;
}

export const adminData = {
  status: () => call<DataStatus>("GET", ""),
  load: () => call<DataReport>("POST", "/load"),
  clear: () => call<DataReport>("POST", "/clear", { confirm: CONFIRM_WORD }),
};

/** The records the made-up set owns, summed over the collections that hold people's work. */
export function demoTotal(s: DataStatus | null): number {
  return s ? Object.values(s.collections).reduce((n, c) => n + c.demo, 0) : 0;
}

/** The records Clear would remove: every meetup with what hangs off it, and the made-up members. */
export function clearTotal(s: DataStatus | null): number {
  if (!s) return 0;
  const c = s.collections;
  return ["meetups", "responses", "orders", "payments"].reduce((n, k) => n + (c[k]?.total ?? 0), 0) + (c.members?.demo ?? 0);
}
