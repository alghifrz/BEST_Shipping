import { Fragment, type CSSProperties } from "react";
import { pmsDeptLabel } from "../../api/pms";
import {
  formatPMSDate,
  formatPMSTrackingDayNumber,
  formatPMSTrackingWeekdayShort,
  pmsMonthlyPercentBadge,
  trackingIntervalLabel,
} from "../../lib/pms";
import type { RhRow, TrackingGroup } from "../../lib/pmsTracking";

type Props = {
  days: string[];
  groups: TrackingGroup[];
  rhRows: RhRow[];
  today: string;
};

const fmt = (n: number) => n.toLocaleString("id-ID");

export function TrackingMatrix({ days, groups, rhRows, today }: Props) {
  const showRh = rhRows.length > 0;
  const matrixStyle = { "--days": days.length } as CSSProperties;

  return (
    <div
      className="pms-matrix"
      style={matrixStyle}
      tabIndex={0}
      role="region"
      aria-label="Matriks pelacakan PMS, geser untuk melihat tanggal dan baris lainnya"
    >
      <table className="pms-table">
        <colgroup>
          <col className="pms-col-no" />
          <col className="pms-col-task" />
          <col className="pms-col-interval" />
          {days.map((day) => (
            <col key={day} className="pms-col-day" />
          ))}
        </colgroup>
        <thead>
          <tr className="pms-head-row">
            <th className="num pms-pin pms-pin-1 pms-no" scope="col">
              No
            </th>
            <th className="pms-pin pms-pin-2" scope="col">
              Pekerjaan
            </th>
            <th className="pms-pin pms-pin-3" scope="col">
              Interval
            </th>
            {days.map((day) => (
              <th
                key={day}
                className={`pms-day${day === today ? " is-today" : ""}`}
                scope="col"
                title={formatPMSDate(day)}
              >
                <span className="pms-day-head">
                  <span className="pms-day-head__wd">{formatPMSTrackingWeekdayShort(day)}</span>
                  <span className="pms-day-head__num">{formatPMSTrackingDayNumber(day)}</span>
                </span>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {showRh ? (
            <>
              <tr className="pms-rh-title">
                <td colSpan={3} className="pms-pin pms-pin-merged pms-rh-title__label">
                  Running hours (daily report)
                </td>
                {days.map((day) => (
                  <td key={day} className="pms-day pms-rh-title__pad" aria-hidden="true" />
                ))}
              </tr>
              {rhRows.map((rh) => (
                <tr key={rh.key} className="pms-rh-row">
                  <td className="pms-pin pms-pin-1 pms-no" aria-hidden="true" />
                  <td className="pms-pin pms-pin-2 pms-rh-row__label">{rh.label}</td>
                  <td className="pms-pin pms-pin-3 pms-rh-row__unit">RH</td>
                  {days.map((day) => {
                    const value = rh.days.find((d) => d.date === day)?.value?.trim();
                    return (
                      <td
                        key={day}
                        className={`pms-day pms-rh__value${day === today ? " is-today" : ""}`}
                        title={`${rh.label}, ${formatPMSDate(day)}: ${value || "kosong"}`}
                      >
                        {value || "—"}
                      </td>
                    );
                  })}
                </tr>
              ))}
            </>
          ) : null}
          {groups.map((group) => (
            <Fragment key={group.key}>
              <tr className="pms-band">
                <td colSpan={3} className="pms-pin pms-pin-merged">
                  <span className="pms-band__dept">{pmsDeptLabel(group.department)}</span>
                  <span className="pms-band__name">{group.groupLabel}</span>
                  <span
                    className={`pms-band__score ${pmsMonthlyPercentBadge(group.compliance.percent)}`}
                    title={`${fmt(group.compliance.done)} dari ${fmt(group.compliance.plan)} target`}
                  >
                    Skor {group.compliance.percent}%
                  </span>
                </td>
                {days.map((day) => (
                  <td key={day} className="pms-day pms-band__day" aria-hidden="true" />
                ))}
              </tr>
              {group.items.map((row, i) => (
                <tr key={`${row.vessel_equipment_id}-${row.task_template_id}`} className="pms-data">
                  <td className="num pms-pin pms-pin-1 pms-no">{group.firstNo + i}</td>
                  <td className="pms-pin pms-pin-2">
                    <span className="pms-task__title" title={row.title}>
                      {row.title}
                    </span>
                    <span className="pms-task__interval">{trackingIntervalLabel(row)}</span>
                  </td>
                  <td className="pms-pin pms-pin-3 pms-interval">{trackingIntervalLabel(row)}</td>
                  {(row.days ?? []).map((cell) => {
                    const label = formatPMSDate(cell.date);
                    const state = cell.done ? "Selesai" : cell.due ? "Perlu dicek" : "Tidak ada catatan";
                    return (
                      <td key={cell.date} className={`pms-day${cell.date === today ? " is-today" : ""}`}>
                        <div className="pms-day__inner">
                          <span className="sr-only">
                            {state}, {label}
                          </span>
                          {cell.done ? (
                            <span className="pms-cell pms-cell--done" aria-hidden="true">
                              ✓
                            </span>
                          ) : cell.due ? (
                            <span className="pms-cell pms-cell--due" aria-hidden="true" />
                          ) : null}
                        </div>
                      </td>
                    );
                  })}
                </tr>
              ))}
            </Fragment>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function TrackingMatrixSkeleton() {
  return (
    <div className="pms-skeleton" role="status" aria-label="Memuat matriks pelacakan">
      <span className="pms-skeleton__row" style={{ "--w": "100%" } as CSSProperties} />
      <span className="pms-skeleton__row" style={{ "--w": "92%" } as CSSProperties} />
      <span className="pms-skeleton__row" style={{ "--w": "88%" } as CSSProperties} />
      <span className="pms-skeleton__row" style={{ "--w": "95%" } as CSSProperties} />
      <span className="pms-skeleton__row" style={{ "--w": "70%" } as CSSProperties} />
    </div>
  );
}