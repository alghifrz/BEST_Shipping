import type { EngineTask } from "../api/pms";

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
