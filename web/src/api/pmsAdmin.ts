import { apiFetch } from "./client";
import type { EngineTask } from "./pms";

export type PMSTemplateTask = {
  id: string;
  code: string;
  title: string;
  interval_kind: EngineTask["interval_kind"];
  interval_value: number | null;
  sort_order: number;
  is_advisory: boolean;
  is_active: boolean;
};

export type PMSTemplateCategory = {
  id: string;
  code: string;
  name: string;
  tasks: PMSTemplateTask[];
};

export type PMSTemplateCatalog = {
  department: "engine" | "deck" | string;
  categories: PMSTemplateCategory[];
};

export function fetchAdminPMSTemplates(department: "engine" | "deck"): Promise<PMSTemplateCatalog> {
  return apiFetch(`/api/admin/pms/templates?department=${department}`);
}

export type CreatePMSCategoryInput = {
  department: "engine" | "deck";
  code: string;
  name: string;
};

export function createPMSCategory(body: CreatePMSCategoryInput): Promise<PMSTemplateCatalog> {
  return apiFetch("/api/admin/pms/categories", { method: "POST", body: JSON.stringify(body) });
}

export function updatePMSCategory(id: string, name: string): Promise<PMSTemplateCatalog> {
  return apiFetch(`/api/admin/pms/categories/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify({ name }),
  });
}

export type SavePMSTaskInput = {
  equipment_type_id: string;
  title: string;
  code?: string;
  interval_kind: EngineTask["interval_kind"];
  interval_value?: number | null;
  is_advisory?: boolean;
  is_active?: boolean;
};

export type UpdatePMSTaskInput = {
  title: string;
  code?: string;
  interval_kind: EngineTask["interval_kind"];
  interval_value?: number | null;
  is_advisory?: boolean;
  is_active?: boolean;
};

export function createPMSTask(body: SavePMSTaskInput): Promise<PMSTemplateCatalog> {
  return apiFetch("/api/admin/pms/templates", { method: "POST", body: JSON.stringify(body) });
}

export function updatePMSTask(id: string, body: UpdatePMSTaskInput): Promise<PMSTemplateCatalog> {
  return apiFetch(`/api/admin/pms/templates/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
}

export function deletePMSTask(id: string): Promise<PMSTemplateCatalog> {
  return apiFetch(`/api/admin/pms/templates/${encodeURIComponent(id)}`, { method: "DELETE" });
}

export function movePMSTask(id: string, direction: -1 | 1): Promise<PMSTemplateCatalog> {
  return apiFetch(`/api/admin/pms/templates/${encodeURIComponent(id)}/move`, {
    method: "POST",
    body: JSON.stringify({ direction }),
  });
}

export type VesselDeckCategoryAssignment = {
  equipment_type_id: string;
  equipment_type_code: string;
  equipment_type_name: string;
  vessel_equipment_id?: string;
  enabled: boolean;
};

export type VesselEngineSlotAssignment = {
  vessel_equipment_id?: string;
  vessel_label: string;
  position?: string | null;
  equipment_type_id: string;
  equipment_type_code: string;
  equipment_type_name: string;
  enabled: boolean;
};

export type VesselPMSAssignment = {
  vessel_id: string;
  vessel_name: string;
  department: "engine" | "deck" | string;
  deck_items?: VesselDeckCategoryAssignment[];
  engine_items?: VesselEngineSlotAssignment[];
  engine_seeded: boolean;
};

export function fetchVesselPMSAssignment(
  vesselId: string,
  department: "engine" | "deck",
): Promise<VesselPMSAssignment> {
  return apiFetch(
    `/api/admin/pms/vessels/${encodeURIComponent(vesselId)}/assignment?department=${department}`,
  );
}

export function setVesselDeckCategory(
  vesselId: string,
  equipmentTypeId: string,
  enabled: boolean,
): Promise<VesselPMSAssignment> {
  return apiFetch(
    `/api/admin/pms/vessels/${encodeURIComponent(vesselId)}/deck-categories/${encodeURIComponent(equipmentTypeId)}`,
    { method: "PUT", body: JSON.stringify({ enabled }) },
  );
}

export function setVesselEngineCategory(
  vesselId: string,
  equipmentTypeId: string,
  enabled: boolean,
): Promise<VesselPMSAssignment> {
  return apiFetch(
    `/api/admin/pms/vessels/${encodeURIComponent(vesselId)}/engine-categories/${encodeURIComponent(equipmentTypeId)}`,
    { method: "PUT", body: JSON.stringify({ enabled }) },
  );
}

export function setVesselEngineSlot(vesselEquipmentId: string, enabled: boolean): Promise<VesselPMSAssignment> {
  return apiFetch(`/api/admin/pms/vessel-equipment/${encodeURIComponent(vesselEquipmentId)}/active`, {
    method: "PUT",
    body: JSON.stringify({ enabled }),
  });
}

export function seedVesselEngineSlots(vesselId: string, ae3Active: boolean): Promise<VesselPMSAssignment> {
  return apiFetch(`/api/admin/pms/vessels/${encodeURIComponent(vesselId)}/seed-engine`, {
    method: "POST",
    body: JSON.stringify({ ae3_active: ae3Active }),
  });
}

export type PMSTrackingDayCell = {
  date: string;
  done: boolean;
  due: boolean;
};

export type PMSTrackingRHDayValue = {
  date: string;
  value?: string | null;
};

export type PMSTrackingRHRow = {
  label: string;
  key: string;
  days: PMSTrackingRHDayValue[];
};

export type PMSTrackingRow = {
  department: "engine" | "deck" | string;
  group_label: string;
  vessel_equipment_id: string;
  task_template_id: string;
  title: string;
  interval_kind: EngineTask["interval_kind"];
  interval_value: number | null;
  last_done_on: string | null;
  next_due_on: string | null;
  next_due_rh: number | null;
  status: string;
  done_in_range: boolean;
  days: PMSTrackingDayCell[];
};

export type VesselPMSTracking = {
  vessel_id: string;
  vessel_name: string;
  from_date: string;
  to_date: string;
  department: string;
  column_days: string[];
  rh_rows?: PMSTrackingRHRow[];
  items: PMSTrackingRow[];
};

export type DeptMonthlyCompliance = {
  plan: number;
  done: number;
  percent: number;
};

export type VesselMonthlyCompliance = {
  vessel_id: string;
  vessel_name: string;
  engine: DeptMonthlyCompliance;
  deck: DeptMonthlyCompliance;
};

export type FleetMonthlySummary = {
  year: number;
  month: number;
  items: VesselMonthlyCompliance[];
};

export function fetchFleetMonthlySummary(year: number, month: number): Promise<FleetMonthlySummary> {
  const q = new URLSearchParams({ year: String(year), month: String(month) });
  return apiFetch(`/api/admin/pms/fleet-summary?${q}`);
}

export function fetchVesselPMSTracking(
  vesselId: string,
  from: string,
  to: string,
  department: "all" | "engine" | "deck",
): Promise<VesselPMSTracking> {
  const q = new URLSearchParams({ from, to, department });
  return apiFetch(`/api/admin/pms/vessels/${encodeURIComponent(vesselId)}/tracking?${q}`);
}