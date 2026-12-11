import { rangePresets, type DateRange } from "../../lib/pmsRange";

export type DeptFilter = "all" | "engine" | "deck";

const DEPTS: ReadonlyArray<readonly [DeptFilter, string]> = [
  ["all", "Semua"],
  ["engine", "Engine"],
  ["deck", "Deck"],
];

type Props = {
  today: string;
  dept: DeptFilter;
  onDept: (d: DeptFilter) => void;
  vessels: { id: string; name: string }[];
  vesselId: string;
  onVessel: (id: string) => void;
  range: DateRange;
  onRange: (r: DateRange) => void;
  rangeError: string | null;
  dayCount: number;
};

export function TrackingFilters(p: Props) {
  const presets = rangePresets(p.today);
  const errorId = "pms-track-range-error";
  const dayLabel = p.dayCount === 1 ? "1 hari" : `${p.dayCount} hari`;

  return (
    <section className="island pms-filters" aria-label="Filter pelacakan">
      <div className="pms-filters__row">
        <div className="pms-seg" role="group" aria-label="Tampilan departemen">
          {DEPTS.map(([key, label]) => (
            <button
              key={key}
              type="button"
              className="pms-seg__item"
              aria-pressed={p.dept === key}
              onClick={() => p.onDept(key)}
            >
              {label}
            </button>
          ))}
        </div>

        <div className="pms-filters__fields">
        <div className="field">
          <label className="field__label" htmlFor="pms-track-vessel">
            Kapal
          </label>
          <select
            id="pms-track-vessel"
            className="select"
            value={p.vesselId}
            onChange={(e) => p.onVessel(e.target.value)}
            disabled={p.vessels.length === 0}
          >
            {p.vessels.length === 0 ? (
              <option value="">Belum ada kapal</option>
            ) : (
              p.vessels.map((v) => (
                <option key={v.id} value={v.id}>
                  {v.name}
                </option>
              ))
            )}
          </select>
        </div>
        <div className="field">
          <label className="field__label" htmlFor="pms-track-from">
            Dari tanggal
          </label>
          <input
            id="pms-track-from"
            type="date"
            className="input"
            value={p.range.from}
            max={p.range.to || undefined}
            aria-invalid={p.rangeError ? true : undefined}
            aria-describedby={p.rangeError ? errorId : undefined}
            onChange={(e) => p.onRange({ ...p.range, from: e.target.value })}
          />
        </div>
        <div className="field">
          <label className="field__label" htmlFor="pms-track-to">
            Sampai tanggal
          </label>
          <input
            id="pms-track-to"
            type="date"
            className="input"
            value={p.range.to}
            min={p.range.from || undefined}
            aria-invalid={p.rangeError ? true : undefined}
            aria-describedby={p.rangeError ? errorId : undefined}
            onChange={(e) => p.onRange({ ...p.range, to: e.target.value })}
          />
        </div>
        </div>
      </div>

      <div className="pms-filters__row pms-filters__row--foot">
        <div className="pms-presets" role="group" aria-label="Rentang cepat">
          {presets.map((preset) => {
            const active = preset.range.from === p.range.from && preset.range.to === p.range.to;
            return (
              <button
                key={preset.id}
                type="button"
                className="pms-chip"
                aria-pressed={active}
                onClick={() => p.onRange(preset.range)}
              >
                {preset.label}
              </button>
            );
          })}
        </div>
        {!p.rangeError ? <p className="pms-filters__meta">Rentang: {dayLabel}</p> : null}
      </div>

      {p.rangeError ? (
        <p id={errorId} className="field__error" role="alert">
          {p.rangeError}
        </p>
      ) : null}
    </section>
  );
}