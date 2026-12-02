import type { PreviousRH } from "../api/dailyReport";

export type RhFieldHint = {
  acuanDate: string | null;
  acuanValue: string | null;
  warning: string | null;
};

function parseRhValue(raw: string): number | null {
  const s = raw.trim();
  if (!s) return null;
  const n = Number.parseFloat(s.replace(",", "."));
  return Number.isFinite(n) ? n : null;
}

function daysBetween(reportDate: string, prevDate: string): number {
  const a = new Date(`${reportDate}T12:00:00+07:00`).getTime();
  const b = new Date(`${prevDate}T12:00:00+07:00`).getTime();
  const days = (a - b) / (1000 * 60 * 60 * 24);
  if (!Number.isFinite(days) || days < 1) return 1;
  return days;
}

function prevValueForKey(prev: PreviousRH, fieldKey: string): string | null {
  const map: Record<string, keyof PreviousRH> = {
    rh_me_p: "rh_me_p",
    rh_me_s: "rh_me_s",
    rh_ae_1: "rh_ae_1",
    rh_ae_2: "rh_ae_2",
    rh_ae_3: "rh_ae_3",
  };
  const k = map[fieldKey];
  if (!k) return null;
  const v = prev[k];
  if (v == null || String(v).trim() === "") return null;
  return String(v).trim();
}

export function rhFieldHint(
  fieldKey: string,
  label: string,
  currentRaw: string,
  reportDate: string,
  previous: PreviousRH | null | undefined,
): RhFieldHint {
  if (!previous) {
    return { acuanDate: null, acuanValue: null, warning: null };
  }
  const acuanValue = prevValueForKey(previous, fieldKey);
  const acuanDate = previous.report_date;
  if (!acuanValue) {
    return { acuanDate, acuanValue: null, warning: null };
  }

  const currVal = parseRhValue(currentRaw);
  const prevVal = parseRhValue(acuanValue);
  if (currVal == null || prevVal == null) {
    return { acuanDate, acuanValue, warning: null };
  }

  const days = daysBetween(reportDate, acuanDate);
  const maxDelta = days * 24;
  const delta = currVal - prevVal;

  if (delta < -0.001) {
    return {
      acuanDate,
      acuanValue,
      warning: `${label} turun dari ${prevVal} (${acuanDate}) ke ${currVal} — biasanya RH tidak boleh turun`,
    };
  }
  if (delta > maxDelta + 0.001) {
    return {
      acuanDate,
      acuanValue,
      warning: `${label} naik ${delta.toFixed(1)} jam dari ${prevVal} (${acuanDate}) ke ${currVal} — melebihi batas wajar ${maxDelta.toFixed(0)} jam (${days.toFixed(0)} hari)`,
    };
  }

  return { acuanDate, acuanValue, warning: null };
}