import { PMS_SCORE_WARN } from "../../lib/pmsTracking";

export function TrackingLegend({ showRh }: { showRh: boolean }) {
  return (
    <ul className="pms-legend t-footnote t-secondary" aria-label="Keterangan">
      <li>
        <span className="pms-cell pms-cell--done" aria-hidden="true">✓</span>
        Selesai di hari itu
      </li>
      <li>
        <span className="pms-cell pms-cell--due" aria-hidden="true" />
        Perlu dicek
      </li>
      <li>Skor = selesai ÷ target dalam rentang. Di bawah {PMS_SCORE_WARN}% ditandai merah.</li>
      {showRh ? (
        <li>Angka di atas tanggal = RH daily report per mesin. Pekerjaan berbasis jam butuh RH.</li>
      ) : null}
      <li className="pms-legend__scroll">Geser matriks untuk tanggal lain.</li>
    </ul>
  );
}
