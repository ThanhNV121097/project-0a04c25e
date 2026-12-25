import { useContent } from "../editable";

/**
 * The words of one part of content.json as a function: `const w = useWords("pages.home")`
 * then `w("fig.upcoming")`. One subscription for the whole page, so the Studio
 * still redraws it when the owner retypes a word, and a page can ask for any
 * number of strings in a loop.
 */
export function useWords(prefix: string): (key: string) => string {
  const root = useContent<unknown>(prefix);
  return (key: string) => {
    const found = key.split(".").reduce<unknown>((o, part) => (o as Record<string, unknown> | undefined)?.[part], root);
    return typeof found === "string" ? found : "";
  };
}

/** A list of words at a key: `useWordList("pages.home.rules.items")`. */
export function useWordList(key: string): string[] {
  const v = useContent<unknown>(key);
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];
}
