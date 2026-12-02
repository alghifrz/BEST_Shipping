import { describe, expect, it } from "vitest";
import { pmsCompliancePercent, pmsMonthlyScore, pmsTaskMonthlyWeight } from "./pms";

describe("pmsTaskMonthlyWeight", () => {
  it("weights daily by days in month", () => {
    expect(pmsTaskMonthlyWeight({ interval_kind: "DAILY", interval_value: null }, 2026, 12)).toBe(31);
    expect(pmsTaskMonthlyWeight({ interval_kind: "DAILY", interval_value: null }, 2026, 2)).toBe(28);
  });

  it("weights weekly by weeks in month", () => {
    expect(pmsTaskMonthlyWeight({ interval_kind: "WEEKLY", interval_value: null }, 2026, 12)).toBe(5);
  });

  it("sums score across tasks", () => {
    const score = pmsMonthlyScore(
      [
        { interval_kind: "DAILY", interval_value: null } as const,
        { interval_kind: "WEEKLY", interval_value: null } as const,
      ],
      2026,
      12,
    );
    expect(score).toBe(31 + 5);
  });
});

describe("pmsCompliancePercent", () => {
  it("computes percent for date range", () => {
    const c = pmsCompliancePercent(
      [
        {
          interval_kind: "DAILY",
          interval_value: null,
          days: [
            { done: true },
            { done: true },
            { done: false },
          ],
        },
      ],
      "2026-12-01",
      "2026-12-03",
    );
    expect(c.plan).toBe(3);
    expect(c.done).toBe(2);
    expect(c.percent).toBe(67);
  });
});