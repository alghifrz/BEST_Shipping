import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { MasukPage } from "./MasukPage";

describe("MasukPage", () => {
  it("menampilkan error validasi inline bila nama pengguna kosong", async () => {
    const user = userEvent.setup();
    render(
      <MemoryRouter>
        <MasukPage />
      </MemoryRouter>,
    );

    await user.click(screen.getByRole("button", { name: "Masuk" }));

    expect(screen.getByRole("alert")).toHaveTextContent("Isi nama pengguna.");
    expect(screen.getByLabelText("Nama pengguna")).toHaveAttribute("aria-invalid", "true");
  });
});
