/**
 * The data module's transport: the one function every request goes through,
 * the query the API is asked, and the walk's slow-data hold. The module itself
 * (src/data/index.ts) is the only importer.
 */
import { track } from "./first-data";
import { longData, stretched } from "./long-data";
import type { Filter, Query, Row } from "../data";

/**
 * THE WALK'S SLOW-DATA PASS (apprun/uiwalk_checks_shift.go). On the published
 * site the records come from the API a second after the page is drawn. With
 * `agentteam:slow-data` in localStorage every read is held for SLOW_DATA_MS, so
 * the walk can measure how far the page moves when they land.
 */
export const SLOW_DATA_MS = 1200;

function slowData(): boolean {
  try {
    return typeof localStorage !== "undefined" && localStorage.getItem("agentteam:slow-data") === "1";
  } catch {
    return false;
  }
}

let gate: Promise<void> | undefined;

function slowGate(): Promise<void> | undefined {
  if (!slowData()) return undefined;
  gate ??= new Promise<void>((resolve) => window.setTimeout(resolve, SLOW_DATA_MS));
  return gate;
}

export const MAX_LIMIT = 100;
export const UNREACHABLE = "The server could not be reached.";
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

/** A non-2xx answer: the server's own words, and the status for a caller that cares. */
export class HttpError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

/** The one function every request goes through, and the only place the base is read. */
export async function call(method: string, path: string, body?: unknown, form?: FormData): Promise<unknown> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  let res: Response;
  try {
    res = await fetch(`${apiBase}/v1${path}`, {
      method,
      credentials: "include",
      headers,
      body: form ?? (body === undefined ? undefined : JSON.stringify(body)),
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
    const message = (data as { error?: { message?: unknown } } | null)?.error?.message;
    throw new HttpError(typeof message === "string" && message ? message : UNREACHABLE, res.status);
  }
  return data;
}

/** The API sends null for "no value"; a page was drawn against records that omit the key. */
function clean(row: Row): Row {
  const out: Row = { id: row.id };
  for (const [k, v] of Object.entries(row)) if (v !== null) out[k] = v;
  return out;
}

export function rowsOf(name: string, raw: unknown): Row[] {
  const rows = (Array.isArray(raw) ? raw : []).map((r) => clean(r as Row));
  return longData() ? (stretched({ [name]: rows })[name] ?? rows) : rows;
}

/** What the site reads is held for the first paint (src/lib/first-data.ts). */
export async function read(path: string): Promise<unknown> {
  return track((async () => {
    const wait = slowGate();
    const data = await call("GET", path);
    if (wait) await wait;
    return data;
  })());
}

function set(edge: string | number | undefined): edge is string | number {
  return edge !== undefined && edge !== "";
}

// The collections whose reads are scoped to the signed-in person unless the management area asks for all.
const SCOPED = new Set(["meetups", "responses", "orders", "payments"]);

export function pageLimit(pageSize: number | undefined): number {
  return Math.min(MAX_LIMIT, Math.max(1, Math.floor(pageSize ?? 12)));
}

function whereParams(p: URLSearchParams, where: Record<string, Filter | undefined>) {
  for (const [k, v] of Object.entries(where)) {
    if (v === undefined || v === null || v === "") continue;
    if (Array.isArray(v)) {
      for (const one of v as (string | number)[]) if (set(one)) p.append(k, String(one));
    } else if (typeof v === "object") {
      const range = v as { from?: string | number; to?: string | number };
      if (set(range.from)) p.set(`${k}_from`, String(range.from));
      if (set(range.to)) p.set(`${k}_to`, String(range.to));
    } else {
      p.append(k, String(v));
    }
  }
}

/** A Query as the API's parameters; every condition is answered by the database. */
function listPath(name: string, query: Query, limit: number, page: number): string {
  const p = new URLSearchParams();
  p.set("page", String(page));
  p.set("limit", String(limit));
  if (query.sort) p.set("sort", query.sort);
  if (query.q?.trim()) p.set("q", query.q.trim());
  if (query.search && query.search.length > 0) p.set("search", query.search.join(","));
  whereParams(p, query.where ?? {});
  if (SCOPED.has(name) && window.location.pathname.startsWith("/admin")) p.set("scope", "all");
  return `/${name}?${p.toString()}`;
}

export interface Answer {
  items: Row[];
  total: number;
}

export async function readPage(name: string, query: Query, limit: number, page: number): Promise<Answer> {
  const raw = (await read(listPath(name, query, limit, page))) as { items?: unknown; total?: unknown };
  return { items: rowsOf(name, raw.items), total: typeof raw.total === "number" ? raw.total : 0 };
}
