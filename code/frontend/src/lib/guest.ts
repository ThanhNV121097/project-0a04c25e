import { useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useCollection } from "../data";
import type { Response } from "./meetup";

const key = (code: string) => `chot:guest:${code}`;

function read(code: string): string {
  try {
    return localStorage.getItem(key(code)) ?? "";
  } catch {
    return "";
  }
}

function write(code: string, id: string) {
  try {
    localStorage.setItem(key(code), id);
  } catch {
    // Storage refused: the personal link on screen still works.
  }
}

/**
 * Who a guest is on an invite page, without an account: the answer they gave
 * is found by the id in their personal link (?me=…) or the one this browser
 * remembers. Only that answer can be edited from this page.
 */
export function useGuest(meetupId: string, code: string) {
  const [params] = useSearchParams();
  const { items } = useCollection<Response>("responses", { where: { meetup: meetupId }, pageSize: 100 });
  const [remembered, setRemembered] = useState(() => read(code));
  const id = params.get("me") ?? remembered;
  const response = items.find((r) => r.id === id);
  const remember = (rid: string) => {
    write(code, rid);
    setRemembered(rid);
  };
  return { response, remember };
}
