# ADR-0003: RH sebagai ledger

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

RH dari kapal kadang tidak terbaca (hour meter macet atau error). Kantor melengkapi dari web OVMS. Brief meminta nilai asli kapal tidak dihapus, koreksi tercatat dengan sumber, dan PMS dihitung ulang (RH-2, RH-5).

## Keputusan

Setiap pencatatan RH adalah baris baru di tabel ledger: mesin, tanggal, nilai, status (read, unreadable, office_corrected, estimate), sumber, pengisi, waktu. Nilai efektif adalah baris valid terbaru untuk mesin dan tanggal itu. Tidak ada UPDATE atau DELETE pada nilai historis.

## Alasan

- Menjawab RH-5 dan audit trail sekaligus.
- Dasar yang bersih untuk recalculate PMS berbasis jam.
- Alternatif (satu kolom RH yang ditimpa) kehilangan nilai asli dan sumber.

## Konsekuensi

- Query nilai efektif harus konsisten; sediakan satu view atau fungsi SQL dan pakai di mana-mana.
- Koreksi memicu job hitung ulang PMS untuk periode terdampak (worker).
- Validasi (tidak turun, maksimal 24 jam per hari) berupa peringatan dengan konfirmasi, bukan penolakan.
- Penggantian hour meter dicatat sebagai offset (RH-7).
