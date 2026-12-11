/** Utilitas rentang tanggal untuk halaman pelacakan PMS. Semua tanggal berbentuk "YYYY-MM-DD" (WIB). */

export type DateRange = { from: string; to: string };

/** Batas tampilan matriks. Lebih dari ini tabel sulit dibaca. Ubah bila backend mengizinkan lebih. */
export const MAX_RANGE_DAYS = 62;

const pad = (n: number) => String(n).padStart(2, "0");

function toYMD(dt: Date): string {
  return `${dt.getUTCFullYear()}-${pad(dt.getUTCMonth() + 1)}-${pad(dt.getUTCDate())}`;
}

function parse(ymd: string): [number, number, number] {
  const [y, m, d] = ymd.split("-").map(Number);
  return [y, m, d];
}

export function addDays(ymd: string, n: number): string {
  const [y, m, d] = parse(ymd);
  return toYMD(new Date(Date.UTC(y, m - 1, d + n)));
}

export function monthStart(ymd: string): string {
  return `${ymd.slice(0, 7)}-01`;
}

export function daysInRange({ from, to }: DateRange): number {
  const [fy, fm, fd] = parse(from);
  const [ty, tm, td] = parse(to);
  return Math.round((Date.UTC(ty, tm - 1, td) - Date.UTC(fy, fm - 1, fd)) / 86_400_000) + 1;
}

/** Pesan galat untuk rentang yang tidak valid, atau null bila aman dipakai. */
export function validateRange(range: DateRange): string | null {
  if (!range.from || !range.to) return "Isi tanggal awal dan akhir.";
  if (range.from > range.to) return "Tanggal awal harus sebelum atau sama dengan tanggal akhir.";
  if (daysInRange(range) > MAX_RANGE_DAYS) {
    return `Rentang terlalu panjang. Pilih paling banyak ${MAX_RANGE_DAYS} hari.`;
  }
  return null;
}

export type RangePreset = { id: string; label: string; range: DateRange };

export function rangePresets(today: string): RangePreset[] {
  const lastMonthEnd = addDays(monthStart(today), -1);
  return [
    { id: "7d", label: "7 hari terakhir", range: { from: addDays(today, -6), to: today } },
    { id: "month", label: "Bulan ini", range: { from: monthStart(today), to: today } },
    { id: "last-month", label: "Bulan lalu", range: { from: monthStart(lastMonthEnd), to: lastMonthEnd } },
  ];
}
