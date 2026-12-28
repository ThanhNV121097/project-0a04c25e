import { afterEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { deleteRecord, saveRecord, uploadPicture, useCollection, useRecord, type Row } from "../data";
import { fakeApi, paramsOf } from "./fake-api";

const venues = (n: number): Row[] => Array.from({ length: n }, (_, i) => ({ id: `v${i + 1}`, name: `Venue ${i + 1}` }));

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("the lists a page reads", () => {
  it("grows 12, 24, 30 as loadMore appends the next page", async () => {
    fakeApi({ venues: venues(30) });
    const { result } = renderHook(() => useCollection("venues", { pageSize: 12 }));
    await waitFor(() => expect(result.current.items).toHaveLength(12));
    expect(result.current).toMatchObject({ total: 30, pages: 3, hasMore: true, loading: false, error: null });
    act(() => result.current.loadMore());
    await waitFor(() => expect(result.current.items).toHaveLength(24));
    act(() => result.current.loadMore());
    await waitFor(() => expect(result.current.items).toHaveLength(30));
    expect(result.current.hasMore).toBe(false);
  });

  it("asks the server for the search and never filters the page it holds", async () => {
    const api = fakeApi({ venues: venues(3) });
    const { result, rerender } = renderHook(({ q }) => useCollection("venues", { q, search: ["name"], sort: "-updated_at" }), {
      initialProps: { q: "" },
    });
    await waitFor(() => expect(result.current.items).toHaveLength(3));
    rerender({ q: "ca phe" });
    await waitFor(() => expect(api.calls.some((c) => paramsOf(c).get("q") === "ca phe")).toBe(true));
    const asked = paramsOf(api.calls.filter((c) => paramsOf(c).get("q"))[0]!);
    expect(asked.get("search")).toBe("name");
    expect(asked.get("sort")).toBe("-updated_at");
    // The fake does not search, so the three records it sent are what the page shows.
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.items).toHaveLength(3);
  });

  it("sends every filter as the API's parameters and caps the page size at 100", async () => {
    const api = fakeApi({ meetups: [] });
    renderHook(() => useCollection("meetups", {
      pageSize: 200,
      where: { status: ["locked", "settled"], date: { from: "2026-12-01", to: "2026-12-31" }, orders_locked: false, venue: "", organizer: [] },
    }));
    await waitFor(() => expect(api.calls.length).toBeGreaterThan(0));
    const p = paramsOf(api.calls[0]!);
    expect(p.get("limit")).toBe("100");
    expect(p.getAll("status")).toEqual(["locked", "settled"]);
    expect([p.get("date_from"), p.get("date_to"), p.get("orders_locked")]).toEqual(["2026-12-01", "2026-12-31", "false"]);
    expect(p.has("venue") || p.has("organizer")).toBe(false);
  });

  it("shows a page of its own in page mode and the last page when it is asked for one past the end", async () => {
    fakeApi({ venues: venues(30) });
    const { result } = renderHook(() => useCollection("venues", { page: 9, pageSize: 12 }));
    await waitFor(() => expect(result.current.page).toBe(3));
    expect(result.current.items.map((r) => r.id)).toEqual(venues(30).slice(24).map((r) => r.id));
  });

  it("drops the keys the API sends as null", async () => {
    fakeApi({ meetups: [{ id: "m1", name: "A", venue: null }] });
    const { result } = renderHook(() => useCollection("meetups"));
    await waitFor(() => expect(result.current.items).toHaveLength(1));
    expect("venue" in result.current.items[0]!).toBe(false);
  });

  it("reports an error when the API cannot be reached", async () => {
    vi.stubGlobal("fetch", () => Promise.reject(new TypeError("failed to fetch")));
    const { result } = renderHook(() => useCollection("venues"));
    await waitFor(() => expect(result.current.error).not.toBeNull());
    expect(result.current.error?.message).toBe("The server could not be reached.");
    expect(result.current.loading).toBe(false);
  });

  it("reads one record, and a record that is not there is not an error", async () => {
    fakeApi({ venues: venues(2) });
    const found = renderHook(() => useRecord("venues", "v2"));
    await waitFor(() => expect(found.result.current.item?.id).toBe("v2"));
    const missing = renderHook(() => useRecord("venues", "nope"));
    await waitFor(() => expect(missing.result.current.loading).toBe(false));
    expect(missing.result.current).toMatchObject({ item: undefined, error: null });
  });
});

