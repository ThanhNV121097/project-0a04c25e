/**
 * The site's records — meetups, members, venues, menu items, answers, orders,
 * payments, banks — kept in the database and read through the API. Every page
 * reads them ONLY through the hooks below and every save goes through the three
 * writes below, so the site, the management area and the database show one
 * record the moment it is saved.
 *
 * The base is import.meta.env.VITE_API_URL ?? "/api", and every request is
 * <base>/v1/...:
 *   GET    /v1/<name>?page=&limit=&sort=&q=&search=&<field>=<value>  → { items, total, page, limit }
 *   GET    /v1/<name>/<id>                                           → the record
 *   POST   /v1/<name>, PUT /v1/<name>/<id>, DELETE /v1/<name>/<id>   → a write (the owner's session)
 *   POST   /v1/uploads                                               → { url }
 * The browser never filters, searches or sorts the rows it holds: a page holds
 * twelve records, and a match on another page would be missed.
 */
import { useCallback, useEffect, useRef, useState } from "react";
import schemaFile from "./schema.json";
import { track } from "../lib/first-data";

/** Where a record came from: the owner's own data, a page on the web, or an assumption. */
export type Source = "owner" | "assumed" | `web:${string}`;

export interface Row {
  id: string;
  _source?: Source;
  [field: string]: unknown;
}

export interface Field {
  key: string;
  label?: string;
  /** text | longtext | number | price | image | url | bool | ref:<collection> | list */
  type: string;
  currency?: string;
  /**
   * A closed set of values — a status, a size, a kind: ["draft", "live"], or
   * [["draft", "Draft"], ["live", "On sale"]] where the label differs. The
   * management area draws it as a list to choose from and a badge in a table,
   * instead of a box to type "live" into.
   */
  options?: readonly (string | readonly [string, string])[];
  /** A value only the design reads — a swatch token, a layout hint. Never
   *  shown on a management form: it is not the owner's content. */
  hidden?: boolean;
  /** Which tab of the record's page the field sits on. */
  section?: string;
  /** Saving is refused while this is empty. */
  required?: boolean;
  /** The most characters a text value may hold. The form stops typing there
   *  and the backend refuses longer; without it the type's own cap applies
   *  (src/lib/forms.ts MAX_LENGTH). */
  max?: number;
  /** One line under the control, for what a label cannot say. */
  hint?: string;
  /** Shown on the management form and never typed into: what the site works
   *  out (an order's total), what happened (when it was placed). A total the
   *  owner can retype is a total that no longer adds up. */
  readonly?: boolean;
}

export interface Collection {
  label?: string;
  fields: Field[];
}

export const schema = schemaFile as { collections: Record<string, Collection> };

/** The long-data pass's filler (stretched, below). */
export const LONG_WORD = "Supercalifragilisticexpialidocious";
const LONG_TAIL = ` ${LONG_WORD} with a far longer name than this place was drawn for, and more words after it`;

/**
 * THE WALK'S LONG-DATA PASS (apprun/uiwalk_checks_long.go). With
 * `agentteam:long-data` in localStorage every text a record shows is made as
 * long as its field allows, with one word too long for any line, so the walk
 * can see what a long name does to a card, a table and a page.
 */
function longData(): boolean {
  try {
    return typeof localStorage !== "undefined" && localStorage.getItem("agentteam:long-data") === "1";
  } catch {
    return false;
  }
}

