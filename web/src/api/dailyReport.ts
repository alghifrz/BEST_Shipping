import { ApiError, apiFetch } from "./client";

export type ChecklistMeta = {
  code: string;
  label: string;
  order: number;
};

export type RHFieldMeta = {
  field_key: string;
  label: string;
  order: number;
};

export type ReportItemInput = {
  code: string;
  value: "baik" | "kurang_baik";
  remarks: string;
};

export type SubmitDailyReportInput = {
  vessel_id: string;
  report_date: string;
  inspector_name: string;
  check_time: string;
  barge_name: string;
  operational_status: string;
  status_me: string;
  status_ae: string;
  status_steering: string;
  remarks: string;
  rh_me_p?: string | null;
  rh_me_s?: string | null;
  rh_ae_1?: string | null;
  rh_ae_2?: string | null;
  rh_ae_3?: string | null;
  items: ReportItemInput[];
  confirm_rh_warnings?: boolean;
};

export type PreviousRH = {
  report_date: string;
  rh_me_p: string | null;
  rh_me_s: string | null;
  rh_ae_1: string | null;
  rh_ae_2: string | null;
  rh_ae_3: string | null;
};

export type ReportDetail = {
  id: string;
  vessel_id: string;
  vessel_name: string;
  report_date: string;
  inspector_name: string;
  check_time: string;
  barge_name: string;
  operational_status: string;
  status_me: string;
  status_ae: string;
  status_steering: string;
  remarks: string;
  rh_me_p: string | null;
  rh_me_s: string | null;
  rh_ae_1: string | null;
  rh_ae_2: string | null;
  rh_ae_3: string | null;
  submitted_at: string;
  updated_at: string;
  items: { code: string; label: string; value: string; remarks: string }[];
  photos?: ReportPhoto[];
};

export type ReportPhoto = {
  id: string;
  original_name: string;
  content_type: string;
  size_bytes: number;
  url: string;
};

export type ReportSummary = {
  id: string;
  vessel_id: string;
  vessel_name: string;
  report_date: string;
  inspector_name: string;
  operational_status: string;
  submitted_at: string;
};

export type MissingVessel = {
  id: string;
  name: string;
};

export function fetchChecklistMeta(vesselId: string): Promise<{ items: ChecklistMeta[]; rh_fields: RHFieldMeta[] }> {
  return apiFetch(`/api/meta/checklist-items?vessel_id=${encodeURIComponent(vesselId)}`);
}

export function submitDailyReport(body: SubmitDailyReportInput): Promise<ReportDetail> {
  return apiFetch("/api/daily-reports/", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function fetchDailyReport(id: string): Promise<ReportDetail> {
  return apiFetch(`/api/daily-reports/${id}`);
}

export async function uploadDailyReportPhoto(reportId: string, file: File): Promise<ReportPhoto> {
  const body = new FormData();
  body.append("photo", file);
  const res = await fetch(`/api/daily-reports/${encodeURIComponent(reportId)}/photos`, {
    method: "POST",
    body,
    credentials: "include",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new ApiError(data?.error?.code ?? "error", data?.error?.message ?? "Gagal unggah foto");
  }
  return data as ReportPhoto;
}

export function adminReportsExportURL(params: {
  from?: string;
  to?: string;
  vessel_id?: string;
  operational_status?: string;
}): string {
  const q = new URLSearchParams();
  if (params.from) q.set("from", params.from);
  if (params.to) q.set("to", params.to);
  if (params.vessel_id) q.set("vessel_id", params.vessel_id);
  if (params.operational_status) q.set("operational_status", params.operational_status);
  const s = q.toString();
  return `/api/daily-reports/export${s ? `?${s}` : ""}`;
}

export function fetchMyReports(limit = 30): Promise<{ items: ReportSummary[] }> {
  return apiFetch(`/api/daily-reports/mine?limit=${limit}`);
}

export function fetchAdminReports(params: {
  from?: string;
  to?: string;
  vessel_id?: string;
  operational_status?: string;
  limit?: number;
}): Promise<{ items: ReportSummary[] }> {
  const q = new URLSearchParams();
  if (params.from) q.set("from", params.from);
  if (params.to) q.set("to", params.to);
  if (params.vessel_id) q.set("vessel_id", params.vessel_id);
  if (params.operational_status) q.set("operational_status", params.operational_status);
  q.set("limit", String(params.limit ?? 50));
  return apiFetch(`/api/daily-reports/?${q.toString()}`);
}

export function fetchMissingToday(): Promise<{ items: MissingVessel[] }> {
  return apiFetch("/api/daily-reports/missing-today");
}

export function fetchPreviousRH(
  vesselId: string,
  date: string,
): Promise<{ previous: PreviousRH | null }> {
  const q = new URLSearchParams({ vessel_id: vesselId, date });
  return apiFetch(`/api/daily-reports/previous-rh?${q.toString()}`);
}

export const OPS_LABELS: Record<string, string> = {
  bisa_berlayar: "Bisa berlayar",
  perlu_pemeriksaan: "Perlu pemeriksaan",
  tidak_bisa_berlayar: "Tidak bisa berlayar",
};

export const STATUS_LABELS: Record<string, string> = {
  baik: "Baik",
  kurang_baik: "Kurang Baik",
};

export function todayWIB(): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Jakarta",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date());
}

/** Current clock time in WIB as HH:MM (for jam pengecekan default). */
export function nowTimeWIB(): string {
  return new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(new Date());
}

export function opsBadgeClass(status: string): string {
  if (status === "bisa_berlayar") return "badge badge--success";
  if (status === "perlu_pemeriksaan") return "badge badge--warning";
  if (status === "tidak_bisa_berlayar") return "badge badge--danger";
  return "badge";
}
