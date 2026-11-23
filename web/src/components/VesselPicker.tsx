import { setPreferredVesselId } from "../lib/prefs";
import type { Vessel } from "../api/vessels";

type Props = {
  vessels: Vessel[];
  value: string;
  onChange: (id: string) => void;
  id?: string;
  label?: string;
};

export function VesselPicker({ vessels, value, onChange, id = "vessel", label = "Kapal" }: Props) {
  if (vessels.length === 0) {
    return (
      <div className="field">
        <p className="t-body t-secondary">Belum ada kapal ditugaskan.</p>
      </div>
    );
  }

  if (vessels.length === 1) {
    return (
      <div className="field">
        <span className="field__label">{label}</span>
        <p className="t-headline">{vessels[0].name}</p>
      </div>
    );
  }

  return (
    <div className="field">
      <label className="field__label" htmlFor={id}>
        {label}
      </label>
      <div className="vessel-pills" role="group" aria-label={label}>
        {vessels.map((v) => (
          <button
            key={v.id}
            type="button"
            className={`vessel-pill${value === v.id ? " vessel-pill--active" : ""}`}
            aria-pressed={value === v.id}
            onClick={() => {
              setPreferredVesselId(v.id);
              onChange(v.id);
            }}
          >
            {v.name}
          </button>
        ))}
      </div>
      <select
        id={id}
        className="select vessel-pills__fallback"
        value={value}
        onChange={(e) => {
          setPreferredVesselId(e.target.value);
          onChange(e.target.value);
        }}
      >
        {vessels.map((v) => (
          <option key={v.id} value={v.id}>
            {v.name}
          </option>
        ))}
      </select>
    </div>
  );
}
