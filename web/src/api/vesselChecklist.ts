import { apiFetch } from "./client";

export type VesselChecklistItem = {
  code: string;
  label: string;
  order: number;
  is_active: boolean;
};

export function fetchAdminVesselChecklist(vesselId: string): Promise<{ items: VesselChecklistItem[] }> {
  return apiFetch(`/api/admin/vessels/${encodeURIComponent(vesselId)}/daily-checklist`);
}

export function saveAdminVesselChecklist(
  vesselId: string,
  items: VesselChecklistItem[],
): Promise<{ items: VesselChecklistItem[] }> {
  return apiFetch(`/api/admin/vessels/${encodeURIComponent(vesselId)}/daily-checklist`, {
    method: "PUT",
    body: JSON.stringify({ items }),
  });
}
