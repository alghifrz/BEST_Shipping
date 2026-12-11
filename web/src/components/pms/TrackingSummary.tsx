import { PMS_SCORE_WARN, type Compliance, type TrackingGroup } from "../../lib/pmsTracking";

type Props = {
  overall: Compliance;
  doneCount: number;
  taskCount: number;
  groups: TrackingGroup[];
};

const fmt = (n: number) => n.toLocaleString("id-ID");

function scoreTone(percent: number): "ok" | "warn" | "danger" {
  if (percent < PMS_SCORE_WARN) return "danger";
  if (percent < 90) return "warn";
  return "ok";
}

/** Tiga angka ringkas untuk rentang yang sedang dilihat. */
export function TrackingSummary({ overall, doneCount, taskCount, groups }: Props) {
  const low = groups.filter((g) => g.compliance.percent < PMS_SCORE_WARN).length;
  return (
    <section className="pms-summary" aria-label="Ringkasan rentang">
      <div className="pms-stat" data-tone={scoreTone(overall.percent)}>
        <span className="pms-stat__value">{overall.percent}%</span>
        <span className="pms-stat__label">Skor keseluruhan</span>
        <span className="pms-stat__hint">
          {fmt(overall.done)} dari {fmt(overall.plan)} target
        </span>
      </div>
      <div className="pms-stat">
        <span className="pms-stat__value">{fmt(doneCount)}</span>
        <span className="pms-stat__label">Pekerjaan tercatat</span>
        <span className="pms-stat__hint">dari {fmt(taskCount)} pekerjaan aktif</span>
      </div>
      <div className="pms-stat" data-tone={low > 0 ? "warn" : undefined}>
        <span className="pms-stat__value">{fmt(low)}</span>
        <span className="pms-stat__label">Kategori di bawah {PMS_SCORE_WARN}%</span>
        <span className="pms-stat__hint">dari {fmt(groups.length)} kategori</span>
      </div>
    </section>
  );
}