/**
 * What every list and every record that has been read says, merged by id: the
 * management area reads it synchronously (fieldsOf, nameIn). The hooks never
 * render from it. Also the hooks mounted on a collection, so a write can make
 * them fetch again.
 */
import schemaFile from "../data/schema.json";
import type { Collection, Row } from "../data";
import { MAX_LIMIT, readPage } from "./site-data";

const collectionsOf = (schemaFile as { collections: Record<string, Collection> }).collections;

let store: Record<string, Row[]> = {};

export function remember(name: string, rows: Row[]) {
  const have = new Map((store[name] ?? []).map((r) => [r.id, r]));
  for (const r of rows) have.set(r.id, r);
  store = { ...store, [name]: [...have.values()] };
}

export function forget(name: string, id: string) {
  store = { ...store, [name]: (store[name] ?? []).filter((r) => r.id !== id) };
}

/** The Studio's unsaved edits, held for its frame. */
export function setCollection(name: string, rows: Row[]) {
  store = { ...store, [name]: rows };
}

export function collections(): Record<string, Row[]> {
  return store;
}

const watchers = new Map<string, Set<() => void>>();

export function watch(name: string, again: () => void): () => void {
  const set = watchers.get(name) ?? new Set<() => void>();
  set.add(again);
  watchers.set(name, set);
  return () => {
    set.delete(again);
  };
}

export function changed(name: string) {
  for (const again of [...(watchers.get(name) ?? [])]) again();
}

const warmed = new Set<string>();

/** The collections a list refers to are fetched once, so a table shows a member's name and not their id. */
export async function warmRefs(name: string): Promise<void> {
  for (const f of collectionsOf[name]?.fields ?? []) {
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
