import type { fetchVesselPMSTracking } from "../api/pmsAdmin";
import { pmsCompliancePercent } from "./pms";

export type PMSTracking = Awaited<ReturnType<typeof fetchVesselPMSTracking>>;
export type TrackingRow = PMSTracking["items"][number];
export type RhRow = NonNullable<PMSTracking["rh_rows"]>[number];
export type Compliance = ReturnType<typeof pmsCompliancePercent>;

/** Skor di bawah angka ini ditandai merah. */
export const PMS_SCORE_WARN = 80;

export type TrackingGroup = {
  key: string;
  department: string;
  groupLabel: string;
  items: TrackingRow[];
  compliance: Compliance;
  /** Nomor urut baris pertama grup (untuk kolom No). */
  firstNo: number;
};

/** Kelompokkan baris per departemen dan peralatan. Urutan kemunculan dipertahankan. */
export function buildGroups(items: TrackingRow[], from: string, to: string): TrackingGroup[] {
  const map = new Map<string, TrackingRow[]>();
  const meta = new Map<string, { department: string; groupLabel: string }>();
  for (const row of items) {
    const key = `${row.department}|${row.vessel_equipment_id}`;
    const list = map.get(key);
    if (list) list.push(row);
    else {
      map.set(key, [row]);
      meta.set(key, { department: row.department, groupLabel: row.group_label });
    }
  }
  let no = 1;
  return [...map.entries()].map(([key, rows]) => {
    const group: TrackingGroup = {
      key,
      ...meta.get(key)!,
      items: rows,
      compliance: pmsCompliancePercent(rows, from, to),
      firstNo: no,
    };
    no += rows.length;
    return group;
  });
}
