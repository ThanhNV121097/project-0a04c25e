import { vi } from "vitest";
import type { Row } from "../data";

/** One request the page sent. */
export interface Call {
  method: string;
  url: string;
  init?: RequestInit;
}

interface Options {
  /** Answers a request with a failure instead of the data. */
  fail?: (method: string, url: URL) => { status: number; message: string } | undefined;
}

const PARAMS = new Set(["page", "limit", "sort", "q", "search", "scope"]);

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

const notFound = () => json(404, { error: { code: "NOT_FOUND", message: "Not found." } });

function list(rows: Row[], q: URLSearchParams): Response {
  const limit = Number(q.get("limit") ?? 12);
  const page = Number(q.get("page") ?? 1);
  const hits = rows.filter((r) => [...new Set(q.keys())].every((k) => PARAMS.has(k) || q.getAll(k).includes(String(r[k]))));
  return json(200, { items: hits.slice((page - 1) * limit, page * limit), total: hits.length, page, limit });
}

function change(rows: Row[], method: string, id: string, body: Row, made: number): Response {
  if (method === "POST") {
    const row = { ...body, id: `new-${made}`, updated_at: "2026-12-28T10:00:00+07:00" } as Row;
    rows.push(row);
    return json(201, row);
  }
  const at = rows.findIndex((r) => r.id === id);
  if (at < 0) return notFound();
  rows[at] = { ...rows[at], ...body, updated_at: "2026-12-28T11:00:00+07:00" };
  return json(200, rows[at]);
}

/**
 * A stand-in for the API's contract (docs/architecture/services.md): paged lists
 * filtered by exact field values, one record, and the three writes. It does no
 * searching or sorting of its own: a test reads `calls` to see what was asked.
 */
export function fakeApi(data: Record<string, Row[]>, options: Options = {}) {
  const calls: Call[] = [];
  let made = 0;
  const handler = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const url = new URL(String(input), "http://localhost");
    const method = init?.method ?? "GET";
    calls.push({ method, url: url.pathname + url.search, init });
    const failed = options.fail?.(method, url);
    if (failed) return json(failed.status, { error: { code: "VALIDATION_FAILED", message: failed.message } });
    const m = /^\/api\/v1\/([a-z_]+)(?:\/(.+))?$/.exec(url.pathname);
    if (!m) return notFound();
    const [, name, raw] = m;
    const id = decodeURIComponent(raw ?? "");
    const rows = (data[name] ??= []);
    if (method === "GET" && !raw) return list(rows, url.searchParams);
    if (method === "GET") {
      const row = rows.find((r) => r.id === id);
      return row ? json(200, row) : notFound();
    }
    if (method === "DELETE") {
      data[name] = rows.filter((r) => r.id !== id);
      return new Response(null, { status: 204 });
    }
    if ((method === "POST" || method === "PUT") && typeof init?.body === "string") {
      if (method === "POST") made += 1;
      return change(rows, method, id, JSON.parse(init.body) as Row, made);
    }
    return json(400, { error: { code: "MALFORMED_REQUEST", message: "Bad request." } });
  };
  vi.stubGlobal("fetch", handler);
  return { calls, data };
}

/** The query string of a call, to read what a page asked for. */
export function paramsOf(call: Call): URLSearchParams {
  return new URL(call.url, "http://localhost").searchParams;
}
