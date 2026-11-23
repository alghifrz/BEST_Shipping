# ADR-0005: Status turunan dihitung saat dibaca

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

Flag purifier (merah, kuning), status PMS (Normal, Segera, Overdue), dan angka dashboard bergantung pada data yang bisa dikoreksi kantor kapan saja.

## Keputusan

Nilai turunan dihitung lewat query saat dibaca, bukan disimpan sebagai kolom. Cache atau materialized view ditambahkan hanya bila terukur lambat.

## Alasan

- Pada skala 63 kapal, query langsung cukup cepat.
- Nilai tersimpan bisa basi setelah koreksi RH atau perubahan master (mis. tanggal pasang purifier).
- Mengurangi bug sinkronisasi.

## Konsekuensi

- Aturan flag dan status ditulis sekali (fungsi SQL atau query terpusat) dan dites dengan data dummy.
- Jika kelak lambat, ukur dulu, lalu tambahkan materialized view dengan refresh yang jelas.