export function stretched(all: Record<string, Row[]>): Record<string, Row[]> {
  const out: Record<string, Row[]> = {};
  for (const [name, rows] of Object.entries(all)) {
    const fields = (schema.collections[name]?.fields ?? []).filter((f) =>
      (f.type === "text" || f.type === "longtext") && !f.hidden && !f.options && !f.key.startsWith("_") &&
      !f.key.endsWith("_at") && f.key !== "id");
    out[name] = rows.map((row) => {
      const next: Row = { ...row };
      for (const f of fields) {
        const v = row[f.key];
        if (typeof v !== "string" || !v.trim() || /^(\/|https?:|#|var\()/.test(v)) continue;
        const limit = Math.min(f.max ?? (f.type === "longtext" ? 600 : 200), f.type === "longtext" ? 600 : 200);
        let long = v + LONG_TAIL;
        while (long.length < limit) long += LONG_TAIL;
        next[f.key] = long.slice(0, limit);
      }
      return next;
    });
  }
  return out;
}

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

const MAX_LIMIT = 100;
const UNREACHABLE = "The server could not be reached.";
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

/** A non-2xx answer: the server's own words, and the status for a caller that cares. */
class HttpError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

/** The one function every request goes through, and the only place the base is read. */
async function call(method: string, path: string, body?: unknown, form?: FormData): Promise<unknown> {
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

// What every list and every record that has been read says, merged by id: the
// management area reads it synchronously (fieldsOf, nameIn). The hooks never render from it.
let store: Record<string, Row[]> = {};

function remember(name: string, rows: Row[]) {
  const have = new Map((store[name] ?? []).map((r) => [r.id, r]));
  for (const r of rows) have.set(r.id, r);
  store = { ...store, [name]: [...have.values()] };
}

/** The Studio's unsaved edits, held for its frame. */
export function setCollection(name: string, rows: Row[]) {
  store = { ...store, [name]: rows };
}

export function collections(): Record<string, Row[]> {
  return store;
}

// Hooks mounted on a collection, so a write can make them fetch again.
const watchers = new Map<string, Set<() => void>>();

function watch(name: string, again: () => void): () => void {
  const set = watchers.get(name) ?? new Set<() => void>();
  set.add(again);
  watchers.set(name, set);
  return () => {
    set.delete(again);
  };
}

function changed(name: string) {
  for (const again of [...(watchers.get(name) ?? [])]) again();
}

/** What the site reads is held for the first paint (src/lib/first-data.ts). */
async function read(path: string): Promise<unknown> {
  return track((async () => {
    const wait = slowGate();
    const data = await call("GET", path);
    if (wait) await wait;
    return data;
  })());
}

function rowsOf(name: string, raw: unknown): Row[] {
  const rows = (Array.isArray(raw) ? raw : []).map((r) => clean(r as Row));
  return longData() ? (stretched({ [name]: rows })[name] ?? rows) : rows;
}

let made = 0;

/** A new record's id for a client that needs a key before a save: a counter as well as the time. The server makes the real one. */
export function newId(collection: string): string {
  made += 1;
  return `${collection}-${Date.now().toString(36)}-${made}`;
}

/** Adds (no id) or changes (an id) a record. The stored record comes back; a refusal throws the server's own words. */
export async function saveRecord(name: string, row: Row): Promise<Row> {
  const saved = row.id
    ? await call("PUT", `/${name}/${encodeURIComponent(row.id)}`, row)
    : await call("POST", `/${name}`, row);
  const stored = rowsOf(name, [saved])[0]!;
  remember(name, [stored]);
  changed(name);
  return stored;
}

export async function deleteRecord(name: string, id: string): Promise<void> {
  await call("DELETE", `/${name}/${encodeURIComponent(id)}`);
  store = { ...store, [name]: (store[name] ?? []).filter((r) => r.id !== id) };
  changed(name);
}

/** Keeps a picture and answers the URL a record stores for it. */
export async function uploadPicture(file: File): Promise<string> {
  const form = new FormData();
  form.append("file", file);
  const answer = (await call("POST", "/uploads", undefined, form)) as { url?: unknown };
  if (typeof answer?.url !== "string") throw new Error(UNREACHABLE);
  return answer.url;
}

/**
 * One condition on a field. A plain value is an exact match; a list is "any
 * of" (a status filter with three boxes ticked); a range is from/to
 * inclusive, for dates and prices.
 *
 * An empty value — "", an empty list, a range with neither end — filters
 * nothing. A filter the person has not set yet must not empty the table.
 */
export type Filter =
  | string
  | number
  | boolean
  | readonly (string | number)[]
  | { from?: string | number; to?: string | number };

export interface Query {
  /** Records whose field matches, e.g. { category: "iphone", status: ["pending", "rejected"] }. */
  where?: Record<string, Filter | undefined>;
  /** Free text, matched against `search` fields — accents and case ignored. */
  q?: string;
  /** Which fields `q` searches. Every text field when not given. */
  search?: readonly string[];
  /** "price" ascending, "-created_at" descending. */
  sort?: string;
  /**
   * The page to return, 1-based. Given, `items` is THAT page alone — the
   * shape a table needs. Left out, `items` grows with loadMore(), which is
   * what a catalogue's "Show more" needs.
   */
  page?: number;
  /** How many a page holds. */
  pageSize?: number;
}

function set(edge: string | number | undefined): edge is string | number {
  return edge !== undefined && edge !== "";
}

// The collections whose reads are scoped to the signed-in person unless the management area asks for all.
const SCOPED = new Set(["meetups", "responses", "orders", "payments"]);

function pageLimit(pageSize: number | undefined): number {
  return Math.min(MAX_LIMIT, Math.max(1, Math.floor(pageSize ?? 12)));
}

/** A Query as the API's parameters; every condition is answered by the database. */
function listPath(name: string, query: Query, limit: number, page: number): string {
  const p = new URLSearchParams();
  p.set("page", String(page));
  p.set("limit", String(limit));
  if (query.sort) p.set("sort", query.sort);
  if (query.q?.trim()) p.set("q", query.q.trim());
  if (query.search && query.search.length > 0) p.set("search", query.search.join(","));
  for (const [k, v] of Object.entries(query.where ?? {})) {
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
  if (SCOPED.has(name) && window.location.pathname.startsWith("/admin")) p.set("scope", "all");
  return `/${name}?${p.toString()}`;
}

interface Answer {
  items: Row[];
  total: number;
}

async function readPage(name: string, query: Query, limit: number, page: number): Promise<Answer> {
  const raw = (await read(listPath(name, query, limit, page))) as { items?: unknown; total?: unknown };
  return { items: rowsOf(name, raw.items), total: typeof raw.total === "number" ? raw.total : 0 };
}

const warmed = new Set<string>();

/** The collections a list refers to are fetched once, so a table shows a member's name and not their id. */
async function warmRefs(name: string): Promise<void> {
  for (const f of schema.collections[name]?.fields ?? []) {
    const other = f.type.startsWith("ref:") ? f.type.slice(4) : "";
    if (!other || other === name || warmed.has(other) || (store[other]?.length ?? 0) > 0) continue;
    warmed.add(other);
    try {
      remember(other, (await readPage(other, {}, MAX_LIMIT, 1)).items);
    } catch {
      warmed.delete(other);
    }
  }
}

interface ListState<T> {
  items: T[];
  total: number;
  page: number;
  loading: boolean;
  error: Error | null;
}

const asError = (e: unknown): Error => (e instanceof Error ? e : new Error(UNREACHABLE));

/**
 * A page at a time: `items` grows by `pageSize` with each `loadMore()` — wire
 * it to a "Show more" button or an IntersectionObserver for lazy loading.
 *
 * Returns { items, total, pages, page, hasMore, loading, error, loadMore }:
 * - `items` — the page asked for, or the records loaded so far;
 * - `total` — how many records match in all, loaded or not. A count the
 *   visitor reads ("24 products", "1–20 of 137") is `total`, never
 *   `items.length`, which is only the page;
 * - `pages` — how many pages of `pageSize` those matches make;
 * - `page` — the page `items` holds, clamped into range: a filter narrowed
 *   while standing on page 7 shows the last page, not an empty table.
 *
 * Pass `page` for a dashboard list — a table's footer is "1–20 of 137" with
 * numbers to click — and leave it out for a catalogue, where `loadMore()`
 * appends the next page to the ones already shown.
 *
 * A new query keeps the old `items` on screen while it loads, so a table does
 * not flash empty; an answer to a query that has been replaced is dropped.
 */
// T is the record's shape as the page reads it. Any shape with an id will do —
// an interface included: `T extends Row` asked for Row's index signature,
// which no interface has, and a design turn spent 24 builds on the error.
export function useCollection<T extends { id: string } = Row>(name: string, query: Query = {}) {
  const limit = pageLimit(query.pageSize);
  const append = query.page === undefined;
  const key = JSON.stringify([name, query.where ?? {}, query.q ?? "", query.search ?? null, query.sort ?? "", query.page ?? null, limit]);
  const latest = useRef({ name, query, limit, append });
  latest.current = { name, query, limit, append };
  const seq = useRef(0);
  const loaded = useRef(1);
  const shown = useRef(name);
  const [state, setState] = useState<ListState<T>>({ items: [], total: 0, page: 1, loading: true, error: null });

  const fetchNow = useCallback(async (kind: "first" | "more" | "again") => {
    const { name: n, query: q, limit: size, append: grows } = latest.current;
    const mine = ++seq.current;
    if (kind !== "again") setState((s) => ({ ...s, loading: true }));
    try {
      const first = grows ? 1 : Math.max(1, Math.floor(q.page ?? 1));
      let pages = [first];
      if (kind === "more") pages = [loaded.current + 1];
      if (kind === "again" && grows) pages = Array.from({ length: loaded.current }, (_, i) => i + 1);
      const answers = await Promise.all(pages.map((p) => readPage(n, q, size, p)));
      let rows = answers.flatMap((a) => a.items);
      const total = answers[0]?.total ?? 0;
      let page = pages[0] ?? 1;
      if (!grows && rows.length === 0 && total > 0 && page > 1) {
        page = Math.ceil(total / size);
        rows = (await readPage(n, q, size, page)).items;
      }
      await warmRefs(n);
      if (seq.current !== mine) return;
      remember(n, rows);
      if (grows) loaded.current = kind === "more" ? loaded.current + 1 : kind === "first" ? 1 : loaded.current;
      setState((s) => ({
        items: (kind === "more" ? [...s.items, ...rows] : rows) as unknown as T[],
        total,
        page: grows ? 1 : page,
        loading: false,
        error: null,
      }));
    } catch (e) {
      if (seq.current === mine) setState((s) => ({ ...s, loading: false, error: asError(e) }));
    }
  }, []);

  useEffect(() => {
    if (shown.current !== latest.current.name) {
      shown.current = latest.current.name;
      setState({ items: [], total: 0, page: 1, loading: true, error: null });
    }
    loaded.current = 1;
    void fetchNow("first");
    return () => {
      seq.current += 1;
    };
  }, [key, fetchNow]);

  useEffect(() => watch(name, () => void fetchNow("again")), [name, fetchNow]);

  const loadMore = useCallback(() => void fetchNow("more"), [fetchNow]);
  const pages = Math.max(1, Math.ceil(state.total / limit));
  return {
    items: state.items,
    total: state.total,
    pages,
    page: state.page,
    hasMore: append && state.items.length < state.total,
    loading: state.loading,
    error: state.error,
    loadMore,
  };
}

/** One record by id. `item` is undefined while it loads and when there is no such record (which is not an error). */
export function useRecord<T extends { id: string } = Row>(name: string, id: string | undefined) {
  const [state, setState] = useState<{ item: T | undefined; loading: boolean; error: Error | null }>({
    item: undefined, loading: Boolean(id), error: null,
  });
  const seq = useRef(0);

  const fetchNow = useCallback(async (silent: boolean) => {
    const mine = ++seq.current;
    if (!id) {
      setState({ item: undefined, loading: false, error: null });
      return;
    }
    if (!silent) setState({ item: undefined, loading: true, error: null });
    try {
      const raw = await read(`/${name}/${encodeURIComponent(id)}`);
      if (seq.current !== mine) return;
      const row = rowsOf(name, [raw])[0]!;
      remember(name, [row]);
      setState({ item: row as unknown as T, loading: false, error: null });
    } catch (e) {
      if (seq.current !== mine) return;
      if (e instanceof HttpError && e.status === 404) setState({ item: undefined, loading: false, error: null });
      else setState((s) => ({ ...s, loading: false, error: asError(e) }));
    }
  }, [name, id]);

  useEffect(() => {
    void fetchNow(false);
    return () => {
      seq.current += 1;
    };
  }, [fetchNow]);

  useEffect(() => watch(name, () => void fetchNow(true)), [name, fetchNow]);

  return state;
}
