import { apiFetch } from "./client";

export type VesselRHField = {
  field_key: string;
  label: string;
  order: number;
  is_active: boolean;
};

export function fetchAdminVesselRHFields(vesselId: string): Promise<{ items: VesselRHField[] }> {
  return apiFetch(`/api/admin/vessels/${encodeURIComponent(vesselId)}/daily-running-hours`);
}

export function saveAdminVesselRHFields(
  vesselId: string,
  items: VesselRHField[],
): Promise<{ items: VesselRHField[] }> {
  return apiFetch(`/api/admin/vessels/${encodeURIComponent(vesselId)}/daily-running-hours`, {
    method: "PUT",
    body: JSON.stringify({ items }),
  });
}