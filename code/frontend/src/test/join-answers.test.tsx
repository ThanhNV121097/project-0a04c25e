import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import Join from "../pages/Join";
import { saveRecord } from "../data";
import { fakeApi } from "./fake-api";

// The records this page reads, as the API answers them.
const records = () => ({
  meetups: [{
    id: "m-15", name: "Pre-Tết tea", description: "A relaxed afternoon.", status: "surveying", organizer: "m-linh",
    venue_options: ["v-sen-tea"], slots: ["2027-01-09T15:00", "2027-01-09T19:00"], date: "2027-01-09", invite_code: "tet-tea",
    invited: 9, guests: 0, orders_locked: false, bill_total: 0, bill_shipping: 0, bill_discount: 0, bill_tip: 0,
    split_mode: "by_order", paid_by: "m-linh",
  }],
  venues: [{ id: "v-sen-tea", name: "Sen Tea House", area: "District 7", kind: "tea", notes: "" }],
  members: [{ id: "m-linh", name: "Linh Nguyen", reminder_channel: "zalo", joined: "2026-01-05" }],
  menu_items: [],
  orders: [],
  responses: [],
});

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

beforeEach(() => {
  fakeApi(records());
});

afterEach(() => {
  cleanup();
  if (typeof localStorage !== "undefined") localStorage.clear();
  vi.unstubAllGlobals();
});

// The form used to be keyed on the saved answer's id: the moment the answer
// saved the form was rebuilt and its "saved" note, with the personal link, went.
describe("invite page /join/:code", () => {
  it("shows the saved note and the personal link, and keeps what the guest typed", async () => {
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
    expect(saved.textContent).toContain("/join/tet-tea?me=");
    expect(container.querySelector<HTMLInputElement>("#guest-name")!.value).toBe("Tuan");
  });

  it("fills the form from the personal link, so a guest edits only their own answers", async () => {
    const mine = await saveRecord("responses", {
      id: "", meetup: "m-15", name: "Mai", rsvp: "not_going", free_slots: [], area: "", budget: 50000, favourites: "", allergies: "", _source: "owner",
    });
    const { container } = open(`/join/tet-tea?me=${mine.id}`);
    await waitFor(() => expect(container.querySelector<HTMLInputElement>("#guest-name")!.value).toBe("Mai"));
    expect(container.querySelector("[data-testid='rsvp-not-going']")!.getAttribute("aria-pressed")).toBe("true");
  });
});
