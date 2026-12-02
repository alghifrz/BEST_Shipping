import { describe, expect, it } from "vitest";
import { rhFieldHint } from "./dailyRh";

describe("rhFieldHint", () => {
  const prev = {
    report_date: "2026-11-30",
    rh_me_p: "1000",
    rh_me_s: null,
    rh_ae_1: null,
    rh_ae_2: null,
    rh_ae_3: null,
  };

  it("flags decrease", () => {
    const h = rhFieldHint("rh_me_p", "ME/P", "999", "2026-12-02", prev);
    expect(h.warning).toMatch(/turun/);
  });

  it("flags excessive increase", () => {
    const h = rhFieldHint("rh_me_p", "ME/P", "1100", "2026-12-02", prev);
    expect(h.warning).toMatch(/melebihi batas wajar/);
  });

  it("ok when within band", () => {
    const h = rhFieldHint("rh_me_p", "ME/P", "1010", "2026-12-02", prev);
    expect(h.warning).toBeNull();
  });
});