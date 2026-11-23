type Slice = {
  label: string;
  value: number;
  color: string;
};

type BarPoint = {
  label: string;
  value: number;
  color?: string;
};

/** Donut chart — pure SVG, no deps. */
export function DonutChart({
  slices,
  size = 168,
  thickness = 22,
  centerLabel,
  centerSub,
}: {
  slices: Slice[];
  size?: number;
  thickness?: number;
  centerLabel?: string;
  centerSub?: string;
}) {
  const total = slices.reduce((s, x) => s + x.value, 0);
  const r = (size - thickness) / 2;
  const c = 2 * Math.PI * r;
  let offset = 0;

  return (
    <div className="chart-donut">
      <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} role="img" aria-label="Donut chart">
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke="rgba(2, 1, 128, 0.06)"
          strokeWidth={thickness}
        />
        {total > 0
          ? slices.map((slice) => {
              const len = (slice.value / total) * c;
              const el = (
                <circle
                  key={slice.label}
                  cx={size / 2}
                  cy={size / 2}
                  r={r}
                  fill="none"
                  stroke={slice.color}
                  strokeWidth={thickness}
                  strokeDasharray={`${len} ${c - len}`}
                  strokeDashoffset={-offset}
                  strokeLinecap="butt"
                  transform={`rotate(-90 ${size / 2} ${size / 2})`}
                />
              );
              offset += len;
              return el;
            })
          : null}
      </svg>
      <div className="chart-donut__center">
        {centerLabel ? <span className="chart-donut__value t-num">{centerLabel}</span> : null}
        {centerSub ? <span className="chart-donut__sub">{centerSub}</span> : null}
      </div>
    </div>
  );
}

/** Vertical bar chart for short series (e.g. 7 hari). */
export function BarChart({
  points,
  height = 160,
  maxValue,
}: {
  points: BarPoint[];
  height?: number;
  maxValue?: number;
}) {
  const max = Math.max(maxValue ?? 0, ...points.map((p) => p.value), 1);

  return (
    <div className="chart-bars" style={{ height }} role="img" aria-label="Bar chart">
      {points.map((p) => {
        const pct = Math.round((p.value / max) * 100);
        return (
          <div key={p.label} className="chart-bars__col">
            <div className="chart-bars__value t-caption t-num">{p.value}</div>
            <div className="chart-bars__track">
              <div
                className="chart-bars__fill"
                style={{
                  height: `${pct}%`,
                  background: p.color ?? "var(--color-primary)",
                }}
              />
            </div>
            <div className="chart-bars__label t-caption-2">{p.label}</div>
          </div>
        );
      })}
    </div>
  );
}

/** Horizontal stacked / progress rows. */
export function HBarList({
  rows,
}: {
  rows: { label: string; value: number; max: number; color: string; detail?: string }[];
}) {
  return (
    <div className="chart-hbar">
      {rows.map((row) => {
        const pct = row.max === 0 ? 0 : Math.round((row.value / row.max) * 100);
        return (
          <div key={row.label} className="chart-hbar__row">
            <div className="row row--between">
              <span className="t-subhead">{row.label}</span>
              <span className="t-footnote t-num t-secondary">{row.detail ?? `${row.value}`}</span>
            </div>
            <div className="chart-hbar__track">
              <div className="chart-hbar__fill" style={{ width: `${pct}%`, background: row.color }} />
            </div>
          </div>
        );
      })}
    </div>
  );
}

export function ChartLegend({ items }: { items: { label: string; color: string; value?: number }[] }) {
  return (
    <ul className="chart-legend">
      {items.map((it) => (
        <li key={it.label} className="chart-legend__item">
          <span className="chart-legend__swatch" style={{ background: it.color }} aria-hidden="true" />
          <span className="t-footnote">{it.label}</span>
          {typeof it.value === "number" ? <span className="t-footnote t-num t-secondary">{it.value}</span> : null}
        </li>
      ))}
    </ul>
  );
}
