import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import Join from "../pages/Join";

const TOKEN = "T".repeat(32);

const meetup = {
  id: "m-15", name: "Pre-Tết tea", description: "A relaxed afternoon.", status: "surveying", organizer_name: "Linh Nguyen",
  slots: ["2027-01-09T15:00", "2027-01-09T19:00"], chosen_slot: null, orders_locked: false,
};

interface Sent {
  method: string;
  path: string;
  headers: Record<string, string>;
  body?: Record<string, unknown>;
}

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

/** The API as the invite page meets it: one read for the invite, one create, and empty collections for the rest. */
function inviteApi(stored?: Record<string, unknown>) {
  const sent: Sent[] = [];
  let response = stored ?? null;
  vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), "http://localhost");
    const method = init?.method ?? "GET";
    const headers = (init?.headers ?? {}) as Record<string, string>;
    const body = typeof init?.body === "string" ? (JSON.parse(init.body) as Record<string, unknown>) : undefined;
    sent.push({ method, path: url.pathname, headers, body });
    if (url.pathname === "/api/v1/invites/tet-tea") {
      const mine = headers["X-Guest-Token"] === TOKEN ? response : null;
      return json(200, { meetup, venue: null, menu: [], me: { response: mine, orders: [], order_total: 0, payment: null } });
    }
    if (url.pathname.startsWith("/api/v1/invites/")) return json(404, { error: { code: "NOT_FOUND", message: "Not found." } });
    if (method === "POST" && url.pathname === "/api/v1/responses") {
      response = { id: "r-new", meetup: "m-15", member: null, free_slots: [], reminder_channel: null, ...body, invite_code: undefined };
      return json(201, { ...response, personal_token: TOKEN });
    }
    if (method === "GET" && /^\/api\/v1\/[a-z_]+$/.test(url.pathname)) return json(200, { items: [], total: 0, page: 1, limit: 12 });
    return json(401, { error: { code: "UNAUTHENTICATED", message: "Sign in to do this." } });
  });
  return sent;
}

function open(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes><Route path="/join/:code" element={<Join />} /></Routes>
    </MemoryRouter>,
  );
}

// jsdom has no IntersectionObserver; the page's reveal hooks only need it to exist.
beforeEach(() => {
  vi.stubGlobal("IntersectionObserver", class {
    observe() {}
    unobserve() {}
    disconnect() {}
    takeRecords() { return []; }
  });
});

afterEach(() => {
  cleanup();
  if (typeof localStorage !== "undefined") localStorage.clear();
  vi.unstubAllGlobals();
});

describe("invite page /join/:code", () => {
  it("shows the saved note and the personal link, and keeps what the guest typed", async () => {
    const sent = inviteApi();
    const { container } = open("/join/tet-tea");
    const name = await waitFor(() => {
      const field = container.querySelector<HTMLInputElement>("#guest-name");
      expect(field).not.toBeNull();
      return field!;
    });
    fireEvent.change(name, { target: { value: "Tuan" } });
    fireEvent.click(container.querySelector("[data-testid='rsvp-going']")!);
    fireEvent.click(container.querySelector("[data-testid='submit-answers']")!);

    const saved = await screen.findByTestId("answers-saved");
    expect(saved.textContent).toContain("Your answers are saved");
    expect(saved.textContent).toContain(`/join/tet-tea?me=${TOKEN}`);
    expect(container.querySelector<HTMLInputElement>("#guest-name")!.value).toBe("Tuan");
    // Only the contract's fields go out: no member, no id.
    const post = sent.find((s) => s.method === "POST" && s.path === "/api/v1/responses");
    expect(Object.keys(post!.body!).sort()).toEqual(["allergies", "area", "budget", "favourites", "free_slots", "invite_code", "name", "rsvp"]);
  });

  it("fills the form from the personal link, so a guest edits only their own answers", async () => {
    const sent = inviteApi({ id: "r-1", meetup: "m-15", member: null, name: "Mai", rsvp: "not_going", free_slots: [], area: "District 3", budget: 50000, favourites: "", allergies: "" });
    const { container } = open(`/join/tet-tea?me=${TOKEN}`);
    await waitFor(() => expect(container.querySelector<HTMLInputElement>("#guest-name")!.value).toBe("Mai"));
    expect(container.querySelector("[data-testid='rsvp-not-going']")!.getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByTestId("submit-answers").textContent).toContain("Update my answers");
    expect(sent.find((s) => s.path === "/api/v1/invites/tet-tea")!.headers["X-Guest-Token"]).toBe(TOKEN);
  });

  it("shows the not-valid card for a code the server does not know", async () => {
    inviteApi();
    const { container } = open("/join/nope");
    expect(await screen.findByText("This invite link is not valid")).toBeTruthy();
    expect(container.querySelector("form")).toBeNull();
  });
});
