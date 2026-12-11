import type { EngineTask } from "../api/pms";

export type PMSIntervalFields = Pick<EngineTask, "interval_kind" | "interval_value">;

export function trackingIntervalLabel(row: {
  interval_kind?: string;
  interval_value?: number | null;
}): string {
  const kind = row.interval_kind ?? "";
  if (kind === "DAILY") return "Harian";
  if (kind === "WEEKLY") return "Mingguan";
  if (kind === "MONTHLY") return "Bulanan";
  if (kind === "WEEKS") return `${row.interval_value ?? 0} minggu`;
  if (kind === "MONTHS") return `${row.interval_value ?? 0} bulan`;
  if (kind === "HOURS") return `${row.interval_value ?? 0} jam`;
  return intervalKindLabel(kind);
}

export function intervalKindLabel(kind: string): string {
  if (kind === "DAILY") return "Harian";
  if (kind === "WEEKLY") return "Mingguan";
  if (kind === "MONTHLY") return "Bulanan";
  if (kind === "WEEKS" || kind === "MONTHS" || kind === "HOURS") return kind;
  return kind;
}

export function intervalLabel(task: EngineTask): string {
  if (task.interval_kind === "DAILY") return "Harian";
  if (task.interval_kind === "WEEKLY") return "Mingguan";
  if (task.interval_kind === "WEEKS") return `${task.interval_value ?? 0} minggu sekali`;
  if (task.interval_kind === "MONTHLY") return "Bulanan";
  if (task.interval_kind === "MONTHS") return `${task.interval_value ?? 0} bulan sekali`;
  return `${task.interval_value ?? 0} jam sekali`;
}

export function dueLabel(task: EngineTask): string {
  if (task.next_due_on) return `Batas ${dateLabel(task.next_due_on)}`;
  if (task.next_due_rh != null) return `Batas ${task.next_due_rh.toLocaleString("id-ID")} RH`;
  return "Batas ditentukan setelah pemeriksaan pertama";
}

export function dueTone(task: EngineTask): string {
  if (task.status === "LEWAT" || task.status === "RH_BELUM_ADA") return " pms-task-row__due--danger";
  if (task.status === "SEGERA" || task.status === "BELUM" || task.status === "BELUM_ADA_BASELINE") {
    return " pms-task-row__due--warning";
  }
  return "";
}

export function isTaskChecked(task: EngineTask): boolean {
  return task.last_done_on != null && task.status === "SELESAI";
}

export function actionableTaskCount(tasks: EngineTask[]): number {
  return tasks.filter((task) => task.status !== "SELESAI").length;
}

export type PMSTaskStats = {
  total: number;
  selesai: number;
  perlu: number;
  lewat: number;
};

/** Days in calendar month (month 1–12). */
export function daysInCalendarMonth(year: number, month: number): number {
  return new Date(year, month, 0).getDate();
}

/** Inclusive day count between ISO dates (YYYY-MM-DD). */
export function daysInclusiveInRange(fromIso: string, toIso: string): number {
  const f = parseIsoDateUTC(fromIso);
  const t = parseIsoDateUTC(toIso);
  if (!f || !t || t < f) return 0;
  return Math.round((t.getTime() - f.getTime()) / 86_400_000) + 1;
}

function parseIsoDateUTC(iso: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso);
  if (!m) return null;
  return new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])));
}

function pmsTaskWeightForDays(
  task: Pick<EngineTask, "interval_kind" | "interval_value">,
  days: number,
): number {
  if (days <= 0) return 0;
  const v = task.interval_value ?? 0;
  switch (task.interval_kind) {
    case "DAILY":
      return days;
    case "WEEKLY":
      return Math.ceil(days / 7);
    case "MONTHLY":
      return 1;
    case "WEEKS":
      if (v <= 0) return 0;
      return Math.ceil(days / (7 * v));
    case "MONTHS":
      if (v <= 0) return 0;
      return Math.max(1, Math.ceil(days / (30 * v)));
    case "HOURS":
      return 1;
    default:
      return 1;
  }
}

/**
 * Monthly weight for one PMS task template (planned workload units in that month).
 * DAILY = days in month; WEEKLY ≈ weeks in month; others follow interval kind.
 */
