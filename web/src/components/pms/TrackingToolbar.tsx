import { TrackingLegend } from "./TrackingLegend";

type Props = {
  categories: { value: string; label: string }[];
  category: string;
  onCategory: (v: string) => void;
  showRh: boolean;
};

export function TrackingToolbar({ categories, category, onCategory, showRh }: Props) {
  return (
    <div className="pms-toolbar">
      <div className="field pms-toolbar__category">
        <label className="field__label" htmlFor="pms-track-category">
          Kategori
        </label>
        <select
          id="pms-track-category"
          className="select"
          value={category}
          onChange={(e) => onCategory(e.target.value)}
        >
          <option value="all">Semua kategori</option>
          {categories.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
      </div>
      <div className="pms-toolbar__legend">
        <TrackingLegend showRh={showRh} />
      </div>
    </div>
  );
}