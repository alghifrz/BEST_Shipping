type Props = {
  section: string;
  vesselName?: string;
  description: string;
};

export function PMSCategoryHeader({ section, vesselName, description }: Props) {
  return (
    <header className="pms-category-header">
      <div className="pms-category-header__context">
        <span>{section}</span>
        <strong>{vesselName ?? "Memuat kapal…"}</strong>
      </div>
      <div className="pms-category-header__intro">
        <h1>Pilih kategori</h1>
        <p>{description}</p>
      </div>
    </header>
  );
}
