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
 *
 * The request code is src/lib/site-data.ts, the rows read so far are
 * src/lib/site-store.ts and the hooks are src/lib/site-hooks.ts.
 */
import schemaFile from "./schema.json";
import { UNREACHABLE, call, rowsOf } from "../lib/site-data";
import { changed, forget, remember } from "../lib/site-store";

export { LONG_WORD, stretched } from "../lib/long-data";
export { SLOW_DATA_MS } from "../lib/site-data";
export { collections, setCollection } from "../lib/site-store";
export { useCollection, useRecord } from "../lib/site-hooks";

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
  forget(name, id);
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
