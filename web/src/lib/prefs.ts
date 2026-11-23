const VESSEL_KEY = "best-fleet:preferred-vessel";
const DRAFT_PREFIX = "best-fleet:dr-draft:";

export function getPreferredVesselId(): string | null {
  try {
    return localStorage.getItem(VESSEL_KEY);
  } catch {
    return null;
  }
}

export function setPreferredVesselId(id: string) {
  try {
    localStorage.setItem(VESSEL_KEY, id);
  } catch {
    /* ignore quota / private mode */
  }
}

export function pickDefaultVesselId(ids: string[]): string {
  if (ids.length === 0) return "";
  const pref = getPreferredVesselId();
  if (pref && ids.includes(pref)) return pref;
  return ids[0];
}

export type DailyReportDraft = {
  vesselId: string;
  reportDate: string;
  checkTime: string;
  bargeName: string;
  inspectorName: string;
  ops: string;
  statusMe: string;
  statusAe: string;
  statusSteering: string;
  remarks: string;
  rhMeP: string;
  rhMeS: string;
  rhAeP: string;
  rhAeS: string;
  items: { code: string; value: "baik" | "kurang_baik"; remarks: string }[];
  savedAt: string;
};

function draftKey(vesselId: string, reportDate: string) {
  return `${DRAFT_PREFIX}${vesselId}:${reportDate}`;
}

export function loadDailyReportDraft(vesselId: string, reportDate: string): DailyReportDraft | null {
  if (!vesselId || !reportDate) return null;
  try {
    const raw = localStorage.getItem(draftKey(vesselId, reportDate));
    if (!raw) return null;
    return JSON.parse(raw) as DailyReportDraft;
  } catch {
    return null;
  }
}

export function saveDailyReportDraft(draft: Omit<DailyReportDraft, "savedAt">) {
  if (!draft.vesselId || !draft.reportDate) return;
  try {
    const payload: DailyReportDraft = { ...draft, savedAt: new Date().toISOString() };
    localStorage.setItem(draftKey(draft.vesselId, draft.reportDate), JSON.stringify(payload));
  } catch {
    /* ignore */
  }
}

export function clearDailyReportDraft(vesselId: string, reportDate: string) {
  try {
    localStorage.removeItem(draftKey(vesselId, reportDate));
  } catch {
    /* ignore */
  }
}