describe("the writes", () => {
  it("send the session and make every list and record on the collection fetch again", async () => {
    const api = fakeApi({ venues: venues(2) });
    const list = renderHook(() => useCollection("venues"));
    const one = renderHook(() => useRecord("venues", "v1"));
    await waitFor(() => expect(list.result.current.items).toHaveLength(2));
    await waitFor(() => expect(one.result.current.item?.name).toBe("Venue 1"));

    await act(async () => {
      await saveRecord("venues", { id: "v1", name: "Renamed" });
    });
    await waitFor(() => expect(list.result.current.items.find((r) => r.id === "v1")?.name).toBe("Renamed"));
    await waitFor(() => expect(one.result.current.item?.name).toBe("Renamed"));
    const put = api.calls.find((c) => c.method === "PUT")!;
    expect(put.url).toBe("/api/v1/venues/v1");
    expect(put.init?.credentials).toBe("include");

    let added: Row | undefined;
    await act(async () => {
      added = await saveRecord("venues", { id: "", name: "Added" });
    });
    expect(added?.id).toBe("new-1");
    expect(api.calls.find((c) => c.method === "POST")?.init?.credentials).toBe("include");
    await waitFor(() => expect(list.result.current.total).toBe(3));

    await act(async () => {
      await deleteRecord("venues", "v2");
    });
    await waitFor(() => expect(list.result.current.items.map((r) => r.id)).not.toContain("v2"));
    expect(api.calls.find((c) => c.method === "DELETE")?.init?.credentials).toBe("include");
  });

  it("throw the server's own message on any answer that is not 2xx", async () => {
    fakeApi({ venues: venues(1) }, { fail: (method) => (method === "GET" ? undefined : { status: 422, message: "name: At most 80 characters." }) });
    await expect(saveRecord("venues", { id: "v1", name: "x" })).rejects.toThrow("name: At most 80 characters.");
    await expect(deleteRecord("venues", "v1")).rejects.toThrow("name: At most 80 characters.");
    await expect(uploadPicture(new File(["x"], "a.png", { type: "image/png" }))).rejects.toThrow("name: At most 80 characters.");
  });

  it("never show a write as saved when the server could not be reached", async () => {
    const api = fakeApi({ venues: venues(1) });
    const list = renderHook(() => useCollection("venues"));
    await waitFor(() => expect(list.result.current.items).toHaveLength(1));
    vi.stubGlobal("fetch", () => Promise.reject(new TypeError("failed to fetch")));
    await expect(saveRecord("venues", { id: "v1", name: "Not saved" })).rejects.toThrow("The server could not be reached.");
    expect(list.result.current.items[0]?.name).toBe("Venue 1");
    expect(api.data.venues?.[0]?.name).toBe("Venue 1");
  });

  it("send a picture as a form field called file and answer its url", async () => {
    const api = fakeApi({});
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
      api.calls.push({ method: init?.method ?? "GET", url: String(input), init });
      return new Response(JSON.stringify({ url: "/api/v1/files/abc.webp" }), { status: 201, headers: { "Content-Type": "application/json" } });
    });
    await expect(uploadPicture(new File(["x"], "a.png", { type: "image/png" }))).resolves.toBe("/api/v1/files/abc.webp");
    const sent = api.calls[api.calls.length - 1]!;
    expect(sent.url).toBe("/api/v1/uploads");
    expect(sent.init?.body).toBeInstanceOf(FormData);
    expect((sent.init?.body as FormData).get("file")).toBeInstanceOf(File);
    expect(sent.init?.credentials).toBe("include");
  });
});