export function pmsTaskMonthlyWeight(
  task: Pick<EngineTask, "interval_kind" | "interval_value">,
  year: number,
  month: number,
): number {
  return pmsTaskWeightForDays(task, daysInCalendarMonth(year, month));
}

export function pmsTaskRangeWeight(
  task: Pick<EngineTask, "interval_kind" | "interval_value">,
  fromIso: string,
  toIso: string,
): number {
  return pmsTaskWeightForDays(task, daysInclusiveInRange(fromIso, toIso));
}

export type PMSCompliance = {
  plan: number;
  done: number;
  percent: number;
};

export function pmsCompliancePercent(
  tasks: (PMSIntervalFields & { days?: { done: boolean }[] })[],
  fromIso: string,
  toIso: string,
): PMSCompliance {
  let plan = 0;
  let done = 0;
  for (const task of tasks) {
    const w = pmsTaskRangeWeight(task, fromIso, toIso);
    if (w <= 0) continue;
    plan += w;
    const n = Math.min(w, (task.days ?? []).filter((d) => d.done).length);
    done += n;
  }
  const percent = plan > 0 ? Math.round((done * 100) / plan) : 0;
  return { plan, done, percent };
}

export function pmsMonthlyScore(tasks: PMSIntervalFields[], year: number, month: number): number {
  let total = 0;
  for (const task of tasks) {
    total += pmsTaskMonthlyWeight(task, year, month);
  }
  return total;
}

/** Badge class for monthly compliance percent (highlight under 80%). */
export function pmsMonthlyPercentBadge(percent: number): string {
  if (percent < 80) return "badge badge--danger";
  if (percent < 90) return "badge badge--warning";
  return "badge badge--success";
}

export function pmsTaskStats(tasks: EngineTask[]): PMSTaskStats {
  let selesai = 0;
  let perlu = 0;
  let lewat = 0;
  for (const task of tasks) {
    if (task.status === "SELESAI") {
      selesai++;
      continue;
    }
    if (task.status === "LEWAT" || task.status === "RH_BELUM_ADA") {
      lewat++;
      continue;
    }
    perlu++;
  }
  return { total: tasks.length, selesai, perlu, lewat };
}

export const PMS_DUE_STATUS_LABELS: Record<string, string> = {
  SELESAI: "Selesai",
  BELUM: "Jatuh tempo",
  SEGERA: "Segera",
  LEWAT: "Lewat",
  BELUM_ADA_BASELINE: "Belum baseline",
  RH_BELUM_ADA: "RH belum ada",
};

/** Hari dalam bulan untuk header matriks pelacakan (tooltip pakai formatPMSDate). */
export function formatPMSTrackingDayHeader(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso);
  if (!m) return iso;
  return `${Number(m[3])}/${Number(m[2])}`;
}

const TRACKING_WEEKDAY = new Intl.DateTimeFormat("id-ID", {
  weekday: "short",
  timeZone: "Asia/Jakarta",
});

/** Nama hari singkat (Sen, Sel, …) untuk header matriks pelacakan. */
export function formatPMSTrackingWeekdayShort(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso);
  if (!m) return "";
  const d = new Date(`${iso}T12:00:00+07:00`);
  return TRACKING_WEEKDAY.format(d).replace(/\./g, "");
}

/** Angka tanggal saja untuk header matriks (baris kedua di bawah nama hari). */
export function formatPMSTrackingDayNumber(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso);
  if (!m) return iso;
  return String(Number(m[3]));
}

export function formatPMSDate(iso: string | null | undefined): string {
  if (!iso) return "—";
  return new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "Asia/Jakarta",
  }).format(new Date(`${iso}T00:00:00+07:00`));
}

export function nextDueLabel(task: {
  next_due_on: string | null;
  next_due_rh: number | null;
}): string {
  if (task.next_due_on) return formatPMSDate(task.next_due_on);
  if (task.next_due_rh != null) return `${task.next_due_rh.toLocaleString("id-ID")} RH`;
  return "—";
}

export function pmsDueStatusBadge(status: string): string {
  if (status === "SELESAI") return "badge badge--success";
  if (status === "LEWAT" || status === "RH_BELUM_ADA") return "badge badge--danger";
  if (status === "SEGERA") return "badge badge--warning";
  return "badge badge--info";
}

function dateLabel(value: string): string {
  return new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "Asia/Jakarta",
  }).format(new Date(`${value}T00:00:00+07:00`));
}
