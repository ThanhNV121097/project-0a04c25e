import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import Join from "../pages/Join";
import { collections, saveRecord } from "../data";

function open(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes><Route path="/join/:code" element={<Join />} /></Routes>
    </MemoryRouter>,
  );
}

// jsdom has no IntersectionObserver; the page's reveal hooks only need it to exist.
beforeAll(() => {
  vi.stubGlobal("IntersectionObserver", class {
    observe() {}
    unobserve() {}
    disconnect() {}
    takeRecords() { return []; }
  });
});

afterEach(() => {
  cleanup();
  localStorage.clear();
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
    const meetup = collections().meetups.find((m) => m.invite_code === "tet-tea")!;
    const mine = await saveRecord("responses", {
      id: "", meetup: meetup.id, name: "Mai", rsvp: "not_going", free_slots: [], area: "", budget: 50000, favourites: "", allergies: "", _source: "owner",
    });
    const { container } = open(`/join/tet-tea?me=${mine.id}`);
    await waitFor(() => expect(container.querySelector<HTMLInputElement>("#guest-name")!.value).toBe("Mai"));
    expect(container.querySelector("[data-testid='rsvp-not-going']")!.getAttribute("aria-pressed")).toBe("true");
  });
});
