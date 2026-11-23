import { apiFetch } from "./client";

export type ChecklistSummary = {
  id: string;
  vessel_id: string;
  vessel_name: string;
  period: string;
  department: "engine" | "deck" | string;
  status: string;
  item_count?: number;
  done_count?: number;
};

export type ChecklistItem = {
  id: string;
  code: string;
  title: string;
  status: "pending" | "done" | string;
  done_on: string | null;
  notes: string;
  order: number;
};

export type RunningHours = {
  rh_me_p: string | null;
  rh_me_s: string | null;
  rh_ae_1: string | null;
  rh_ae_2: string | null;
  rh_ae_3: string | null;
  synced_from: string | null;
};

export type ChecklistDetail = {
  id: string;
  vessel_id: string;
  vessel_name: string;
  period: string;
  department: "engine" | "deck" | string;
  status: string;
  created_at: string;
  submitted_at: string | null;
  items: ChecklistItem[];
  running_hours?: RunningHours | null;
};

export type NotificationItem = {
  id: string;
  kind: string;
  title: string;
  body: string;
  period: string;
  ref_type: string;
  ref_id: string | null;
  is_read: boolean;
  created_at: string;
};

export const PMS_STATUS_LABELS: Record<string, string> = {
  created: "Belum dibuka",
  partial: "Sebagian",
  submitted: "Selesai",
};

export const PMS_DEPT_LABELS: Record<string, string> = {
  engine: "Engine",
  deck: "Deck",
};

export function pmsDeptLabel(department: string): string {
  return PMS_DEPT_LABELS[department] ?? department;
}

export function pmsStatusBadge(status: string): string {
  if (status === "submitted") return "badge badge--success";
  if (status === "partial") return "badge badge--warning";
  return "badge badge--info";
}

export function fetchMyPMSChecklists(): Promise<{ items: ChecklistSummary[] }> {
  return apiFetch("/api/pms/checklists/mine");
}

export function fetchPMSChecklist(id: string): Promise<ChecklistDetail> {
  return apiFetch(`/api/pms/checklists/${id}`);
}

export function submitPMSChecklist(
  id: string,
  items: { id: string; status: string; done_on?: string | null; notes: string }[],
): Promise<ChecklistDetail> {
  return apiFetch(`/api/pms/checklists/${id}/submit`, {
    method: "POST",
    body: JSON.stringify({ items }),
  });
}

export function fetchAdminPMS(period?: string): Promise<{ period: string; items: ChecklistSummary[] }> {
  const q = period ? `?period=${encodeURIComponent(period)}` : "";
  return apiFetch(`/api/pms/checklists${q}`);
}

export type RecapCell = {
  checklist_id: string;
  status: string;
  actual: number;
  plan: number;
  percent: number;
};

export type RecapRow = {
  vessel_id: string;
  vessel_name: string;
  department: "engine" | "deck" | string;
  months: (RecapCell | null)[];
};

export type YearRecap = {
  year: number;
  rows: RecapRow[];
};

export function fetchPMSRecap(year?: number | string): Promise<YearRecap> {
  const q = year != null && year !== "" ? `?year=${encodeURIComponent(String(year))}` : "";
  return apiFetch(`/api/pms/recap${q}`);
}

export function currentYearWIB(): number {
  return Number(
    new Intl.DateTimeFormat("en-CA", {
      timeZone: "Asia/Jakarta",
      year: "numeric",
    }).format(new Date()),
  );
}

export function pmsPercentBadge(percent: number): string {
  if (percent >= 90) return "badge--success";
  if (percent >= 80) return "badge--warning";
  return "badge--danger";
}

export const PMS_MONTH_SHORT = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "Mei",
  "Jun",
  "Jul",
  "Agu",
  "Sep",
  "Okt",
  "Nov",
  "Des",
] as const;

export function generatePMS(period?: string): Promise<{
  period: string;
  checklists_upsert: number;
  notifications: number;
}> {
  const q = period ? `?period=${encodeURIComponent(period)}` : "";
  return apiFetch(`/api/pms/generate${q}`, { method: "POST" });
}

export function fetchNotifications(): Promise<{ items: NotificationItem[] }> {
  return apiFetch("/api/notifications/");
}

export function fetchUnreadCount(): Promise<{ count: number }> {
  return apiFetch("/api/notifications/unread-count");
}

export function markNotificationRead(id: string): Promise<NotificationItem> {
  return apiFetch(`/api/notifications/${id}/read`, { method: "POST" });
}

export function currentPeriodWIB(): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Jakarta",
    year: "numeric",
    month: "2-digit",
  })
    .format(new Date())
    .slice(0, 7);
}
