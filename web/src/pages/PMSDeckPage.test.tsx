import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { PMSDeckPage } from "./PMSDeckPage";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("PMSDeckPage", () => {
  it("menampilkan 21 kategori Deck dalam urutan sumber", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = String(input);
        let body: unknown = { count: 0 };
        if (url.includes("/api/auth/me")) {
          body = {
            id: "user-1",
            username: "kkm.test",
            display_name: "KKM Test",
            role: "kkm",
            vessel_ids: ["vessel-1"],
          };
        } else if (url.includes("/api/pms/deck")) {
          body = {
            vessel_id: "vessel-1",
            vessel_name: "TB. KAPAL A",
            categories: Array.from({ length: 21 }, (_, index) => ({
              id: `category-${index + 1}`,
              vessel_id: "vessel-1",
              label: `Kategori Deck ${index + 1}`,
              sort_order: index + 1,
              tasks: [],
            })),
          };
        }
        return new Response(JSON.stringify(body), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }),
    );
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={["/pms/deck"]}>
          <PMSDeckPage />
        </MemoryRouter>
      </QueryClientProvider>,
    );

    const grid = await screen.findByRole("region", { name: "Kategori PMS Deck" });
    const headings = within(grid).getAllByRole("heading", { level: 2 });
    expect(headings).toHaveLength(21);
    expect(headings[0]).toHaveTextContent("Kategori Deck 1");
    expect(headings[20]).toHaveTextContent("Kategori Deck 21");
  });
});
