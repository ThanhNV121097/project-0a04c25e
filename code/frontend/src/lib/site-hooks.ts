import { useCallback, useEffect, useRef, useState } from "react";
import type { Query, Row } from "../data";
import { HttpError, UNREACHABLE, pageLimit, read, readPage, rowsOf } from "./site-data";
import { remember, warmRefs, watch } from "./site-store";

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

  useEffect(() => {
    return watch(name, () => void fetchNow("again"));
  }, [name, fetchNow]);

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

  useEffect(() => {
    return watch(name, () => void fetchNow(true));
  }, [name, fetchNow]);

  return state;
}
