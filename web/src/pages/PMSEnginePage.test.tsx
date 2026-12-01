import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { PMSEnginePage } from "./PMSEnginePage";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("PMSEnginePage", () => {
  it("menampilkan 15 kategori dalam urutan operasional", async () => {
    const labels = [
      "Main Engine (PORT)",
      "Gear Box (PORT)",
      "Main Engine (STARBOARD)",
      "Gear Box (STARBOARD)",
      "Aux Engine No.1",
      "Aux Engine No.2",
      "Aux Engine No.3",
      "Steering Gear",
      "GS Pump",
      "Fuel Transfer Pump",
      "Fresh Transfer Pump",
      "Purifier MDO",
      "Oli Water Separator",
      "Tanki",
      "Winch Jangkar",
    ];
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
        } else if (url.includes("/api/pms/engine")) {
          body = {
            vessel_id: "vessel-1",
            vessel_name: "TB. KAPAL A",
            equipment: labels.map((label, index) => ({
              id: `equipment-${index + 1}`,
              vessel_id: "vessel-1",
              label,
              type_code: "TEST",
              position: null,
              is_active: index !== 6,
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
        <MemoryRouter initialEntries={["/pms/engine"]}>
          <PMSEnginePage />
        </MemoryRouter>
      </QueryClientProvider>,
    );

    const grid = await screen.findByRole("region", { name: "Kategori PMS Engine" });
    const headings = within(grid).getAllByRole("heading", { level: 2 });
    expect(headings).toHaveLength(15);
    expect(headings.map((heading) => heading.textContent)).toEqual(labels);
    expect(within(grid).getByText("Tidak tersedia")).toBeInTheDocument();
  });
});
