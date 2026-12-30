import { describe, expect, it, vi } from "vitest";
import { act } from "react";
import { render } from "@testing-library/react";
import { Link, MemoryRouter, Route, Routes } from "react-router-dom";
import ShellLayout from "../components/ShellLayout";

vi.mock("../data", async (original) => ({
  ...(await original<typeof import("../data")>()),
  useCollection: () => ({ items: [], total: 0, pages: 1, page: 1, loading: false, error: false }),
}));
vi.mock("../lib/session", async (original) => ({
  ...(await original<typeof import("../lib/session")>()),
  useSessionStatus: () => "in",
  signOut: () => undefined,
}));
vi.mock("../lib/app", async (original) => ({
  ...(await original<typeof import("../lib/app")>()),
  useViewer: () => ({ email: "a@example.com", name: "An", role: "organizer", memberId: "m1" }),
}));

function app() {
  return (
    <MemoryRouter initialEntries={["/meetups"]}>
      <Routes>
        <Route element={<ShellLayout />}>
          <Route path="/meetups" element={<><p>meetups page</p><Link to="/habits">go to habits</Link></>} />
          <Route path="/drinks" element={<p>drinks page</p>} />
          <Route path="/habits" element={<p>habits page</p>} />
        </Route>
      </Routes>
    </MemoryRouter>
  );
}

describe("the shared layout route", () => {
  it("keeps the very same sidebar node while the content changes", () => {
    const { container, getByText, queryByText } = render(app());
    const aside = container.querySelector("aside");
    const meetupsLink = aside?.querySelector('a[href="/meetups"]');
    expect(aside).not.toBeNull();
    expect(meetupsLink?.getAttribute("aria-current")).toBe("page");

    act(() => { getByText("go to habits").click(); });
    expect(getByText("habits page")).toBeTruthy();
    expect(queryByText("meetups page")).toBeNull();
    expect(container.querySelector("aside")).toBe(aside);
    expect(aside?.querySelector('a[href="/meetups"]')).toBe(meetupsLink);
    expect(aside?.querySelector('a[href="/habits"]')?.getAttribute("aria-current")).toBe("page");
    expect(meetupsLink?.getAttribute("aria-current")).toBeNull();

    act(() => { aside?.querySelector<HTMLAnchorElement>('a[href="/drinks"]')?.click(); });
    expect(getByText("drinks page")).toBeTruthy();
    expect(container.querySelector("aside")).toBe(aside);
    expect(aside?.querySelector('a[href="/drinks"]')?.getAttribute("aria-current")).toBe("page");
  });
});
