import { apiFetch } from "./client";

export type VesselPMSTask = {
  code: string;
  title: string;
  department: "engine" | "deck" | string;
  order: number;
  is_active: boolean;
};

export function fetchAdminVesselPMSTasks(vesselId: string): Promise<{ items: VesselPMSTask[] }> {
  return apiFetch(`/api/admin/vessels/${encodeURIComponent(vesselId)}/pms-tasks`);
}

export function saveAdminVesselPMSTasks(
  vesselId: string,
  items: VesselPMSTask[],
): Promise<{ items: VesselPMSTask[] }> {
  return apiFetch(`/api/admin/vessels/${encodeURIComponent(vesselId)}/pms-tasks`, {
    method: "PUT",
    body: JSON.stringify({ items }),
  });
}
